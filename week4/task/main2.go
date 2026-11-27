//go:build ignore

// ============================================================================
// main2.go —— main.go 的最小修复版（原 main.go 一个字都没改）
//
// 【为什么需要 build tag】
// 本文件与同目录的 main.go 属于同一个 package main，且定义了相同的符号
// （main、registerHandler、loginHandler、users ...）。
// 如果两个文件一起参与编译，Go 会报 "xxx redeclared in this block"。
// 所以加 //go:build ignore，让它默认不参与 go build / go vet。
//
// 【怎么运行】
//   go run main2.go
//
// 【本文件相对 main.go 的修改点】（代码里用 [修改] 标注）
//   1. generateToken：补上缺失的 return（少了它编译不过），并导入 encoding/hex
//   2. upKeyRequest：修好写坏的 struct tag（json:"oldpassword 少一个引号）
//   3. registerHandler：删掉多余的第二次 c.JSON（响应体变成两段 JSON）
//   4. registerHandler：用户名/邮箱先 TrimSpace，避免 "   " 这种空白用户名
//   5. registerHandler：查重 + 分配 ID + 写 map 放进同一把锁，避免并发同名
//   6. loginHandler：返回的字段名 "Token" -> "token"（客户端按 token 取值）
//   7. updateName：users[userID].Username = ... 是非法 Go（map 里的 struct
//      不可寻址，且 userID 是 any），改为整体写回，并同步 usernameIndex
//   8. updateName：改名时检查重名、删除旧昵称索引
//   9. updateEmail：补上 users[id] = user，否则改的是局部副本，根本没保存
//  10. updateKey：同步 usernameIndex，否则改完密码"旧密码还能登录"
//  11. AuthMiddleware：parts[1] == " " 改为 == ""，并用 strings.Fields
//  12. 全局 map 加读写锁，避免并发下 "concurrent map writes" 直接崩进程
//
// 【没做的（保持最小改动，只在注释里提示）】
//   - 状态码仍是原来的 400（规范上认证失败应为 401）
//   - 没加邮箱格式校验、密码强度校验、登录限流、token 过期/登出
//   - 数据仍在内存，进程重启即清空
// ============================================================================

package main

import (
	"crypto/rand"
	"encoding/hex" // [修改] generateToken 需要 hex.EncodeToString
	"log"          // [修改] 用来处理 r.Run 返回的错误
	"net/http"
	"strconv"
	"strings"
	"sync" // [修改] map 加锁需要

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
	Email    string `json:"email"`
}

type Request struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type upKeyRequest struct {
	// [修改] 原来的 `json:"oldpassword  少了结尾引号，属于非法 tag，
	// reflect 取不到值（go vet 也会报错）。补上引号即可。
	OldPassword string `json:"oldpassword"`
	NewPassword string `json:"newpassword"`
}

type Response struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

// [修改] 所有全局 map 共用一把读写锁。
// 原来是裸 map，两个请求同时注册/登录就会触发
// "fatal error: concurrent map writes"，整个进程直接退出。
var mu sync.RWMutex

var users = make(map[string]User)
var usernameIndex = make(map[string]User)
var tokens = make(map[string]string)
var nextID = 1

// 生成随机Token
func generateToken() (string, error) {
	b := make([]byte, 32)

	_, err := rand.Read(b)
	if err != nil {
		// [修改] 原来返回 " "（一个空格），会生成一个看起来合法的脏 token
		return "", err
	}

	// [修改] 原来这里直接结束了函数，缺少 return，编译报 "missing return"
	return hex.EncodeToString(b), nil
}

// 注册handler
func registerHandler(c *gin.Context) {
	var req Request

	//读取用户注册数据
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "JSON格式错误",
		})
		return
	}

	// [修改] 先去掉首尾空格，否则 "   " 能通过下面的空值检查并注册成功
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)

	//用户名、密码、邮箱均不能为空
	if req.Email == "" || req.Password == "" || req.Username == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "用户名、邮箱、密码均不能为空",
		})
		return
	}

	// [修改] 原来的"判断用户名是否存在"在这里（锁外）。
	// 现在把它挪到下面加锁的写入段里，保证"查重 + 写入"是原子的，
	// 两个同名请求并发时不会都通过检查。
	// 注意：邮箱唯一性仍然没做（原代码留了 "//判断用户是否存在❓"）。

	//加密密码
	// [修改] bcrypt 比较慢（约 60ms/次），放在锁外面做，避免阻塞其他请求
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "密码加密失败",
		})
		return
	}

	//注册用户
	user := User{
		Username: req.Username,
		Password: string(hashedPassword),
		Email:    req.Email,
	}

	//保存用户
	// [修改] 查重、分配 ID、写入 users / usernameIndex 全部放在同一把锁里
	mu.Lock()
	if _, exist := usernameIndex[req.Username]; exist {
		mu.Unlock()
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "用户名已存在",
		})
		return
	}
	user.ID = strconv.Itoa(nextID)
	nextID++
	users[user.ID] = user
	usernameIndex[user.Username] = user
	mu.Unlock()

	//创建响应
	res := Response{
		Username: user.Username,
		Email:    user.Email,
	}

	//返回注册结果
	c.JSON(http.StatusOK, gin.H{
		"message":  "注册成功",
		"username": res.Username,
		"email":    res.Email,
	})
	// [修改] 原来这里还有一段：
	//   c.JSON(http.StatusBadRequest, gin.H{"message": "昵称不能为空"})
	// 一次请求写两次 JSON，响应体变成
	//   {"message":"注册成功",...}{"message":"昵称不能为空"}
	// 不是合法 JSON，客户端解析必然失败，gin 还会打
	// "Headers were already written" 警告。已删除。
}

// 登陆hanlder
func loginHandler(c *gin.Context) {
	var req Request

	//解析请求体
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "JSON数据错误",
		})
		return
	}

	// [修改] 登录用户名也去一下首尾空格，和注册保持一致
	req.Username = strings.TrimSpace(req.Username)

	//判断用户是否存在
	// [修改] 读 map 加读锁，否则与注册的写并发时会崩
	/*读锁RLock：允许多个goroutine同时读
	 *写锁Lock：只允许一个goroutine获取
	*/
	mu.RLock()
	user, exist := usernameIndex[req.Username]
	mu.RUnlock()
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "用户名不存在",
		})
		return
	}

	//判断密码是否正确
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "密码错误",
		})
		return
	}

	//生产Token
	token, err := generateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Token 生成失败",
		})
		return
	}

	//链接Token和用户ID
	mu.Lock() // [修改] 写 tokens 加锁
	tokens[token] = user.ID
	mu.Unlock()

	//返回登陆结果
	c.JSON(http.StatusOK, gin.H{
		"message": "登陆成功",
		// [修改] 原来是大写 "Token"。gin 的 JSON key 大小写敏感，
		// 客户端按约定读 token 会拿到空值，后续接口全部失败。
		"token": token,
	})
}

// 身份认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		//获取请求头的Token
		token := c.GetHeader("Authorization")

		//检查Token格式
		// [修改] 用 strings.Fields 代替 strings.Split：
		// "Bearer  abc"（两个空格）用 Split 会切出 3 段被判无效，Fields 则正确。
		parts := strings.Fields(token)
		// [修改] 原来写的是 parts[1] == " "（一个空格），永远不成立，
		// 应该是判断空串。否则 "Bearer " 会通过格式检查，最后报"用户不存在"。
		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Token无效",
			})
			c.Abort()
			return
		}

		token = parts[1]

		//根据Token查找用户
		// [修改] 读 tokens 加读锁
		mu.RLock()
		userID, exist := tokens[token]
		mu.RUnlock()
		if !exist {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "用户不存在",
			})
			c.Abort()
			return
		}

		//将用户 ID 保存到 gin context
		c.Set("userID", userID)

		//继续执行后续handler
		c.Next()
	}
}

// 获取用户信息
func getHeader(c *gin.Context) {
	userID, _ := c.Get("userID")
	//获取的userID是一个空接口，不知道是什么类型
	id, _ := userID.(string)
	//进行一下类型断言，是string类型及赋给id

	// [修改] 读 users 加读锁（下面的 updateXxx 会并发写它）
	mu.RLock()
	user, exist := users[id]
	mu.RUnlock()
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户不存在",
		})
		c.Abort()
		return
	}

	//返回信息
	c.JSON(http.StatusOK, gin.H{
		"message": "获取成功",
		"user":    user,
	})
}

// 修改昵称
func updateName(c *gin.Context) {
	var req Request

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "请求数据格式错误",
		})
		return
	}

	//检测昵称是否为空
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "昵称不能为空",
		})
		return
	}

	//查找用户
	userID, _ := c.Get("userID")
	id, _ := userID.(string)

	// [修改] 整个"读 - 判断重名 - 删旧索引 - 写回"过程加写锁，保证原子
	mu.Lock()
	defer mu.Unlock()

	user, exist := users[id]
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户不存在",
		})
		return
	}

	// [修改] 新增重名检查：否则两个用户可以改成同一个昵称，
	// 而 usernameIndex 是 map，后写的会覆盖前面的，导致某个用户彻底无法登录
	if _, taken := usernameIndex[req.Username]; taken && req.Username != user.Username {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "昵称已被占用",
		})
		return
	}

	// [修改] 删除旧昵称索引，否则旧昵称一直占用，
	// 既登不进去（新昵称没索引），别人也注册不了（旧昵称被认为已存在）
	delete(usernameIndex, user.Username)

	//修改昵称
	// [修改] 原来写的是：
	//   user.Username = req.Username          // 只改了局部副本，没保存
	//   users[userID].Username = req.Username // 编译报错：map 中的 struct 不可寻址
	// 正确做法：改完副本后整体写回 map，再重建索引
	user.Username = req.Username
	users[id] = user
	usernameIndex[user.Username] = user

	//做出响应
	c.JSON(http.StatusOK, gin.H{
		"message": "修改昵称成功",
	})
}

// 修改邮箱
func updateEmail(c *gin.Context) {
	var req Request

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "请求数据格式错误",
		})
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "邮箱不能为空",
		})
		return
	}

	userID, _ := c.Get("userID")
	id, _ := userID.(string)

	// [修改] 加写锁：这里要读 + 写 users
	mu.Lock()
	defer mu.Unlock()

	user, exist := users[id]
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户不存在",
		})
		return
	}

	// [修改] 原来只有下面这一行，改的只是从 map 里取出的副本，
	// 没有写回，所以 getUser 看到的还是旧邮箱。补上写回和索引同步。
	user.Email = req.Email
	users[id] = user
	usernameIndex[user.Username] = user

	c.JSON(http.StatusOK, gin.H{
		"message": "邮箱修改成功",
	})

}

// 修改密码
func updateKey(c *gin.Context) {
	var req upKeyRequest

	//获取请求体信息
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "JSON数据格式错误",
		})
		return
	}

	//密码不能为空
	req.NewPassword = strings.TrimSpace(req.NewPassword)
	if req.NewPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "密码不能为空",
		})
		return
	}

	//密码不能和新密码相等
	if req.NewPassword == req.OldPassword {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "新密码不能和旧密码相等",
		})
		return
	}

	//查找用户
	userID, _ := c.Get("userID")
	id, _ := userID.(string)

	// [修改] bcrypt 比较很慢，先在读锁里把用户取出来，立刻解锁，
	// 不要拿着锁做哈希运算
	mu.RLock()
	user, exist := users[id]
	mu.RUnlock()
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户不存在",
		})
		return
	}

	//旧密码要正确
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.OldPassword),
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "旧密码错误",
		})
		return
	}

	//哈希新密码
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.NewPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "密码哈希失败",
		})
		return
	}

	//修改密码
	mu.Lock()
	defer mu.Unlock()

	user = users[id]
	user.Password = string(hashedPassword)
	users[id] = user
	// [修改] 关键：用户名索引里存的是 User 的完整副本（含旧密码哈希），
	// 而登录只查 usernameIndex。不同步的话会出现
	// "密码修改成功，但新密码登不上、旧密码还能登"。
	usernameIndex[user.Username] = user

	// TODO（未改，保持最小改动）：改密后应作废该用户所有旧 token，
	// 强制重新登录，否则旧 token 在改密后依然有效。

	//做出响应
	c.JSON(http.StatusOK, gin.H{
		"message": "密码修改成功",
	})
}

func main() {
	r := gin.Default()

	r.POST("/register", registerHandler)

	r.POST("/login", loginHandler)

	//需要登陆的handler,加上登陆中间体
	userGroup := r.Group("/user")
	userGroup.Use(AuthMiddleware())

	userGroup.GET("/getUser", getHeader)
	userGroup.POST("/updateName", updateName)
	userGroup.POST("/updateEmail", updateEmail)
	userGroup.POST("/updateKey", updateKey)

	// [修改] 原来直接 r.Run(":8080")，端口被占用时错误被丢掉，
	// 进程会无声退出。这里至少把错误打出来。
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
package main

/*
 *有问题，but没时间改了，写的太长了，先交了
 *下面那个main2.go是ai大人改的，已经测试过可以跑出来
 */

/*1. 注册(post)
 *检测用户是否存在
 *检测用户名是否存在
 *密码加密
 *为用户分配ID
 *为用户分配token
 *2. 登录(post)
 *检测用户名和密码是否正确
 *检测是否携带token
 *3. 获取信息(get)
 *4. 更改姓名和邮箱(POST)
 *验证是本人
 *5. 更改密码
 *必须要验证旧密码
 */

import (
	"crypto/rand"
	"net/http"
	"strconv"
	"strings"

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
	OldPassword string `json:"oldpassword`
	NewPassword string `json:"newpassword"`
}

type Response struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

var users = make(map[string]User)
var usernameIndex = make(map[string]User)
var tokens = make(map[string]string)
var nextID = 1

// 生成随机Token
func generateToken() (string, error) {
	b := make([]byte, 32)

	_, err := rand.Read(b)
	if err != nil {
		return " ", err
	}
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

	//用户名、密码、邮箱均不能为空
	if req.Email == "" || req.Password == "" || req.Username == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "用户名、邮箱、密码均不能为空",
		})
		return
	}

	//判断用户名是否存在
	_, exist := usernameIndex[req.Username]
	if exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "用户名已存在",
		})
		return
	}

	//判断用户是否存在❓

	//加密密码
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
		ID:       strconv.Itoa(nextID),
		Username: req.Username,
		Password: string(hashedPassword),
		Email:    req.Email,
	}
	nextID++

	//保存用户
	users[user.ID] = user
	usernameIndex[user.Username] = user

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
	c.JSON(http.StatusBadRequest, gin.H{
		"message": "昵称不能为空",
	})
	return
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

	//判断用户是否存在
	user, exist := usernameIndex[req.Username]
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
	tokens[token] = user.ID

	//返回登陆结果
	c.JSON(http.StatusOK, gin.H{
		"message": "登陆成功",
		"Token":   token,
	})
}

// 身份认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		//获取请求头的Token
		token := c.GetHeader("Authorization")

		//检查Token格式
		parts := strings.Split(token, " ")
		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == " " {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Token无效",
			})
			c.Abort()
			return
		}

		token = parts[1]

		//根据Token查找用户
		userID, exist := tokens[token]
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

	user, exist := users[id]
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
	user, exist := users[id]
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户不存在",
		})
		return
	}

	//修改昵称
	user.Username = req.Username
	users[userID].Username = req.Username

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
	user, exist := users[id]
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户不存在",
		})
		return
	}

	user.Email = req.Email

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
	user, exist := users[id]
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
	user = users[id]
	user.Password = string(hashedPassword)
	users[id] = user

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

	r.Run(":8080")
}

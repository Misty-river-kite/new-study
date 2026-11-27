# gin
## 一些指令
- go get +github包
引入工具包依赖
- go mod init +文件夹名
初始化go模块项目
- go mod tidy
整理项目依赖

## 一个最简单的gin程序
```go
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	//创建gin引擎
	r := gin.Default()

	//注册GET路由
	r.GET(
		"/hello",
		func(c *gin.Context) {
			//返回JSON数据
			c.JSON(http.StatusOK, gin.H{
				"message": "hello",
			})
		},
	)
	//启动服务器
	r.Run(":8080")
}
```
## gin获取请求参数
1. Query
- 获取URL查询参数（URL？后面就是Query参数）
```go
r.GET(
		"/welcome",
		func(c *gin.Context) {
			name := c.Query("name")
			c.JSON(200, gin.H{
				"message": "welcome," + name + "!",
			})
		},
	)
```
2. Param
- 获取URL路径参数（在URL路径上的参数）
```go
r.GET(
		"/student/:id",
		func(c *gin.Context) {
			id := c.Param("id")
			name := c.Query("name")

			c.JSON(200, gin.H{
				"id":   id,
				"name": name,
			})
		},
	)
```
*:id是动态路径参数*

*默认返回类型是string*

3. c.PostForm()
- 获取body中的表单字段
```go
r.POST(
		"/login",
		func(c *gin.Context) {
			//获取 POST 请求中的表单参数
			username := c.PostForm("username")
			password := c.PostForm("password")

			//返回 JSON
			c.JSON(200, gin.H{
				"username": username,
				"password": password,
			})
		},
	)
```
4. ShouldBindJSON()
- 接受JSON请求体
```go
// 定义用户结构体
type User struct {
	Username string `json:"username`
	Password string `json:password`
	Email    string `json:email`
}

r.POST(
		"/register2",
		func(c *gin.Context) {

			//创建一个User变量
			var user User

			//将JSON请求体解析到user中
			err := c.ShouldBindJSON(&user)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "JSON 数据格式错误",
				})
				return
			}

			//返回注册结果
			c.JSON(http.StatusOK, gin.H{
				"message":  "注册成功",
				"username": user.Username,
				"email":    user.Email,
			})
		},
	)
```
5. gin.H
- 一个map[string]interface{}的快捷名
- 主要作为c.JSON()等方法的数据参数，用来快速构造键值对

6. gin.Context
- 用于获取请求参数（c.Param）、绑定数据、渲染相应（c.JSON）、在中间件之间值传递（c.Get/c.Set）、控制请求流程


## 用户数据管理与Handler组织
- 用户名用于登陆，id用于唯一识别用户

## 哈希加密
- go get golang.org/x/crypto/bcrypt
```go
hashedOassword,err := bcrypt.GenerateFromPassword(
	[]byte(password),
	bcrypt.DefaultCost,
)
```
1. []byte(password)
- 把字符串密码转换成字节切片
2. GenerateFromPassword
生成密码哈希
3. bcrypt.DefaultCost
使用bcrypt默认计算强度❓
### 如何验证
```go
err := bcrypt.CompareHashAndPassword(
	[]byte(hashedPassword)
	[]byte(inputPassword)
)

if err != nil {
	//密码错误
}
```

### 实例
1. 结构体分开
```go
// 用户实际存储的数据
type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Nickname     string `json:"nickname"`
}

// 注册请求的数据
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}
```
- 客户端提交明文密码，服务器保存哈希密码，要把结构体分开
- json:"-"表示JSON序列化时忽略这个字段，避免意外返回哈希密码

2. 哈希密码后保存
```go
// 4. 使用 bcrypt 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "密码处理失败",
		})
		return
	}

	// 5. 创建用户
	user := User{
		ID:           strconv.Itoa(nextID),
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
		Nickname:     req.Nickname,
	}
```
- 哈希后的密码是字节类型，需要转换成字符串再储存

## 实现登陆接口
- 登陆成功后，服务器将Token和用户ID联系起来
### 生成随机Token
```go
func generateToken() (string,error) {
	b := make([]bype,32)

	_,err := randRead(b)
	if err != nil {
		return " ",err
	}

	return hex.EncodeToString(b),nil
}
```
1. make([]bype,32)
- 创建32字节的切片
2. randRead(b)
- 向切片中填充安全随机数据
3. hex.EncodeToString(b)
- 将字节数据转换成十六进制字符串

### 实例
```go
// 3. 根据用户名查找服务器保存的用户
	user, exists := findUserByUsername(req.Username)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "用户名或密码错误",
		})
		return
	}

// 5. 生成 Token
	token, err := generateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Token 生成失败",
		})
		return
	}

// 6. 保存 Token 和用户 ID 的对应关系
	tokens[token] = user.ID

// 7. 返回 Token
	c.JSON(http.StatusOK, gin.H{
		"message": "登录成功",
		"token":   token,
	})
```
1. 查找用户
2. 验证密码
3. 生成Token
4. 建立Token和用户的对应关系

## Token身份认证和中间件
1. GetHeader()
```go
token := c.GetHeader("Authorization")
```
- 获取客户端请求头中等指定字段
2. Set()
```go
c.Set("userID",userID)
```
- 把数据保存在当前请求的Gin Context中
*这里的Context是当前请求独有的，不是共享的*
3. Next()
```go
c.Next()
```
- 继续执行后续处理函数，用于Token验证成功后
4. Abort()
```go
c.Abort()
```
- 阻止后续处理函数继续执行，用于Token验证失败后，后面加return
### 流程
1. 登陆成功后，服务器保存Token
2. 客户端访问接口时携带Token
3. 中间件验证Token
4. 把用户ID交给Handler

## 修改个人资料与修改密码
1. 允许修改昵称，但是不允许修改用户名和ID
```go
func updateUserHandler(c *gin.Context) {
    // 获取当前登录用户的 ID
    value, exists := c.Get("userID")
    if !exists {
        c.JSON(401, gin.H{
            "message": "未登录",
        })
        return
    }

    userID := value.(string)

    // 绑定请求数据
    var req UpdateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{
            "message": "请求数据格式错误",
        })
        return
    }

    if req.Nickname == "" {
        c.JSON(400, gin.H{
            "message": "昵称不能为空",
        })
        return
    }

    // 找到当前用户
    user, exists := users[userID]
    if !exists {
        c.JSON(404, gin.H{
            "message": "用户不存在",
        })
        return
    }

    // 修改昵称
    user.Nickname = req.Nickname

    // 将修改后的用户重新保存
    users[userID] = user

    c.JSON(200, gin.H{
        "message": "修改成功",
        "user": gin.H{
            "id":       user.ID,
            "username": user.Username,
            "nickname": user.Nickname,
        },
    })
}
```
2. 修改密码
- 必须验证用户旧密码
```go
type UpdatePasswordRequest struct {
    OldPassword string `json:"oldPassword"`
    NewPassword string `json:"newPassword"`
}

func updatePasswordHandler(c *gin.Context) {
    // 获取当前用户 ID
    value, exists := c.Get("userID")
    if !exists {
        c.JSON(401, gin.H{
            "message": "未登录",
        })
        return
    }

    userID := value.(string)

    // 绑定请求数据
    var req UpdatePasswordRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{
            "message": "请求数据格式错误",
        })
        return
    }

    if req.OldPassword == "" || req.NewPassword == "" {
        c.JSON(400, gin.H{
            "message": "密码不能为空",
        })
        return
    }

    if len([]byte(req.NewPassword)) < 6 {
        c.JSON(400, gin.H{
            "message": "新密码至少需要6个字节",
        })
        return
    }

    // 查找用户
    user, exists := users[userID]
    if !exists {
        c.JSON(404, gin.H{
            "message": "用户不存在",
        })
        return
    }

    // 验证旧密码
    err := bcrypt.CompareHashAndPassword(
        []byte(user.PasswordHash),
        []byte(req.OldPassword),
    )

    if err != nil {
        c.JSON(400, gin.H{
            "message": "旧密码错误",
        })
        return
    }

    // 对新密码进行哈希
    hashedPassword, err := bcrypt.GenerateFromPassword(
        []byte(req.NewPassword),
        bcrypt.DefaultCost,
    )

    if err != nil {
        c.JSON(500, gin.H{
            "message": "密码处理失败",
        })
        return
    }

    // 更新密码
    user.PasswordHash = string(hashedPassword)
    users[userID] = user

    c.JSON(200, gin.H{
        "message": "密码修改成功",
    })
}
```


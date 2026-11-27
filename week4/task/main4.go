package main

import (
	"github.com/gin-gonic/gin"
)
/*
 *又复习了一下gin
*/

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users = make(map[string]User)

func getUsercookie(c *gin.Context) (User, bool) {
	name, err := c.Cookie("name")
	if err != nil {
		return User{}, false
	}
	user, exist := users[name]
	return user, exist
}

func main() {
	r := gin.Default()

	r.POST("/register", registerHandler)
	r.POST("/login", loginHandler)
	r.GET("/getuser", getuserHandler)
	r.POST("/update", updateHandler)

	r.Run(":8080")
}

func registerHandler(c *gin.Context) {
	var user User
	err := c.ShouldBindJSON(&user)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "json解析错误",
		})
		return
	}

	users[user.Name] = user
	c.JSON(200, gin.H{
		"message": "注册成功",
	})
}

func loginHandler(c *gin.Context) {
	var req User

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "解析json失败",
		})
		return
	}

	// Gin 设置 Cookie：名字，值，有效时间(秒)，路径，域名，是否仅HTTPS，是否HttpOnly
	c.SetCookie("name", req.Name, 3600, "/", "", false, true)
	c.JSON(200, gin.H{
		"message": "登陆成功",
	})
}

func getuserHandler(c *gin.Context) {
	user, ok := getUsercookie(c)
	if !ok {
		c.JSON(400, gin.H{
			"error": "用户不存在或未登录",
		})
		return
	}

	// 直接返回结构体，Gin 自动转成 JSON
	c.JSON(200, user)
}

func updateHandler(c *gin.Context) {
	user, ok := getUsercookie(c)
	if !ok {
		c.JSON(400, gin.H{
			"error": "用户不存在或未登录",
		})
		return
	}

	var req User
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "解析JSON错误",
		})
		return
	}

	users[user.Name] = req
	c.JSON(200, gin.H{
		"msg": "修改成功",
	})
}

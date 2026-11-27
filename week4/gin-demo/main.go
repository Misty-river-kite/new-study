package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

//这是一些学习过程中产生的代码，可能有点乱（？）

// 定义用户结构体
type User struct {
	Username string `json:"username`
	Password string `json:password`
	Email    string `json:email`
}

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

	r.GET(
		"/welcome",
		func(c *gin.Context) {
			name := c.Query("name")
			c.JSON(200, gin.H{
				"message": "welcome," + name + "!",
			})
		},
	)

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

	r.POST(
		"/register",
		func(c *gin.Context) {
			username := c.PostForm("username")
			password := c.PostForm("password")
			email := c.PostForm("email")

			c.JSON(200, gin.H{
				"username": username,
				"password": password,
				"email":    email,
			})
		},
	)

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

	//启动服务器
	r.Run(":8080")
}

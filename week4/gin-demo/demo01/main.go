package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 定义用户参数
type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	//用户昵称
}

// 以ID为键，保存用户
var users = make(map[string]User)

//以用户名为键，保存用户ID
var usernameIndex = make(map[string]string)

// 添加用户
func addUser(user User) {
	users[user.ID] = user
	usernameIndex[user.Username] = user.ID
}

// 根据ID查询用户
func findUserByID(id string) (User, bool) {
	user, ok := users[id]
	//map查询返回两个值，User为查询到的用户，ok为是否存在这个键

	return user, ok
}

// 根据用户名查询用户
func findUserByUsername(username string) (User, bool) {
	id, ok := usernameIndex[username]

	if !ok {
		return User{}, false
		//返回一个空结构体和错误
	}

	user, ok := users[id]
	return user, ok
}

// 获取用户信息的接口
func getUserHandler(c *gin.Context) {

	//获取URL中的用户ID
	id := c.Param("id")

	//调用函数查询用户
	user, ok := findUserByID(id)

	//用户不存在
	if !ok {
		c.JSON(404, gin.H{
			"message": "注册成功",
			"user":    user,
		})
	}
}

func postUserHanlder(c *gin.Context) {
	var user User

	err := c.ShouldBindJSON(&user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "JSON数据格式错误",
		})
		return
	}

	_,exist := findUserByUsername(user.Username)
	if exist {
		c.JSON(http.StatusConflict,gin.H{
			"meaasge":"用户名已存在",
		})
	}

	user.ID = "1002"

	addUser(user)

	c.JSON(201,gin.H{
		"message":"注册成功",
		"username":user.Username,
	})
}

func main() {
	addUser(User{
		ID:       "1001",
		Username: "aaa",
		Password: "123456",
		Nickname: "AAA",
	})

	r := gin.Default()

	r.GET(
		"/user/:id",
		getUserHandler,
	)

	r.POST(
		"/user",
		postUserHanlder,
	)

	r.Run("8080")
}

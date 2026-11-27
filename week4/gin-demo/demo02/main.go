package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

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

// ID -> User
var users = make(map[string]User)

// Username -> ID
var usernameIndex = make(map[string]string)

// 下一个用户 ID
var nextID = 1001

// 添加用户
func addUser(user User) {
	users[user.ID] = user
	usernameIndex[user.Username] = user.ID
}

// 根据用户名查找用户
func findUserByUsername(username string) (User, bool) {
	id, ok := usernameIndex[username]
	if !ok {
		return User{}, false
	}

	user, ok := users[id]
	return user, ok
}

// 注册接口
func registerHandler(c *gin.Context) {
	var req RegisterRequest

	// 1. 接收请求数据
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "请求参数格式错误",
		})
		return
	}

	// 2. 检查参数
	if req.Username == "" || req.Password == "" || req.Nickname == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户名、密码和昵称不能为空",
		})
		return
	}

	// 3. 检查用户名是否重复
	_, exists := findUserByUsername(req.Username)
	if exists {
		c.JSON(http.StatusConflict, gin.H{
			"message": "用户名已存在",
		})
		return
	}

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

	nextID++

	// 6. 保存用户
	addUser(user)

	// 7. 返回注册结果
	c.JSON(http.StatusCreated, gin.H{
		"message": "注册成功",
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"nickname": user.Nickname,
		},
	})
}

func main() {
	r := gin.Default()

	r.POST("/register", registerHandler)

	r.Run(":8080")
}
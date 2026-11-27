package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Nickname     string `json:"nickname"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

var users = make(map[string]User)
var usernameIndex = make(map[string]string)

// Token -> 用户 ID
var tokens = make(map[string]string)

var nextID = 1001

func addUser(user User) {
	users[user.ID] = user
	usernameIndex[user.Username] = user.ID
}

func findUserByUsername(username string) (User, bool) {
	id, ok := usernameIndex[username]
	if !ok {
		return User{}, false
	}

	user, ok := users[id]
	return user, ok
}

// 生成随机 Token
func generateToken() (string, error) {
	b := make([]byte, 32)

	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

// 注册接口
func registerHandler(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "请求参数格式错误",
		})
		return
	}

	if req.Username == "" || req.Password == "" || req.Nickname == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数不能为空",
		})
		return
	}

	_, exists := findUserByUsername(req.Username)
	if exists {
		c.JSON(http.StatusConflict, gin.H{
			"message": "用户名已存在",
		})
		return
	}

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

	user := User{
		ID:           strconv.Itoa(nextID),
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
		Nickname:     req.Nickname,
	}

	nextID++
	addUser(user)

	c.JSON(http.StatusCreated, gin.H{
		"message": "注册成功",
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"nickname": user.Nickname,
		},
	})
}

// 登录接口
func loginHandler(c *gin.Context) {
	var req LoginRequest

	// 1. 接收请求数据
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "请求参数格式错误",
		})
		return
	}

	// 2. 检查参数
	if req.Username == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户名和密码不能为空",
		})
		return
	}

	// 3. 根据用户名查找服务器保存的用户
	user, exists := findUserByUsername(req.Username)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "用户名或密码错误",
		})
		return
	}

	// 4. 验证密码
	err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	)
	if err != nil {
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
}

func main() {
	r := gin.Default()

	r.POST("/register", registerHandler)
	r.POST("/login", loginHandler)

	r.Run(":8080")
}
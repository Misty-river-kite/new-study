package main

//写接口handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 注册handler
type RegisterReq struct {
	Username string `json:"username"binding:"required"`
	Password string `json:"password"binding:"required"`
	Email    string `json:"email`
}

func Register(c *gin.Context) {
	var req RegisterReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(
			http.StatusBadRequest, //400
			gin.H{
				"error": "参数错误",
			},
		)
		return
	}

	var count int64
	DB.Model(&User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "用户名已经存在",
			},
		)
		return
	}

	hash, _ := HashPassword(req.Password)

	user := User{
		Username: req.Username,
		Password: hash,
		Email:    req.Email,
	}
	DB.Create(&user)

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "注册成功",
		},
	)
}

// 登陆handler
type LoginReq struct {
	Username string `json:"username"binding:"required"`
	Password string `json:"password"binding:"required"`
}

func Login(c *gin.Context) {
	var req LoginReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "参数错误",
			},
		)
	}

	var user User
	err = DB.Where("username = ?", req.Username).First(&user).Error
	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "用户名不存在",
			},
		)
		return
	}

	if !CheckPassword(user.Password, req.Password) {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "密码错误",
			},
		)
		return
	}

	token,_ := GenerateToken(int(user.ID))
	RDB.Set(c,"token:"+token,user.ID,30*time.Minute)
	c.JSON(
		http.StatusOK,
		gin.H{
			"token":token,
		},
	)
}

//注销/登出
func logout(c *gin.Context) {
	tokenStr := strings.TrimPrefix(c.GetHeader("Authorization"),"Bearer")
	RDB.Del(c,"token:"+tokenStr)
	c.JSON(
		http.StatusOK,
		gin.H{
			"message":"注销成功",
		},
	)
}

//查询用户
func GetUser(c *gin.Context) {
	userID := c.GetUint("userID")
	cacheKey := fmt.Sprintf("user:%d",userID)
	cached,err := RDB.Get(c,cacheKey).Result()
	if err == nil {
		var user User
		json.Unmarshal([]byte(cached),&user)
		c.JSON(
			http.StatusOK,
			user,
		)
		return
	}

	var user User
	err = DB.First(&user,userID).Error
	if err != nil {
		c.JSON(
			http.StatusNotFound,
			gin.H{
				"error":"用户不存在",
			},
		)
		return
	}

	data,_ := json.Marshal(user)
	RDB.Set(c,cacheKey,data,time.Minute*10)
	c.JSON(
		http.StatusOK,
		user,
	)
}

//修改用户
type UpdataReq struct {
	Email string `json:"email"`
}

func UpdateUser(c *gin.Context) {
	userID := c.GetUint("userID")
	var req UpdataReq
	c.ShouldBindJSON(&req)

	DB.Model(&User{}).Where("id = ?",userID).Update("email",req.Email)

	RDB.Del(c,fmt.Sprintf("user:%d",userID))

	c.JSON(
		http.StatusOK,
		gin.H{
			"message":"修改成功",
		},
	)
}
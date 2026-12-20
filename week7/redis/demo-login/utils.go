package main

//密码哈希加密;jwt生成

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret = []byte("my_secret_key")

// 密码加密
func HashPassword(pwd string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(pwd), 14)
	return string(bytes), err
}

// 密码审核
func CheckPassword(hash, pwd string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd))
	return err == nil
}

func GenerateToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id":userID,
		"exp":time.Now().Add(30*time.Minute).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,claims)
	return token.SignedString(jwtSecret)
}

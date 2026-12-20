package main

//写鉴权中间件

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer") {
			//HasPrefix:判断auth是不是以Bearer开头
			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "未登录",
				},
			)
			c.Abort()
			//停止后续的handler
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer")
		//去掉auth的Bearer
		_, err := RDB.Get(c, "token:"+tokenStr).Result()
		if err != nil {
			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "token无效",
				},
			)
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			//jwt.Parse解析并验证签名
			return jwtSecret, nil
		})
		if err != nil {
			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "token解析失败",
				},
			)
			c.Abort()
			return
		}
		claims := token.Claims.(jwt.MapClaims)
		userID := uint(claims["user_id"].(float64))

		c.Set("userID", userID)
		//把userID存到撒谎那个下文，后续handler用c.GetUint取
		c.Next()
		//放行，执行后续handler
	}
}

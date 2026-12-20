package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/register",Register)
	r.POST("/login",Login)
	
	auth :=r.Group("/",AuthMiddleware())
	{
		auth.POST("/logout",Lohout)
		auth.GET("/user",GetUser)
		auth.PUT("/user",UpdateUser)
	}

	r.Run(":8080")
}

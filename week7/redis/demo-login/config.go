package main

//初始化数据库和redis

import (
	"fmt"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	DB *gorm.DB
	RDB *redis.Client
)

//从环境变量中获取dsh
func GetDSN() string {
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	return  fmt.Sprintf("%s:%s@tcp(%s:%s)/s?charset=utf8mb4&parseTime=Ture&loc=Local",user,pass,host,port,name)
}


//创建数据库表
func initDB() {
	dsh := GetDSN()
	var err error
	DB,err = gorm.Open(mysql.Open(dsh),&gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	DB.AutoMigrate(&User{})
}

//创建redis客户端
func initRedis() {
	RDB := redis.NewClient(&redis.Options{
		Addr: "localhost:6397",
	})
}
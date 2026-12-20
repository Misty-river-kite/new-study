package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsh := "root:Misty33093@tcp(127.0.0.1:3306)/study?charset=utf8&parseTime=true"
	//使用查找find操作时要加上?charset=utf8&parseTime=true，否则会报错
	db, err := gorm.Open(mysql.Open(dsh), &gorm.Config{})
	if err != nil {
		fmt.Println(err)
		return
	}
	DB = db
}

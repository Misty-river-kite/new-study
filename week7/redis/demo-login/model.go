package main

//定义系统数据类型

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;size:32;not null"json:"username"`
	Password string `gorm:"size:128;not null"json:"-"`
	Email string `gorm:'size:64"json:"email"`
}
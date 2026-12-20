package models

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type UserModel struct {
	ID        int    //默认为主键
	Username  string `gorm:"not null;unique"`
	Age       int    `gorm:"default:18"`
	CreatedAt time.Time
	DelectAt gorm.DeletedAt
}

func (u *UserModel) BeforeCreate(tx *gorm.DB) error {
	//u.Age = 18
	//可以直接加入数据，避免重复
	fmt.Println("创建的钩子函数")
	return nil
}

func (u *UserModel) BeforeUpdate(tx *gorm.DB) error {
	fmt.Println("更新的钩子函数")
	return nil
}

func (u *UserModel) BeforeDelect(tx *gorm.DB) error {
	fmt.Println("删除的钩子函数")
	return nil
}

func (u *UserModel) AfterFind(tx *gorm.DB) error {
	fmt.Println("查询的钩子函数")
	return nil
}

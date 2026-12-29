package main

import (
	"fmt"
	"log"
	"time"

	"my-go/gorm/02-single-model/global"
)

// UserModel 默认对应 user_models 表。
type UserModel struct {
	ID        int
	Name      string `gorm:"size:16; not null; unique"`
	Age       int    `gorm:"default:18"`
	CreatedAt time.Time
}

func main() {
	global.Connect()
	err := global.DB.AutoMigrate(&UserModel{})
	if err != nil {
		log.Fatal("表结构迁移失败：", err)
	}
	fmt.Println("user_models 表结构迁移成功")
}

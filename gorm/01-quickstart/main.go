package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// User 默认映射到复数表名 users, 字段首字母大写并对应表列名
type User struct {
	ID    uint
	Name  string
	Email string
}

func main() {
	godotenv.Load("../.env")
	dsn := os.Getenv("GORM_DSN")

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("连接数据库失败:", err)
		return
	}

	var userList []User
	if err := db.Find(&userList).Error; err != nil {
		fmt.Println("查询失败:", err)
		return
	}
	fmt.Printf("查询成功, 共 %d 条记录: %+v\n", len(userList), userList)
}

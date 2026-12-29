package main

import (
	"fmt"
	"os"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// User 默认映射到复数表名 users, 字段首字母大写并对应表列名
type User struct {
	ID    uint
	Name  string
	Email string
}

func loadDSN() string {
	if dsn := os.Getenv("GORM_DSN"); dsn != "" {
		return dsn
	}
	for _, p := range []string{".env", "../.env"} {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "GORM_DSN=") {
				return strings.TrimPrefix(line, "GORM_DSN=")
			}
		}
	}
	return "****:****@tcp(127.0.0.1:3306)/****?charset=utf8mb4&parseTime=True&loc=Local"
}

func main() {
	dsn := loadDSN()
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

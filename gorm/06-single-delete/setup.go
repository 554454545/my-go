package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func setup(run func(*gorm.DB)) {
	godotenv.Load("../.env")
	dsn := os.Getenv("GORM_DSN")
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	check(err)
	// 临时表仅当前连接可见，复制第五节的结构，不复制原表数据。
	err = db.Connection(func(tx *gorm.DB) error {
		check(tx.Exec("CREATE TEMPORARY TABLE lesson_users LIKE user_models").Error)
		check(tx.Exec("ALTER TABLE lesson_users ADD COLUMN deleted_at DATETIME(3) NULL").Error)
		check(tx.Exec("INSERT INTO lesson_users (name,age,created_at) VALUES ('枫枫',25,NOW()),('张三',18,NOW()),('李四',18,NOW()),('王五',25,NOW()),('枫枫1',25,NOW())").Error)
		run(tx.Debug())
		return nil
	})
	check(err)
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

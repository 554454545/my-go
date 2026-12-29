package main

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
	"my-go/gorm/04-single-query/model"
)

func query(db *gorm.DB) {
	// CreatedAt 是 time.Time，MySQL 连接串需包含 parseTime=true。
	var users []model.UserModel
	check(db.Find(&users).Error)
	fmt.Println("全部：", users)
	check(db.Find(&users, "age = ?", 18).Error)
	fmt.Println("18 岁：", users)

	// 分开接收，避免复用已有主键的结构体带入额外条件。
	var one, first, last model.UserModel
	check(db.Take(&one, 3).Error)
	fmt.Println("主键 3：", one)
	check(db.First(&first).Error)
	check(db.Last(&last).Error)
	fmt.Println("按主键升序、降序各取一条：", first, last)

	// Take 不指定排序。找不到时，和 First、Last 一样会返回错误。
	var missing model.UserModel
	err := db.Take(&missing, "name = ?", "枫枫2").Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("Take：未找到记录（预期结果）")
	} else {
		check(err)
	}
	result := db.Find(&users, "name = ?", "枫枫2")
	check(result.Error)
	fmt.Println("Find 未命中时的行数：", result.RowsAffected)
}

func main() {
	setup(query)
}

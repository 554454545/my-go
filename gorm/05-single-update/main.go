package main

import (
	"fmt"

	"gorm.io/gorm"
	"my-go/gorm/05-single-update/model"
)

func update(db *gorm.DB) {
	// Save 没有主键时插入，有主键时写入所有字段，包括零值。
	added := model.UserModel{Name: "枫枫3", Age: 25}
	check(db.Save(&added).Error)
	var user model.UserModel
	check(db.Take(&user, "name = ?", "张三").Error)
	user.Name = "张四"
	check(db.Save(&user).Error)

	// Model 中已有主键，下面只修改这一行。观察 Debug 输出。
	check(db.Model(&user).Update("age", 0).Error)
	// UpdateColumn 跳过更新钩子。
	check(db.Model(&user).UpdateColumn("age", 25).Error)

	// 结构体默认忽略零值，年龄仍是 25。
	check(db.Model(&user).Updates(model.UserModel{Name: "张三", Age: 0}).Error)
	showAge(db, user.ID)
	// map 可以明确写入 0。
	check(db.Model(&user).Updates(map[string]any{"age": 0}).Error)
	showAge(db, user.ID)
	// 在数据库中直接加 1。
	check(db.Model(&user).Update("age", gorm.Expr("age + ?", 1)).Error)
	showAge(db, user.ID)
}

func showAge(db *gorm.DB, id int) {
	var current model.UserModel
	check(db.Take(&current, id).Error)
	fmt.Println(current.Name, "当前年龄：", current.Age)
}

func main() {
	setup(update)
}

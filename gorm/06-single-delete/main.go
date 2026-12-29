package main

import (
	"fmt"

	"gorm.io/gorm"
	"my-go/gorm/06-single-delete/model"
)

func remove(db *gorm.DB) {
	// 普通模型：按主键和主键列表物理删除。
	check(db.Delete(&model.UserModel{}, 5).Error)
	check(db.Delete(&model.UserModel{}, []int{1, 4}).Error)

	// 软删除张三，只更新 deleted_at。
	var user model.SoftUser
	check(db.Take(&user, "name = ?", "张三").Error)
	check(db.Delete(&user).Error)
	var users []model.SoftUser
	check(db.Find(&users, "name = ?", "张三").Error)
	fmt.Println("普通查询找到张三：", len(users))
	check(db.Unscoped().Find(&users, "name = ?", "张三").Error)
	fmt.Println("包含软删除记录：", users)

	// Unscoped 配合 Delete 才会真正删除这条软删除记录。
	check(db.Unscoped().Delete(&user).Error)
	check(db.Unscoped().Find(&users, "name = ?", "张三").Error)
	fmt.Println("物理删除后：", len(users))
	// 条件删除：清理临时表里剩下的 18 岁用户。
	check(db.Where("age = ?", 18).Delete(&model.UserModel{}).Error)
}

func main() {
	setup(remove)
}

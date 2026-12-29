package main

import (
	"fmt"
	"gorm.io/gorm"

	"my-go/gorm/03-single-insert/model"
)

func insert(db *gorm.DB) {
	// 单条插入，观察 ID 和创建时间回填。
	user := model.UserModel{Name: "枫枫", Age: 25}
	check(db.Create(&user).Error)
	fmt.Printf("单条：%+v\n", user)

	// 批量插入，未填写年龄时使用默认值 18。
	users := []model.UserModel{{Name: "张三"}, {Name: "李四"}, {Name: "王五", Age: 25}}
	result := db.Create(&users)
	check(result.Error)
	fmt.Printf("批量新增 %d 行：%+v\n", result.RowsAffected, users)
	// 试试重复插入张三，观察唯一约束报错：
	// check(db.Create(&model.UserModel{Name:"张三"}).Error)
}

func main() {
	setup(insert)
}

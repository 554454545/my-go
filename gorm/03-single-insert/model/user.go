package model

import (
	"errors"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type UserModel struct {
	ID        int
	Name      string `gorm:"size:16; not null; unique"`
	Age       int    `gorm:"default:18"`
	CreatedAt time.Time
}

func (UserModel) TableName() string {
	return "lesson_users"
}

// 钩子返回错误时，GORM 不会执行这次插入。
func (u *UserModel) BeforeCreate(tx *gorm.DB) error {
	fmt.Println("BeforeCreate:", u.Name)
	if u.Name == "" {
		return errors.New("姓名不能为空")
	}
	return nil
}

package model

import (
	"fmt"
	"time"

	"gorm.io/gorm"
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

func (u *UserModel) BeforeDelete(tx *gorm.DB) error {
	fmt.Println("触发 BeforeDelete")
	return nil
}

// 同一张临时表，模型加上 gorm.DeletedAt 字段后启用软删除。
type SoftUser struct {
	UserModel
	DeletedAt gorm.DeletedAt
}

func (SoftUser) TableName() string {
	return "lesson_users"
}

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

func (u *UserModel) BeforeUpdate(tx *gorm.DB) error {
	fmt.Println("触发 BeforeUpdate")
	return nil
}

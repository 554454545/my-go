package model

import (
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

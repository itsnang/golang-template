package user

import "gorm.io/gorm"

func (UserModel) TableName() string {
	return "users"
}

type UserModel struct {
	gorm.Model
	Name  string `json:"name"`
	Email string `gorm:"uniqueIndex"`
}

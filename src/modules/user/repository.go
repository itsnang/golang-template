package user

import "gorm.io/gorm"

type IUserRepository interface {
	FindAll() ([]*UserModel, error)
}

type userRepository struct {
	db *gorm.DB
}

func InitializedRepository(db *gorm.DB) IUserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindAll() ([]*UserModel, error) {
	var response []*UserModel
	result := r.db.Find(&response)
	return response, result.Error
}

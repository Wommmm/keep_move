package repository

import (
	"go-learning/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// 查询所有用户
func (r *UserRepository) GetAll(name string) ([]model.User, error) {
	users := make([]model.User, 0)
	query := r.db
	if name != "" {
		query = query.Where("name = ?", name)
	}
	err := query.Find(&users).Error
	return users, err
}

// 根据 ID 查询用户
func (r *UserRepository) GetByID(id uint) (*model.User, error) {
	var user model.User

	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// 创建用户
func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// 更新用户
func (r *UserRepository) Update(id uint, name string, age int) error {
	result := r.db.Model(&model.User{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"name": name,
			"age":  age,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// 删除用户
func (r *UserRepository) Delete(id uint) error {
	result := r.db.Delete(&model.User{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

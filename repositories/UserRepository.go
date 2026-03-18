package repositories

import (
	"errors"
	"fmt"
	apptypes "go_gin_web_test/appTypes"
	"go_gin_web_test/models"

	"gorm.io/gorm"
)

// UserRepository 结构体
type UserRepository struct {
	mainDb apptypes.MainDB
}

// NewUserRepository 构造函数
func NewUserRepository(mainDb apptypes.MainDB) *UserRepository {
	return &UserRepository{mainDb: mainDb}
}

// Create 创建用户
func (r *UserRepository) Create(user *models.UserBasic) error {
	return r.mainDb.Create(user).Error
}

// FindByID 根据ID查找
func (r *UserRepository) FindByID(id uint) (*models.UserBasic, error) {
	var user models.UserBasic
	err := r.mainDb.First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // 返回 nil 表示未找到
	}
	return &user, err
}

// FindByEmail 根据邮箱查找
func (r *UserRepository) FindByEmail(email string) (*models.UserBasic, error) {
	var user models.UserBasic
	err := r.mainDb.Where("email = ?", email).First(&user).Error
	return &user, err
}

// FindByPhone 根据电话查找
func (r *UserRepository) FindByPhone(email string) (*models.UserBasic, error) {
	var user models.UserBasic
	err := r.mainDb.Where("phone = ?", email).First(&user).Error
	return &user, err
}

// Update 更新用户
func (r *UserRepository) Update(user *models.UserBasic) error {
	return r.mainDb.Save(user).Error
}

// Delete 删除用户（软删除）
func (r *UserRepository) Delete(id uint) error {
	return r.mainDb.Delete(&models.UserBasic{}, id).Error
}

// List 用户列表
func (r *UserRepository) List(page, pageSize int) ([]models.UserBasic, int64, error) {
	var users []models.UserBasic
	var total int64

	r.mainDb.Model(&models.UserBasic{}).Count(&total)
	fmt.Printf("%v,%v", page, pageSize)
	offset := (page - 1) * pageSize
	err := r.mainDb.Offset(offset).Limit(pageSize).Find(&users).Error

	return users, total, err
}

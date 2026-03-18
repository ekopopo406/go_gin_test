package services

import (
	"context"
	"go_gin_web_test/models"
)

type UserServices interface {
	SendSomethings(ctx context.Context, topic string, key []byte, value models.CreateUserInput)

	// CreateUser 创建用户的业务逻辑
	CreateUser(input *models.CreateUserInput) (*models.UserBasic, error)
	// UpdateUser 更新用户信息
	UpdateUser(input *models.UpdateUserInput) (*models.UserBasic, error)

	SearchUser(input *models.SearchUserInput) ([]models.UserBasic, int64, error)

	GetUserByID(id uint) (*models.UserBasic, error)
}

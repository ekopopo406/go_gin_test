package impl

import (
	"context"
	"errors"
	"go_gin_web_test/models"
	"go_gin_web_test/repositories"
	"go_gin_web_test/services"

	"golang.org/x/crypto/bcrypt"
)

// UserService 业务逻辑层
type UserServiceImpl struct {
	userRepo     *repositories.UserRepository
	kafkaService services.KafkaServices
}

// NewUserService 构造函数
func NewUserServiceImpl(userRepo *repositories.UserRepository, kafkaService services.KafkaServices) services.UserServices {
	return &UserServiceImpl{userRepo: userRepo, kafkaService: kafkaService}
}

func (s *UserServiceImpl) SendSomethings(ctx context.Context, topic string, key []byte, value models.CreateUserInput) {
	s.kafkaService.Publish(ctx, topic, key, value)
}

// CreateUser 创建用户的业务逻辑
func (s *UserServiceImpl) CreateUser(input *models.CreateUserInput) (*models.UserBasic, error) {
	// 1. 验证输入
	if input.Name == "" {
		return nil, errors.New("用户名不能为空")
	}

	// 2. 检查电话是否已存在
	existingUser, _ := s.userRepo.FindByPhone(input.PhoneNumber)
	if existingUser != nil {
		return nil, errors.New("DUPLIC_PHONE")
	}

	// 3. 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 4. 创建用户对象
	user := &models.UserBasic{
		Name:     input.Name,
		Phone:    input.PhoneNumber,
		Password: string(hashedPassword),
	}

	// 5. 保存到数据库
	err = s.userRepo.Create(user)
	return user, err
}

// UpdateUserInput 更新用户输入
type UpdateUserInput struct {
	ID   uint
	Name string
	Age  int
}

// UpdateUser 更新用户信息
func (s *UserServiceImpl) UpdateUser(input *models.UpdateUserInput) (*models.UserBasic, error) {
	// 1. 查找用户
	user, err := s.userRepo.FindByID(input.ID)
	if err != nil || user == nil {
		return nil, errors.New("用户不存在")
	}

	// 2. 更新字段
	if input.Name != "" {
		user.Name = input.Name
	}

	// 3. 保存
	err = s.userRepo.Update(user)
	return user, err
}

func (s *UserServiceImpl) SearchUser(input *models.SearchUserInput) ([]models.UserBasic, int64, error) {

	// 1. 查找用户
	users, total, err := s.userRepo.List(input.Page, input.PageSize)
	if err != nil || users == nil {
		return nil, 0, errors.New("用户不存在")
	}

	return users, total, err
}

func (s *UserServiceImpl) GetUserByID(id uint) (*models.UserBasic, error) {

	// 1. 查找用户
	user, err := s.userRepo.FindByID(id)
	if err != nil || user == nil {
		return nil, errors.New("用户不存在")
	}

	return user, err
}

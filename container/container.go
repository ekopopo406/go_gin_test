package container

import (
	apptypes "go_gin_web_test/appTypes"
	"go_gin_web_test/controllers"
	initconfig "go_gin_web_test/initConfig"
	"go_gin_web_test/repositories"
	"go_gin_web_test/services"
)

type Container struct {
	DB             apptypes.MainDB
	MainLog        *apptypes.MainLog
	UserRepo       *repositories.UserRepository
	UserService    services.UserServices
	UserController *controllers.UserController
	AuthController *controllers.AuthController
	RedisService   services.RedisServices
	AuthService    services.AuthServices
	KafkaService   services.KafkaServices
	CommonService  services.CommonServices
}

// NewContainer 现在由 wire 生成
func NewContainer(cfg *initconfig.Config) (*Container, error) {
	return InitializeContainer(cfg)
}

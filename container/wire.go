//go:build wireinject
// +build wireinject

package container

import (
	"go_gin_web_test/controllers"
	initconfig "go_gin_web_test/initConfig"
	"go_gin_web_test/repositories"
	"go_gin_web_test/services/impl"

	"github.com/google/wire"
)

// InitializeContainer 注入点
func InitializeContainer(cfg *initconfig.Config) (*Container, error) {
	wire.Build(
		// 提取所有需要的配置字段
		wire.FieldsOf(new(*initconfig.Config),
			"App",       //总工程配置
			"Database",  // 数据库配置
			"Redis",     // Redis 配置
			"JwtInfo",   // JWT 配置
			"Log",       // 日志配置
			"KafkaInfo", // Kafka 配置
		),

		// 基础Provider：直接使用你编写的函数，它们接收 *initconfig.Config 并返回具体依赖
		ProvideLog,          //返回全局log配置
		ProvideDB,           // 返回 *gorm.DB
		ProvideRedisService, // 返回 *redis.Client
		ProvideKafka,        // 返回 *kgo.Client

		// Repository Provider
		repositories.NewUserRepository, // 它需要 *gorm.DB，wire会自动注入 provideDB 的结果

		// Service Providers

		impl.NewUserServiceImpl,
		impl.NewRedisServiceImpl,
		impl.NewKafkaServiceImpl,
		impl.NewCommonServiceImpl, // 假设它依赖 RedisService 或 *redis.Client
		impl.NewAuthServiceImpl,   // 它依赖 UserRepository, *redis.Client, 和 JWT配置

		// Controller Providers
		controllers.NewUserController, // 它依赖 UserService 和 *redis.Client
		controllers.NewAuthController, // 它依赖 AuthService 和 CommonService

		// 告诉Wire如何构造Container
		wire.Struct(new(Container), "*"),
	)
	// 这个返回值是给wire生成代码用的占位符，实际调用时不会执行到这里
	return &Container{}, nil
}

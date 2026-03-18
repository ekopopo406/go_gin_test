package main

import (
	"flag"
	"fmt"
	"go_gin_web_test/container"
	"go_gin_web_test/i18n"
	initconfig "go_gin_web_test/initConfig"
	"go_gin_web_test/routers"
	"log"
	"net/http"
)

func main() {
	// 命令行参数
	var configPath string
	flag.StringVar(&configPath, "application", "/", "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := initconfig.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 打印配置信息
	printConfig(cfg)

	// 使用配置
	startServer(cfg)
}

func printConfig(cfg *initconfig.Config) {
	fmt.Println("========== 应用配置 ==========")
	fmt.Printf("应用名称: %s\n", cfg.App.Name)
	fmt.Printf("应用版本: %s\n", cfg.App.Version)
	fmt.Printf("监听端口: %d\n", cfg.App.Port)
	fmt.Printf("运行模式: %s\n", cfg.App.Mode)

	fmt.Println("\n========== 数据库配置 ==========")
	fmt.Printf("数据库类型: %s\n", cfg.Database.Driver)
	fmt.Printf("数据库地址: %s:%d\n", cfg.Database.Host, cfg.Database.Port)
	fmt.Printf("数据库名称: %s\n", cfg.Database.DBName)
	fmt.Printf("最大连接数: %d\n", cfg.Database.MaxConnections)

	fmt.Println("\n========== Redis配置 ==========")
	fmt.Printf("Redis地址: %s:%d\n", cfg.Redis.Host, cfg.Redis.Port)
	fmt.Printf("Redis DB: %d\n", cfg.Redis.DB)
	fmt.Printf("连接池大小: %d\n", cfg.Redis.PoolSize)

	fmt.Println("\n========== 日志配置 ==========")
	fmt.Printf("日志级别: %s\n", cfg.Log.Level)
	fmt.Printf("输出位置: %s\n", cfg.Log.OutputPath)
	if cfg.Log.OutputPath != "" {
		fmt.Printf("日志文件: %s\n", cfg.Log.ErrorPath)
	}

	fmt.Println("\n========== JWT配置 ==========")
	fmt.Printf("AccessSecret: %s\n", cfg.JwtInfo.AccessSecret)
	fmt.Printf("RefreshSecret: %s\n", cfg.JwtInfo.RefreshSecret)
	fmt.Printf("AccessTTL: %s\n", cfg.JwtInfo.AccessTTL)
	fmt.Printf("RefreshTTL: %s\n", cfg.JwtInfo.RefreshTTL)

	fmt.Println("\n========== Kafka配置 ==========")
	fmt.Printf("KafkaBrokers: %s\n", cfg.KafkaInfo.KafkaBrokers)

	// fmt.Println("\n========== 功能开关 ==========")
	// fmt.Printf("启用Metrics: %v\n", cfg.Features.EnableMetrics)
	// fmt.Printf("启用Swagger: %v\n", cfg.Features.EnableSwagger)
	// fmt.Printf("允许的域名: %v\n", cfg.Features.AllowedOrigins)
}

func startServer(cfg *initconfig.Config) {
	// 这里模拟启动服务器
	fmt.Printf("\n========== 启动服务 ==========\n")
	fmt.Printf("服务启动在 http://localhost:%d\n", cfg.App.Port)

	if cfg.IsDevelopment() {
		fmt.Println("当前为开发环境，已开启调试模式")
	}

	// 获取数据库连接字符串
	if cfg.Database.Driver != "" {
		fmt.Printf("数据库连接: %s\n", cfg.Database.DSN())

		//实例化DI
		var instanContainer, err = container.InitializeContainer(cfg)

		if err != nil {
			log.Fatalf("加载配置失败: %v", err)
		}

		if err := i18n.Init("./locales"); err != nil {
			panic("初始化国际化失败: " + err.Error())
		}
		router := routers.SetupRouter(instanContainer)
		// 实际开发中，这里会启动HTTP服务器
		srv := &http.Server{
			Addr:    fmt.Sprintf(":%d", cfg.App.Port),
			Handler: router,
		}
		srv.ListenAndServe()
	}

}

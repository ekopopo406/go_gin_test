package initconfig

import (
	"fmt"
	apptypes "go_gin_web_test/appTypes"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"gorm.io/gorm/logger"
)

// AppConfig 应用配置
type AppConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
	Port    int    `mapstructure:"port"`
	Mode    string `mapstructure:"mode"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver          string `mapstructure:"driver"`
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	MaxConnections  int    `mapstructure:"max_connections"`
	IdleConnections int    `mapstructure:"idle_connections"`
	SSLMode         string `mapstructure:"ssl_mode"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"dbname"`
	PoolSize int    `mapstructure:"pool_size"`
}

type JwtConfig struct {
	AccessSecret  string `mapstructure:"JWT_ACCESS_SECRET"`
	RefreshSecret string `mapstructure:"JWT_REFRESH_SECRET"`
	AccessTTL     string `mapstructure:"JWT_ACCESS_TTL"`  // 例如: 15 * time.Minute
	RefreshTTL    string `mapstructure:"JWT_REFRESH_TTL"` // 例如: 7 * 24 * time.Hour
}

// DSN 获取数据库连接字符串
func (c *DatabaseConfig) DSN() string {

	switch c.Driver {
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			c.Username, c.Password, c.Host, c.Port, c.DBName)
	case "postgres":
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			c.Host, c.Port, c.Username, c.Password, c.DBName, c.SSLMode)
	default:
		return ""
	}
}

// kafka 配置
type KafkaConfig struct {
	KafkaBrokers string `mapstructure:"seedBorker"`
}

type LogConfig struct {
	Level      string `mapstructure:"level"`       // debug, info, warn, error
	Encoding   string `mapstructure:"encoding"`    // console 或 json
	OutputPath string `mapstructure:"output_path"` // 文件路径，为空则输出到控制台
	ErrorPath  string `mapstructure:"error_path"`  // 错误日志单独文件（可选）
	// 轮转配置
	MaxSize     int    `mapstructure:"max_size"`      // 每个日志文件最大MB
	MaxBackups  int    `mapstructure:"max_backups"`   // 保留旧文件最大个数
	MaxAge      int    `mapstructure:"max_age"`       // 保留旧文件最大天数
	Compress    bool   `mapstructure:"compress"`      // 是否压缩
	ShowGormSQL string `mapstructure:"zapGorm.level"` // gorm SQL 日志级别：silent / error / warn / info （debug 用 info 代替）
}

// 返回封装后的 Log 和 Sugar 类型，以及可能的错误
func InitLogConfig(cfg *LogConfig) (*apptypes.MainLog, error) {
	// 1. 设置日志级别
	var level zapcore.Level
	err := level.UnmarshalText([]byte(cfg.Level))
	if err != nil {
		level = zapcore.InfoLevel
	}

	// 2. 配置编码器
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

	var encoder zapcore.Encoder
	if cfg.Encoding == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// 3. 创建日志目录
	if cfg.OutputPath != "" {
		logDir := filepath.Dir(cfg.OutputPath)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			log.Printf("创建日志目录失败: %v", err)
			return nil, nil
		}
	}

	if cfg.ErrorPath != "" {
		logDir := filepath.Dir(cfg.ErrorPath)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			log.Printf("创建错误日志目录失败: %v", err)
			return nil, nil
		}
	}

	// 4. 构建日志写入器
	var cores []zapcore.Core
	var writeSyncers []zapcore.WriteSyncer

	// 控制台输出
	consoleWriter := zapcore.Lock(os.Stdout)
	consoleCore := zapcore.NewCore(encoder, consoleWriter, level)
	cores = append(cores, consoleCore)
	writeSyncers = append(writeSyncers, consoleWriter)

	// 文件输出
	if cfg.OutputPath != "" {
		lumberjackLogger := &lumberjack.Logger{
			Filename:   cfg.OutputPath,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}

		fileWriter := zapcore.AddSync(lumberjackLogger)
		fileCore := zapcore.NewCore(encoder, fileWriter, level)
		cores = append(cores, fileCore)
		writeSyncers = append(writeSyncers, fileWriter)

		// 写入一条测试日志，确认文件写入正常
		fmt.Fprintf(fileWriter, "=== 日志系统初始化成功: %s ===\n", time.Now().Format(time.RFC3339))
	}

	// 错误日志文件
	if cfg.ErrorPath != "" {
		lumberjackLogger := &lumberjack.Logger{
			Filename:   cfg.ErrorPath,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}

		errWriter := zapcore.AddSync(lumberjackLogger)
		errLevelEnabler := zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
			return lvl >= zapcore.ErrorLevel
		})
		errCore := zapcore.NewCore(encoder, errWriter, errLevelEnabler)
		cores = append(cores, errCore)
		writeSyncers = append(writeSyncers, errWriter)
	}

	// 5. 合并所有核心
	combinedCore := zapcore.NewTee(cores...)

	// 6. 创建 Logger
	zapLogger := zap.New(combinedCore,
		zap.AddCaller(),
		zap.AddCallerSkip(1),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)

	// 8. 封装返回
	log := &apptypes.MainLog{
		Logger: zapLogger,
		Sugar:  zapLogger.Sugar(),
	}

	// 写入一条测试日志
	log.Sugar.Info("日志系统初始化成功1")
	log.Logger.Info("日志系统初始化成功2")
	return log, nil
}

// 简易log
func InitDefaultLog() (*apptypes.MainLog, error) {
	defaultCfg := &LogConfig{
		Level:      "info",
		Encoding:   "console",
		OutputPath: "", // 只输出到控制台
	}
	return InitLogConfig(defaultCfg)
}

// Config 总配置结构体
type Config struct {
	App       AppConfig      `mapstructure:"app"`
	Database  DatabaseConfig `mapstructure:"database"`
	Redis     RedisConfig    `mapstructure:"redis"`
	Log       LogConfig      `mapstructure:"log"`
	JwtInfo   JwtConfig      `mapstructure:"jwt"`
	KafkaInfo KafkaConfig    `mapstructure:"kafka"`

	//ThirdParty ThirdPartyConfig `mapstructure:"third_party"`
	//Features   FeaturesConfig   `mapstructure:"features"`
}

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigName("application")   // 配置文件名称(无扩展名)
	viper.SetConfigType("yaml")          // 如果配置文件没有扩展名，需要设置类型
	viper.AddConfigPath(configPath)      // 查找配置文件路径
	viper.AddConfigPath(".")             // 还可以在工作目录查找
	viper.AddConfigPath("./initConfig")  // 在config目录查找
	viper.AddConfigPath("../initConfig") // 在上级目录的config查找

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 打印配置文件路径（调试用）
	fmt.Println("使用配置文件:", viper.ConfigFileUsed())

	var config Config

	// 将配置解析到结构体
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	// 验证配置
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	return &config, nil
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.App.Name == "" {
		return fmt.Errorf("app.name 不能为空")
	}

	if c.App.Port <= 0 || c.App.Port > 65535 {
		return fmt.Errorf("app.port 必须是有效的端口号(1-65535)")
	}

	if c.Database.Driver != "" {
		if c.Database.Host == "" {
			return fmt.Errorf("database.host 不能为空")
		}
		if c.Database.Port <= 0 {
			return fmt.Errorf("database.port 必须大于0")
		}
	}

	return nil
}

func GetLogLevel(levelStr string, appMode string) logger.LogLevel {
	switch levelStr {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	case "debug":
		return logger.Info // GORM 没有 Debug 级别，用 Info 代替
	}

	// 默认值：生产环境只打印错误，开发环境打印所有 SQL
	if appMode == "production" {
		return logger.Error
	}
	return logger.Info
}

// GetMode 获取应用模式
func (c *Config) GetMode() string {
	return c.App.Mode
}

// IsProduction 判断是否为生产环境
func (c *Config) IsProduction() bool {
	return c.App.Mode == "production"
}

// IsDevelopment 判断是否为开发环境
func (c *Config) IsDevelopment() bool {
	return c.App.Mode == "development"
}

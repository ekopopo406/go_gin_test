package container

import (
	"context"
	apptypes "go_gin_web_test/appTypes"
	initconfig "go_gin_web_test/initConfig"
	"log"
	"os"
	"strconv"
	"time"

	zapgorm "moul.io/zapgorm2"

	"github.com/redis/go-redis/v9"
	"github.com/twmb/franz-go/pkg/kgo"
)

func ProvideLog(cfgLog *initconfig.LogConfig) (*apptypes.MainLog, error) {
	return initconfig.InitLogConfig(cfgLog)
}

// provideDB 需要 Config 和 Logger
func ProvideDB(cfgApp *initconfig.AppConfig, cfgDB *initconfig.DatabaseConfig, cfgLog *initconfig.LogConfig, zapLogger *apptypes.MainLog) apptypes.MainDB {
	// 用 zap 创建 GORM 专用的 logger
	gormZapLogger := zapgorm.New(zapLogger.Logger)

	gormLogLevel := initconfig.GetLogLevel(cfgLog.ShowGormSQL, cfgApp.Mode)

	gormLogger := gormZapLogger.LogMode(gormLogLevel)

	db := initconfig.GetDBConnectWithLogger(cfgDB.DSN(), gormLogger)

	return apptypes.MainDB{DB: db}
}

// provideRedisService 需要 Config
func ProvideRedisService(cfg *initconfig.RedisConfig) apptypes.MainRedis {

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Host + ":" + strconv.Itoa(cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 可选：在这里做连接测试
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		// 根据项目需要：panic、返回 error、log.Fatal 等
		panic("failed to connect to redis: " + err.Error())
	}
	return apptypes.MainRedis{Client: rdb}
}

// provideKafka 需要 Config
func ProvideKafka(cfg *initconfig.KafkaConfig) apptypes.MainKafka {
	kafkaOpts := []kgo.Opt{
		kgo.SeedBrokers(cfg.KafkaBrokers), // []string 从配置读
		kgo.WithLogger(kgo.BasicLogger(os.Stdout, kgo.LogLevelInfo, nil)),
		kgo.AllowAutoTopicCreation(), // 开发方便，生产慎用
		kgo.ProducerBatchCompression(kgo.SnappyCompression()),
		kgo.RequiredAcks(kgo.AllISRAcks()),       // 安全
		kgo.ProducerBatchMaxBytes(1_000_000),     // 1MB
		kgo.ProducerLinger(5 * time.Millisecond), // 小延迟高吞吐
	}

	client, err := kgo.NewClient(kafkaOpts...)
	if err != nil {
		log.Fatalf("kafka client init fail: %v", err)
	}
	return apptypes.MainKafka{Client: client}
}

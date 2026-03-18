package apptypes

import (
	"github.com/redis/go-redis/v9"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/gorm"
)

type MainDB struct{ *gorm.DB }

type MainRedis struct{ *redis.Client }

type MainKafka struct{ *kgo.Client }

type MainLog struct {
	Logger *zap.Logger
	Sugar  *zap.SugaredLogger
}

type LogExtras struct {
	EncoderCfg  zapcore.EncoderConfig
	WriteSyncer zapcore.WriteSyncer // 直接复用 syncer
}

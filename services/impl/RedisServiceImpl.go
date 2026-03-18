package impl

import (
	"context"
	"fmt"
	apptypes "go_gin_web_test/appTypes"
	"go_gin_web_test/services"
	"reflect"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore 封装 redis 客户端，方便以后加方法
type RedisServiceImpl struct {
	mainRedis apptypes.MainRedis
}

// NewRedisStore 创建 redis 客户端
func NewRedisServiceImpl(mainRedis apptypes.MainRedis) services.RedisServices {
	return &RedisServiceImpl{mainRedis: mainRedis}
}

// 接口实现
func (s *RedisServiceImpl) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return s.mainRedis.Set(ctx, key, value, expiration).Err()
}

func (s *RedisServiceImpl) Get(ctx context.Context, key string) (any, error) {
	return s.mainRedis.Get(ctx, key).Result()
}

func (s *RedisServiceImpl) Delete(ctx context.Context, key string) error {
	return s.mainRedis.Del(ctx, key).Err()
}

func (s *RedisServiceImpl) Exists(ctx context.Context, key string) (bool, error) {
	exists, err := s.mainRedis.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

// Any Key Exist Check
func (r *RedisServiceImpl) IsExistKeyValue(ctx context.Context, key string, expected interface{}) (bool, error) {
	// 检查 key 是否存在
	exists, err := r.mainRedis.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}

	if exists == 0 {
		return false, nil
	}

	// 获取 Redis 中的值（总是字符串）
	redisVal, err := r.mainRedis.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return false, nil
		}
		return false, err
	}

	// 根据期望值的类型进行转换和比较
	switch v := expected.(type) {
	case string:
		return redisVal == v, nil
	case int, int8, int16, int32, int64:
		// 将 Redis 字符串转为 int 比较
		redisInt, err := strconv.ParseInt(redisVal, 10, 64)
		if err != nil {
			return false, nil
		}
		return redisInt == reflect.ValueOf(v).Int(), nil
	case float32, float64:
		redisFloat, err := strconv.ParseFloat(redisVal, 64)
		if err != nil {
			return false, nil
		}
		return redisFloat == reflect.ValueOf(v).Float(), nil
	case bool:
		redisBool, err := strconv.ParseBool(redisVal)
		if err != nil {
			return false, nil
		}
		return redisBool == v, nil
	default:
		// 默认转为字符串比较
		return redisVal == fmt.Sprint(v), nil
	}

}

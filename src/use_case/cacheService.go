package usecase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
)

type RedisCacheService struct {
	Ctx         context.Context
	Host        string
	Port        int
	RedisClient *redis.Client
}

func NewRedisCacheService(host string, port int) (*RedisCacheService, error) {
	url := fmt.Sprintf("%s:%s", host, strconv.Itoa(port))
	redis := redis.NewClient(
		&redis.Options{

			Addr: url,
		},
	)
	ctx := context.Background()
	if _, err := redis.Ping(ctx).Result(); err != nil {
		return nil, err
	}
	service := &RedisCacheService{
		Host:        host,
		Port:        port,
		RedisClient: redis,
		Ctx:         ctx,
	}

	return service, nil
}

func (rc *RedisCacheService) GetItem(key string) (bytes.Buffer, error) {
	if key == "" {
		return bytes.Buffer{}, errors.New("key should not empty")
	}
	strBuf, err := rc.RedisClient.Get(rc.Ctx, key).Result()
	var buf bytes.Buffer
	if err != nil {
		return bytes.Buffer{}, err
	}
	buf.WriteString(strBuf)
	return buf, nil
}

func (rc *RedisCacheService) SetItem(key string, buff bytes.Buffer) error {
	if key == "" {
		return errors.New("key should not empty")
	}
	err := rc.RedisClient.Set(rc.Ctx, key, buff.Bytes(), 0).Err()
	if err != nil {
		return err
	}
	return nil
}

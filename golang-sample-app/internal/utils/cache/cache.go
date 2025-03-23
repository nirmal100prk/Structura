package cache

import (
	"context"
	"golang-test/config"
	"log"

	"github.com/redis/go-redis/v9"
)

type rClient struct {
	rdb *redis.Client
	cfg config.Config
}

type CacheService interface {
	SetValues(ctx context.Context, key string, value string) error
	GetValues(ctx context.Context, key string) (string, error)
}

func NewCacheService(rdb *redis.Client, cfg config.Config) CacheService {
	return &rClient{
		rdb: rdb,
		cfg: cfg,
	}
}

func NewRedisClient(ctx context.Context, cfg config.Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisHostPort,
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Println("redis connection failed " + err.Error())
		return nil, err
	}
	log.Println("redis connected: ", pong)
	return rdb, nil
}

func (rdb *rClient) SetValues(ctx context.Context, key string, value string) error {

	resp := rdb.rdb.HSet(ctx, rdb.cfg.RedisRoleAccessKey, key, value)
	if resp.Err() != nil {
		return resp.Err()
	}
	return nil
}

func (rdb *rClient) GetValues(ctx context.Context, key string) (string, error) {

	val, err := rdb.rdb.HGet(ctx, rdb.cfg.RedisRoleAccessKey, key).Result()
	if err != nil {
		return "", err
	}

	return val, nil
}

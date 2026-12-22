package redis

import (
	"growlink/internal/shared/config"
	"strconv"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient() (*redis.Client, error) {
	dbnum, err := strconv.Atoi(config.GetRedisDB())
	if err != nil {
		return nil, err
	}

	poolsize, err := strconv.Atoi(config.GetRedisPoolsize())
	if err != nil {
		return nil, err
	}

	cli := redis.NewClient(&redis.Options{
		Addr:       config.GetRedisEndpoint(),
		Password:   config.GetRedisPassword(),
		DB:         dbnum,
		PoolSize:   poolsize,
		MaxRetries: 5,
	})
	return cli, nil
}

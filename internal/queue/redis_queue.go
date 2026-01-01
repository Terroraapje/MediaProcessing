package queue

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client *redis.Client
	key    string
}

func NewRedisQueue(addr, password string, db int, key string) *RedisQueue {
	return &RedisQueue{
		client: redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password,
			DB:       db,
		}),
		key: key,
	}
}

func (q *RedisQueue) Enqueue(ctx context.Context, jobID int64) error {
	return q.client.RPush(ctx, q.key, strconv.FormatInt(jobID, 10)).Err()
}

func (q *RedisQueue) Dequeue(ctx context.Context) (int64, error) {
	for {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		default:
		}
		res, err := q.client.BRPop(ctx, 1*time.Second, q.key).Result()
		if errors.Is(err, redis.Nil) {
			continue
		}
		if err != nil {
			return 0, err
		}

		id, err := strconv.ParseInt(res[1], 10, 64)
		if err != nil {
			return 0, err
		}
		return id, nil
	}
}

package database

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	Client *redis.Client
}

func NewRedisClient(url string) *RedisClient {
	opt, err := redis.ParseURL(url)
	if err != nil {
		panic(err)
	}
	
	client := redis.NewClient(opt)
	
	// Test connection
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		panic(err)
	}
	
	return &RedisClient{Client: client}
}

func (r *RedisClient) Close() error {
	return r.Client.Close()
}

func (r *RedisClient) SetJob(ctx context.Context, jobID string, job interface{}) error {
	key := "job:" + jobID
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	
	return r.Client.Set(ctx, key, data, 24*time.Hour).Err()
}

func (r *RedisClient) GetJob(ctx context.Context, jobID string, dest interface{}) error {
	key := "job:" + jobID
	data, err := r.Client.Get(ctx, key).Result()
	if err != nil {
		return err
	}
	
	return json.Unmarshal([]byte(data), dest)
}

func (r *RedisClient) DeleteJob(ctx context.Context, jobID string) error {
	key := "job:" + jobID
	return r.Client.Del(ctx, key).Err()
}

func (r *RedisClient) SetJobStatus(ctx context.Context, jobID, status string) error {
	key := "job_status:" + jobID
	return r.Client.Set(ctx, key, status, 24*time.Hour).Err()
}

func (r *RedisClient) GetJobStatus(ctx context.Context, jobID string) (string, error) {
	key := "job_status:" + jobID
	return r.Client.Get(ctx, key).Result()
}

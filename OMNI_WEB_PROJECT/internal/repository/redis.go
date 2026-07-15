package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"omnistore/internal/domain"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisRepository struct {
	client *redis.Client
}

func NewRedisRepository(client *redis.Client) domain.ProductRedisRepository {
	return &redisRepository{client: client}
}

func (r *redisRepository) Get(ctx context.Context, id int) (*domain.Product, error) {
	if r.client == nil {
		return nil, nil // Redis not available
	}
	
	val, err := r.client.Get(ctx, fmt.Sprintf("product:%d", id)).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, err
	}

	var p domain.Product
	err = json.Unmarshal([]byte(val), &p)
	return &p, err
}

func (r *redisRepository) Set(ctx context.Context, p *domain.Product) error {
	if r.client == nil {
		return nil
	}
	
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	// Cache for 10 minutes
	return r.client.Set(ctx, fmt.Sprintf("product:%d", p.ID), data, 10*time.Minute).Err()
}

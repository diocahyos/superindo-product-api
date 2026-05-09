package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"superindo-product-api/internal/product/entity"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	productKeyprefix  = "product:"
	productListPrefix = "products:"
	productTTL        = 5 * time.Minute
	productListTTL    = 2 * time.Minute
)

type productCacheRepository struct {
	repo  ProductRepository // the actual DB repository
	redis *redis.Client
	log   *slog.Logger
}

func NewProductCacheRepository(repo ProductRepository, redis *redis.Client, log *slog.Logger) ProductRepository {
	return &productCacheRepository{repo: repo, redis: redis, log: log}
}

func (r *productCacheRepository) Create(product *entity.Product) error {
	if err := r.repo.Create(product); err != nil {
		return err
	}
	r.invalidateListCache()
	return nil
}

func (r *productCacheRepository) FindAll(filter ProductFilter) ([]entity.Product, error) {
	ctx := context.Background()
	key := r.buildListKey(filter)

	// Try cache First
	cached, err := r.redis.Get(ctx, key).Result()
	if err == nil {
		var products []entity.Product
		if json.Unmarshal([]byte(cached), &products) == nil {
			r.log.Debug("cache hit", slog.String("key", key))
			return products, nil
		}
	}

	// Cache miss - query DB
	products, err := r.repo.FindAll(filter)
	if err != nil {
		return nil, err
	}

	// Store in cache
	if data, err := json.Marshal(products); err == nil {
		r.redis.Set(ctx, key, data, productListTTL)
	}

	r.log.Debug("cache miss", slog.String("key", key))
	return products, nil
}

func (r *productCacheRepository) FindByID(id string) (*entity.Product, error) {
	ctx := context.Background()
	key := productKeyprefix + id

	// Try cache first
	cached, err := r.redis.Get(ctx, key).Result()
	if err == nil {
		var product entity.Product
		if json.Unmarshal([]byte(cached), &product) == nil {
			r.log.Debug("cache hit", slog.String("key", key))
			return &product, nil
		}
	}

	// Cache miss - query DB
	product, err := r.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Store in cache
	if data, err := json.Marshal(product); err == nil {
		r.redis.Set(ctx, key, data, productTTL)
	}

	r.log.Debug("cache miss", slog.String("key", key))
	return product, nil
}

func (r *productCacheRepository) Update(product *entity.Product) error {
	if err := r.repo.Update(product); err != nil {
		return err
	}

	// Invalidate this product + all list caches
	r.redis.Del(context.Background(), productKeyprefix+product.ID)
	r.invalidateListCache()
	return nil
}

func (r *productCacheRepository) Delete(id string) error {
	if err := r.repo.Delete(id); err != nil {
		return err
	}

	// Invalidate this product + all list caches
	r.redis.Del(context.Background(), productKeyprefix+id)
	r.invalidateListCache()
	return nil
}

// buildListKey generates a cache key based on filter parameters.
func (r *productCacheRepository) buildListKey(filter ProductFilter) string {
	return fmt.Sprintf("%sname=%s&type=%s&sort=%s_%s",
		productListPrefix, filter.Name, filter.Type, filter.SortBy, filter.SortDir)
}

// invalidateListCache deletes all product list caches.
func (r *productCacheRepository) invalidateListCache() {
	ctx := context.Background()
	iter := r.redis.Scan(ctx, 0, productListPrefix+"*", 0).Iterator()
	for iter.Next(ctx) {
		r.redis.Del(ctx, iter.Val())
	}
}

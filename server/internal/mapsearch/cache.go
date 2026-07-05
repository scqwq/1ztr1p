package mapsearch

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	redis "github.com/redis/go-redis/v9"
)

type Cache interface {
	GetCities(ctx context.Context, key string) (*CitySearchResponse, error)
	SetCities(ctx context.Context, key string, response CitySearchResponse, ttl time.Duration) error
	GetPois(ctx context.Context, key string) (*PoiSearchResponse, error)
	SetPois(ctx context.Context, key string, response PoiSearchResponse, ttl time.Duration) error
	GetPoi(ctx context.Context, poiID string) (*Poi, error)
	SetPoi(ctx context.Context, poi Poi, ttl time.Duration) error
}

type redisCache struct {
	client *redis.Client
}

const mapSearchCachePrefix = "mapsearch:v2:"

func NewCache(client *redis.Client) Cache {
	return &redisCache{client: client}
}

func (c *redisCache) GetCities(ctx context.Context, key string) (*CitySearchResponse, error) {
	if c == nil || c.client == nil {
		return nil, nil
	}
	return database.GetJSON[CitySearchResponse](ctx, c.client, mapSearchCachePrefix+"cities:"+key)
}

func (c *redisCache) SetCities(ctx context.Context, key string, response CitySearchResponse, ttl time.Duration) error {
	if c == nil || c.client == nil {
		return nil
	}
	return database.SetJSON(ctx, c.client, mapSearchCachePrefix+"cities:"+key, response, ttl)
}

func (c *redisCache) GetPois(ctx context.Context, key string) (*PoiSearchResponse, error) {
	if c == nil || c.client == nil {
		return nil, nil
	}
	return database.GetJSON[PoiSearchResponse](ctx, c.client, mapSearchCachePrefix+"pois:"+key)
}

func (c *redisCache) SetPois(ctx context.Context, key string, response PoiSearchResponse, ttl time.Duration) error {
	if c == nil || c.client == nil {
		return nil
	}
	return database.SetJSON(ctx, c.client, mapSearchCachePrefix+"pois:"+key, response, ttl)
}

func (c *redisCache) GetPoi(ctx context.Context, poiID string) (*Poi, error) {
	if c == nil || c.client == nil {
		return nil, nil
	}
	return database.GetJSON[Poi](ctx, c.client, mapSearchCachePrefix+"poi:"+poiID)
}

func (c *redisCache) SetPoi(ctx context.Context, poi Poi, ttl time.Duration) error {
	if c == nil || c.client == nil {
		return nil
	}
	return database.SetJSON(ctx, c.client, mapSearchCachePrefix+"poi:"+poi.PoiID, poi, ttl)
}

type memoryDetailCache struct {
	mu    sync.RWMutex
	items map[string]memoryDetailItem
}

type memoryDetailItem struct {
	poi       Poi
	expiresAt time.Time
}

func newMemoryDetailCache() *memoryDetailCache {
	return &memoryDetailCache{items: make(map[string]memoryDetailItem)}
}

func (c *memoryDetailCache) Get(poiID string) (*Poi, bool) {
	c.mu.RLock()
	item, ok := c.items[poiID]
	c.mu.RUnlock()
	if !ok || time.Now().After(item.expiresAt) {
		if ok {
			c.mu.Lock()
			delete(c.items, poiID)
			c.mu.Unlock()
		}
		return nil, false
	}
	poi := item.poi
	return &poi, true
}

func (c *memoryDetailCache) Set(poi Poi, ttl time.Duration) {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	c.mu.Lock()
	c.items[poi.PoiID] = memoryDetailItem{
		poi:       poi,
		expiresAt: time.Now().Add(ttl),
	}
	c.mu.Unlock()
}

func cacheKey(parts ...any) string {
	return fmt.Sprint(parts...)
}

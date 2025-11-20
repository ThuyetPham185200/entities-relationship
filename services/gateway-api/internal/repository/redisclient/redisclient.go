package redisclient

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
	config *RedisConfig
}

var (
	instance *RedisClient
	once     sync.Once
	ctx      = context.Background()
)

type RedisConfig struct {
	Addr     string
	Password string
	DBNumber int
}

// InitSingleton - khởi tạo 1 lần duy nhất
func InitSingleton(addr, password string, db int) *RedisClient {
	once.Do(func() {
		rdb := redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password, // "" nếu không có password
			DB:       db,
		})

		// Test kết nối
		_, err := rdb.Ping(ctx).Result()
		if err != nil {
			panic(fmt.Sprintf("❌ Không kết nối được Redis: %v", err))
		}

		config := &RedisConfig{
			Addr:     addr,
			Password: password,
			DBNumber: db,
		}
		fmt.Println("✅ Redis connected:", addr)

		instance = &RedisClient{
			client: rdb,
			config: config,
		}
	})
	return instance
}

// GetInstance - lấy instance Redis
func GetInstance() *RedisClient {
	if instance == nil {
		panic("⚠ Redis chưa được init! Gọi InitSingleton trước.")
	}
	return instance
}

// Close - đóng kết nối Redis
func (r *RedisClient) Close() error {
	return r.client.Close()
}

// GetClient - lấy raw *redis.Client nếu cần
func (r *RedisClient) GetClient() *redis.Client {
	return r.client
}

// SetKey - set key với TTL
func (r *RedisClient) SetKey(key string, value interface{}, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

// GetKey - lấy value
func (r *RedisClient) GetKey(key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

// IncrKey - tăng giá trị integer
func (r *RedisClient) IncrKey(key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}

// RemoveAllKeysWithDB - xóa toàn bộ key trong DB chỉ định
func (r *RedisClient) RemoveAllKeys() error {
	// Tạo client trỏ vào DB cần xóa
	tmp := redis.NewClient(&redis.Options{
		Addr:     r.config.Addr,
		Password: r.config.Password,
		DB:       r.config.DBNumber,
	})

	return tmp.FlushDB(ctx).Err()
}

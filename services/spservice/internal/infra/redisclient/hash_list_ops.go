package redisclient

import (
	"context"
	"encoding/json"
)

// HSetList - lưu list string vào hash field
func (r *RedisClient) HSetList(key string, field string, values []string) error {
	data, err := json.Marshal(values)
	if err != nil {
		return err
	}
	return r.client.HSet(ctx, key, field, data).Err()
}

// HGetList - lấy list string từ hash field
func (r *RedisClient) HGetList(key string, field string) ([]string, error) {
	str, err := r.client.HGet(ctx, key, field).Result()
	if err != nil {
		return nil, err
	}
	var values []string
	if err := json.Unmarshal([]byte(str), &values); err != nil {
		return nil, err
	}
	return values, nil
}

// HGetAllList - lấy toàn bộ hash với value là []string
func (r *RedisClient) HGetAllList(key string) (map[string][]string, error) {
	data, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	result := make(map[string][]string, len(data))
	for k, v := range data {
		var values []string
		if err := json.Unmarshal([]byte(v), &values); err != nil {
			return nil, err
		}
		result[k] = values
	}
	return result, nil
}

// ExistsKey - kiểm tra key có tồn tại hay không
func (r *RedisClient) ExistsKey(key string) (bool, error) {
	n, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// HExists - kiểm tra field có tồn tại trong hash không
func (r *RedisClient) HExists(key, field string) (bool, error) {
	return r.client.HExists(ctx, key, field).Result()
}

func (r *RedisClient) HDel(key string, fields ...string) (int64, error) {
	ctx := context.Background()
	deleted, err := r.client.HDel(ctx, key, fields...).Result()
	return deleted, err
}

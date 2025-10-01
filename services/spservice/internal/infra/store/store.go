package store

import (
	"fmt"
	"spservice/internal/infra/redisclient"
)

type SPStore struct {
	Ergrap *ERGrap
}

type ERGrap struct {
	RedisClient *redisclient.RedisClient
	GrapName    string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DBNumber int
}

func NewERGrap(redisconfig *RedisConfig, grapName string) *ERGrap {
	return &ERGrap{
		RedisClient: redisclient.InitSingleton(redisconfig.Host+":"+redisconfig.Port, redisconfig.Password, redisconfig.DBNumber),
		GrapName:    grapName,
	}
}

func NewSPStore(cfg *RedisConfig, grapName string) *SPStore {

	ergrap := NewERGrap(cfg, grapName)

	return &SPStore{
		Ergrap: ergrap,
	}
}

func (s *ERGrap) EntityIDExisted(entityID string) bool {
	existed, _ := s.RedisClient.HExists(s.GrapName, entityID)
	return existed
}

func (s *ERGrap) UpsertNeighborsEntity(entityID string, neighbors []string) error {
	return s.RedisClient.HSetList(s.GrapName, entityID, neighbors)
}

func (s *ERGrap) GetNeighborsEntity(entityID string) ([]string, error) {
	if !s.EntityIDExisted(entityID) {
		return nil, fmt.Errorf("entityID %s does not exist", entityID)
	}
	return s.RedisClient.HGetList(s.GrapName, entityID)
}

func (s *ERGrap) GetERMap() (map[string][]string, error) {
	return s.RedisClient.HGetAllList(s.GrapName)
}

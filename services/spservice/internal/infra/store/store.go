package store

import (
	"encoding/json"
	"fmt"
	"log"
	"spservice/internal/core/kafkaclient"
	"spservice/internal/infra/redisclient"
	"spservice/internal/infra/store/ergraphsynchronizer"
	"spservice/internal/model"
)

type SPStore struct {
	Ergrap          *ERGrap
	ergsynchronizer *ergraphsynchronizer.ERGSynchronizer
}

type ERGrap struct {
	RedisClient *redisclient.RedisClient
	GrapName    string
}

func NewERGrap(redisconfig *redisclient.RedisConfig, grapName string) *ERGrap {
	return &ERGrap{
		RedisClient: redisclient.InitSingleton(redisconfig.Host+":"+redisconfig.Port, redisconfig.Password, redisconfig.DBNumber),
		GrapName:    grapName,
	}
}
func (s *ERGrap) EntityIDExisted(entityID string) bool {
	existed, _ := s.RedisClient.HExists(s.GrapName, entityID)
	return existed
}

func (s *ERGrap) InsertNeighborsEntity(entityID string, neighbors []string) error {
	return s.RedisClient.HSetList(s.GrapName, entityID, neighbors)
}

func (s *ERGrap) GetNeighborsEntity(entityID string) ([]string, error) {
	if !s.EntityIDExisted(entityID) {
		return nil, fmt.Errorf("[ERGrap] entityID %s does not exist", entityID)
	}
	return s.RedisClient.HGetList(s.GrapName, entityID)
}

func (s *ERGrap) GetERMap() (map[string][]string, error) {
	return s.RedisClient.HGetAllList(s.GrapName)
}

func (s *ERGrap) DeleteKeyEntities(entityID string) error {
	if s.RedisClient == nil {
		return fmt.Errorf("redis client is not initialized")
	}

	deleted, err := s.RedisClient.HDel(s.GrapName, entityID)
	if err != nil {
		return fmt.Errorf("failed to delete entity %s: %w", entityID, err)
	}

	if deleted == 0 {
		log.Printf("[ERGrap] entity %s not found in %s", entityID, s.GrapName)
	}
	return nil
}

func (s *ERGrap) handleEvent(e *model.DBEvent) {
	if e == nil || e.Data == nil {
		return
	}

	var rel model.RelationshipInformation
	dataBytes, err := json.Marshal(e.Data)
	if err != nil {
		log.Printf("[ERGrap] Failed to marshal event data: %v\n", err)
		return
	}
	if err := json.Unmarshal(dataBytes, &rel); err != nil {
		log.Printf("[ERGrap] Failed to unmarshal RelationshipInformation: %v\n", err)
		return
	}

	switch e.CMD {
	case "INSERT":
		neighbors, _ := s.GetNeighborsEntity(rel.EntitySrc)
		exists := false
		for _, n := range neighbors {
			if n == rel.EntityDst {
				exists = true
				break
			}
		}
		if !exists {
			neighbors = append(neighbors, rel.EntityDst)
			if err := s.InsertNeighborsEntity(rel.EntitySrc, neighbors); err != nil {
				log.Printf("[ERGrap] Failed to insert neighbor for %s -> %s: %v\n", rel.EntitySrc, rel.EntityDst, err)
				return
			}
		}
		log.Printf("[ERGrap] INSERT relationship: %s -> %s\n", rel.EntitySrc, rel.EntityDst)

	case "DELETE":
		neighbors, err := s.GetNeighborsEntity(rel.EntitySrc)
		if err != nil {
			log.Printf("[ERGrap] Failed to get neighbors for %s: %v\n", rel.EntitySrc, err)
			return
		}

		newNeighbors := make([]string, 0, len(neighbors))
		for _, n := range neighbors {
			if n != rel.EntityDst {
				newNeighbors = append(newNeighbors, n)
			}
		}
		if len(newNeighbors) > 0 {
			if err := s.InsertNeighborsEntity(rel.EntitySrc, newNeighbors); err != nil {
				log.Printf("[ERGrap] Failed to update neighbors after delete: %v\n", err)
				return
			}
		} else {
			if err := s.DeleteKeyEntities(rel.EntitySrc); err != nil {
				log.Printf("[ERGrap] Failed to delete %s : %v\n", rel.EntitySrc, err)
				return
			}
		}

		log.Printf("[ERGrap] DELETE relationship: %s -X-> %s; new neighbors: %v\n", rel.EntitySrc, rel.EntityDst, newNeighbors)

	default:
		log.Printf("[ERGrap] Unknown CMD: %s\n", e.CMD)
	}
}

func NewSPStore(cfg *redisclient.RedisConfig, relCfg kafkaclient.KafkaConfig, grapName string) *SPStore {

	ergrap := NewERGrap(cfg, grapName)
	sync := ergraphsynchronizer.NewERGSynchronizer(relCfg)
	sync.RegisterHandler(ergrap.handleEvent)

	store := &SPStore{
		Ergrap:          ergrap,
		ergsynchronizer: sync,
	}
	return store
}

func (s *SPStore) Start() error {
	return s.ergsynchronizer.Start()
}

func (s *SPStore) Stop() error {
	return s.ergsynchronizer.Stop()
}

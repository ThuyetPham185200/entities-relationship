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
		return nil, fmt.Errorf("entityID %s does not exist", entityID)
	}
	return s.RedisClient.HGetList(s.GrapName, entityID)
}

func (s *ERGrap) GetERMap() (map[string][]string, error) {
	return s.RedisClient.HGetAllList(s.GrapName)
}

func (s *ERGrap) handleEvent(e *model.DBEvent) {
	if e == nil || e.Data == nil {
		return
	}

	// Decode the dynamic Data field into RelationshipInformation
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
		// Add both directions if needed
		err = s.InsertNeighborsEntity(rel.EntitySrc, []string{rel.EntityDst})
		if err != nil {
			log.Printf("[ERGrap] Failed to insert neighbor for %s -> %s: %v\n", rel.EntitySrc, rel.EntityDst, err)
			return
		}
		log.Printf("[ERGrap] INSERT relationship: %s -> %s\n", rel.EntitySrc, rel.EntityDst)

	case "DELETE":
		// Get current neighbors
		neighbors, err := s.GetNeighborsEntity(rel.EntitySrc)
		if err != nil {
			log.Printf("[ERGrap] Failed to get neighbors for %s: %v\n", rel.EntitySrc, err)
			return
		}

		// Remove the target entity
		newNeighbors := make([]string, 0, len(neighbors))
		for _, n := range neighbors {
			if n != rel.EntityDst {
				newNeighbors = append(newNeighbors, n)
			}
		}

		// Update Redis
		err = s.InsertNeighborsEntity(rel.EntitySrc, newNeighbors)
		if err != nil {
			log.Printf("[ERGrap] Failed to update neighbors after delete: %v\n", err)
			return
		}
		log.Printf("[ERGrap] DELETE relationship: %s -X-> %s\n", rel.EntitySrc, rel.EntityDst)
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

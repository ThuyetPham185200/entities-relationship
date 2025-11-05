package searchmanager

import (
	"encoding/json"
	"fmt"
	"log"
	"searchservice/internal/core/kafkaclient"
	"searchservice/internal/core/searchengine"
	"searchservice/internal/core/searchengine/trie"
	"searchservice/internal/core/searchmanager/processor"
	store "searchservice/internal/infra"
	"searchservice/internal/model"
	"time"
)

type SearchManger struct {
	processor.BaseProcessor
	etconsumer   *kafkaclient.KafkaConsumer
	searchengine *searchengine.SearchEngine
	searchstore  *store.SearchStore
}

func NewSearchManger(cfetcon kafkaclient.KafkaConfig, dbpath string) *SearchManger {
	etc := &kafkaclient.KafkaConsumer{}
	etc.Init(cfetcon)
	seng, err := searchengine.NewSearchEngine()
	if err != nil {
		fmt.Printf("[SearchManger] Faile to create search engine %v\n", err)
	}
	s := &SearchManger{
		etconsumer:   etc,
		searchengine: seng,
		searchstore:  store.NewSearchStore(dbpath),
	}

	s.Init(s)
	return s
}

func (s *SearchManger) Open() error {
	if err := s.initSearchEngine(); err != nil {
		return err
	}
	if err := s.etconsumer.Open(); err != nil {
		return err
	}
	return s.Start()
}

func (s *SearchManger) Close() error {
	s.searchstore.Close()
	if err := s.Stop(); err != nil {
		return err
	}
	if err := s.etconsumer.Close(); err != nil {
		return err
	}
	return nil
}

func (s *SearchManger) Search(keyword string, size int) ([]trie.WordWithID, error) {
	return s.searchengine.Search(keyword, size)
}

func (s *SearchManger) RunningTask() {
	start := time.Now()

	// Read a message from Kafka
	data, err := s.etconsumer.ReadMsg(10 * time.Millisecond)
	if err == nil && data != nil {
		event := model.DBEvent{}

		if err := json.Unmarshal(data, &event); err != nil {
			log.Printf("[ERGSynchronizer] failed to unmarshal event: %v\n", err)
		} else {
			s.handleEvent(&event)
		}
	}

	// Maintain roughly one task every 10ms
	elapsed := time.Since(start)
	if elapsed < 10*time.Millisecond {
		time.Sleep(10*time.Millisecond - elapsed)
	}
}

func (s *SearchManger) handleEvent(e *model.DBEvent) {
	if e == nil || e.Data == nil {
		return
	}

	// Decode the dynamic Data field into RelationshipInformation
	var ent model.Entity
	dataBytes, err := json.Marshal(e.Data)
	if err != nil {
		log.Printf("[SearchManger] Failed to marshal event data: %v\n", err)
		return
	}

	if err := json.Unmarshal(dataBytes, &ent); err != nil {
		log.Printf("[SearchManger] Failed to unmarshal Entity information: %v\n", err)
		return
	}

	switch e.CMD {
	case "INSERT":
		// Add both directions if needed
		if err := s.searchstore.IndexEntity(ent.EntityID, ent.Name); err != nil {
			log.Printf("[SearchManger] Failed: %v\n", err)
			return
		}
		s.searchengine.IndexEntity(ent.EntityID, ent.Name)
		log.Printf("[SearchManger] INSERT  for %s , %s\n", ent.EntityID, ent.Name)

	case "DELETE":
		// Update Redis
		if err := s.searchstore.DeleteEntity(ent.EntityID); err != nil {
			log.Printf("[SearchManger] Failed: %v\n", err)
			return
		}
		ok := s.searchengine.DeleteEntity(ent.Name)
		if !ok {
			log.Printf("[SearchManger] Failed to delete %s: %v\n", ent.Name, err)
			return
		}
		log.Printf("[SearchManger] DELETE Entity: %s \n", ent.Name)
	default:
		log.Printf("[ERGrSearchMangerap] Unknown CMD: %s\n", e.CMD)
	}
}

// InitSearchEngine loads all entities from DB and indexes them in the search engine
func (s *SearchManger) initSearchEngine() error {
	entities := s.searchstore.GetAllEntities()
	if len(entities) == 0 {
		log.Println("[InitSearchEngine] No entities found in DB")
		return nil
	}

	for _, ent := range entities {
		idVal, okID := ent["id"].(string)
		nameVal, okName := ent["name"].(string)
		if !okID || !okName {
			log.Printf("[InitSearchEngine] Invalid entity data: %+v\n", ent)
			continue
		}

		s.searchengine.IndexEntity(idVal, nameVal)
	}

	log.Printf("[InitSearchEngine] Indexed %d entities into search engine\n", len(entities))
	return nil
}

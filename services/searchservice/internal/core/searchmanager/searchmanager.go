package searchmanager

import (
	"encoding/json"
	"fmt"
	"log"
	"searchservice/internal/core/kafkaclient"
	"searchservice/internal/core/searchengine"
	"searchservice/internal/core/searchmanager/processor"
	"searchservice/internal/model"
	"time"
)

type SearchManger struct {
	processor.BaseProcessor
	etconsumer   *kafkaclient.KafkaConsumer
	searchengine *searchengine.SearchEngine
}

func NewSearchManger(cfetcon kafkaclient.KafkaConfig, indexPath string) *SearchManger {
	etc := &kafkaclient.KafkaConsumer{}
	etc.Init(cfetcon)
	seng, err := searchengine.NewSearchEngine(indexPath)
	if err != nil {
		fmt.Printf("[SearchManger] Faile to create search engine %v\n", err)
	}
	s := &SearchManger{
		etconsumer:   etc,
		searchengine: seng,
	}
	s.Init(s)
	return s
}

func (s *SearchManger) Open() error {
	if err := s.etconsumer.Open(); err != nil {
		return err
	}
	return s.Start()
}

func (s *SearchManger) Close() error {
	if err := s.Stop(); err != nil {
		return err
	}
	if err := s.etconsumer.Close(); err != nil {
		return err
	}
	return nil
}

func (s *SearchManger) Search(keyword string, size int) ([]map[string]interface{}, error) {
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
		err = s.searchengine.IndexEntity(ent.EntityID, ent.Name)
		if err != nil {
			log.Printf("[SearchManger] Failed to insert for %s , %s: %v\n", ent.EntityID, ent.Name, err)
			return
		}
		log.Printf("[SearchManger] INSERT  for %s , %s\n", ent.EntityID, ent.Name)

	case "DELETE":
		// Update Redis
		err = s.searchengine.DeleteEntity(ent.EntityID)
		if err != nil {
			log.Printf("[SearchManger] Failed to delete %s: %v\n", ent.EntityID, err)
			return
		}
		log.Printf("[SearchManger] DELETE Entity: %s \n", ent.EntityID)
	default:
		log.Printf("[ERGrSearchMangerap] Unknown CMD: %s\n", e.CMD)
	}
}

package dataseeding

import (
	"encoding/json"
	"ergservice/internal/core/cdcmanager/cdc/processor"
	"ergservice/internal/core/kafkaclient"
	"ergservice/internal/infra/postgresclient/tables"
	"ergservice/internal/model"
	"fmt"
	"time"
)

type RelationshipsDBSeeding struct {
	processor.BaseProcessor
	RelationshipsTable *tables.RelationshipsTable
	consumer           *kafkaclient.KafkaConsumer
	done               chan struct{}
}

func NewRelationshipsDBSeeding(consCfg kafkaclient.KafkaConfig, t *tables.RelationshipsTable) *RelationshipsDBSeeding {
	c := &kafkaclient.KafkaConsumer{}
	c.Init(consCfg)
	s := &RelationshipsDBSeeding{
		RelationshipsTable: t,
		consumer:           c,
		done:               make(chan struct{}),
	}
	s.Init(s)
	return s
}

func (s *RelationshipsDBSeeding) Open() error {
	if err := s.consumer.Open(); err != nil {
		return err
	}
	return s.Start()
}

func (s *RelationshipsDBSeeding) Close() error {
	close(s.done)
	//time.Sleep(2 * time.Second)
	if err := s.consumer.Close(); err != nil {
		return err
	}
	return s.Stop()
}

func (s *RelationshipsDBSeeding) RunningTask() {
	for {
		select {
		case <-s.done:
			fmt.Println("[RelationshipsDBSeeding] stopping running task")
			return
		default:
			if s.consumer == nil {
				time.Sleep(50 * time.Millisecond)
				continue
			}
			start := time.Now()
			raw, err := s.consumer.Poll(100)
			if err == nil && raw != nil {
				var msg model.DBEvent
				if err := json.Unmarshal(raw, &msg); err == nil {
					fmt.Println(msg)
					if msg.DBName == "pairs" {
						if msg.CMD == "INSERT" {
							data, ok := msg.Data.(map[string]interface{})
							if !ok {
								fmt.Println("[RelationshipsDBSeeding] invalid data type in DBEvent")
								return
							}

							src, _ := data["title_src"].(string)
							dst, _ := data["title_dst"].(string)
							pairID := data["pair_id"]

							s.RelationshipsTable.Insert(map[string]interface{}{
								"rel_id":     pairID,
								"entity_src": src,
								"entity_dst": dst,
							})
						} else if msg.CMD == "DELETE" {
							data, ok := msg.Data.(map[string]interface{})
							if !ok {
								fmt.Println("[RelationshipsDBSeeding] invalid data type in DBEvent")
								return
							}

							pairID, ok := data["pair_id"].(string)
							if !ok {
								fmt.Println("[RelationshipsDBSeeding] missing or invalid title_id in delete event")
								return
							}

							if err := s.RelationshipsTable.DeleteRecordByKey("rel_id", pairID); err != nil {
								fmt.Printf("[RelationshipsDBSeeding] failed to delete rel_id=%s: %v\n", pairID, err)
								return
							}

							fmt.Printf("[RelationshipsDBSeeding] deleted rel_id=%s from %s\n", pairID, s.RelationshipsTable.TableName)
						}
					}
				}
			}
			// Calculate elapsed time
			elapsed := time.Since(start)
			sleepDuration := 5*time.Millisecond - elapsed
			if sleepDuration > 0 {
				time.Sleep(sleepDuration)
			}
		}
	}
}

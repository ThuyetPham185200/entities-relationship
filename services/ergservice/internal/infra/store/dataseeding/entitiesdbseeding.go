package dataseeding

import (
	"encoding/json"
	"ergservice/internal/core/cdcmanager/cdc/processor"
	"ergservice/internal/core/kafkaclient"
	"ergservice/internal/infra/postgresclient/tables"
	"ergservice/internal/model"
	"fmt"
	"net/url"
	"time"
)

type EntitiesDBSeeding struct {
	processor.BaseProcessor
	EntitiesTable *tables.EntitiesTable
	consumer      *kafkaclient.KafkaConsumer
	done          chan struct{}
}

func NewEntitiesDBSeeding(consCfg kafkaclient.KafkaConfig, t *tables.EntitiesTable) *EntitiesDBSeeding {
	c := &kafkaclient.KafkaConsumer{}
	c.Init(consCfg)
	s := &EntitiesDBSeeding{
		EntitiesTable: t,
		consumer:      c,
		done:          make(chan struct{}),
	}
	s.Init(s)
	return s
}

func (s *EntitiesDBSeeding) Open() error {
	if err := s.consumer.Open(); err != nil {
		return err
	}
	return s.Start()
}

func (s *EntitiesDBSeeding) Close() error {
	close(s.done)
	//time.Sleep(2 * time.Second)
	if err := s.consumer.Close(); err != nil {
		return err
	}
	return s.Stop()
}

func (s *EntitiesDBSeeding) RunningTask() {
	for {
		select {
		case <-s.done:
			fmt.Println("[EntitiesDBSeeding] stopping running task")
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
					if msg.DBName == "titles" {
						fmt.Println(msg)
						if msg.CMD == "INSERT" {
							data, ok := msg.Data.(map[string]interface{})
							if !ok {
								fmt.Println("[EntitiesDBSeeding] invalid data type in DBEvent")
								return
							}

							name, _ := data["name"].(string)
							titleID := data["title_id"]

							s.EntitiesTable.Insert(map[string]interface{}{
								"entity_id": titleID,
								"name":      name,
								"ref_link":  fmt.Sprintf("https://en.wikipedia.org/wiki/%s", url.QueryEscape(name)),
							})
						} else if msg.CMD == "DELETE" {
							data, ok := msg.Data.(map[string]interface{})
							if !ok {
								fmt.Println("[EntitiesDBSeeding] invalid data type in DBEvent")
								return
							}

							titleID, ok := data["title_id"].(string)
							if !ok {
								fmt.Println("[EntitiesDBSeeding] missing or invalid title_id in delete event")
								return
							}

							if err := s.EntitiesTable.DeleteRecordByKey("entity_id", titleID); err != nil {
								fmt.Printf("[EntitiesDBSeeding] failed to delete entity_id=%s: %v\n", titleID, err)
								return
							}

							fmt.Printf("[EntitiesDBSeeding] deleted entity_id=%s from %s\n", titleID, s.EntitiesTable.TableName)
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

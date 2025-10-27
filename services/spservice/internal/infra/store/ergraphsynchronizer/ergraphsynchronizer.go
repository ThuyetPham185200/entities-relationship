package ergraphsynchronizer

import (
	"encoding/json"
	"fmt"
	"log"
	"spservice/internal/core/kafkaclient"
	"spservice/internal/model"
	"spservice/utils/workers/processor"
	"time"
)

type HandlerEvent func(*model.DBEvent)

type ERGSynchronizer struct {
	processor.BaseProcessor
	relconsumer *kafkaclient.KafkaConsumer
	handler     HandlerEvent
	done        chan struct{}
}

func NewERGSynchronizer(relCfg kafkaclient.KafkaConfig) *ERGSynchronizer {
	relc := &kafkaclient.KafkaConsumer{}
	relc.Init(relCfg)
	sync := &ERGSynchronizer{
		relconsumer: relc,
		done:        make(chan struct{}),
	}
	sync.Init(sync)
	return sync
}

func (e *ERGSynchronizer) RegisterHandler(h HandlerEvent) {
	e.handler = h
}

func (e *ERGSynchronizer) Start() error {
	if e.IsRunning() {
		return nil
	}

	log.Println("[ERGSynchronizer] Starting...")
	if err := e.relconsumer.Open(); err != nil {
		return err
	}

	e.BaseProcessor.Start() // run the BaseProcessor loop
	return nil
}

func (e *ERGSynchronizer) Stop() error {
	if !e.IsRunning() {
		return nil
	}
	close(e.done)
	log.Println("[ERGSynchronizer] Stopping...")
	e.relconsumer.Close()
	return e.BaseProcessor.Stop()
}

func (e *ERGSynchronizer) RunningTask() {
	for {
		select {
		case <-e.done:
			fmt.Println("[EntitiesDBSeeding] stopping running task")
			return
		default:
			start := time.Now()

			// Read a message from Kafka
			data, err := e.relconsumer.ReadMsg(10 * time.Millisecond)
			if err == nil && data != nil {
				event := model.DBEvent{}

				if err := json.Unmarshal(data, &event); err != nil {
					log.Printf("[ERGSynchronizer] failed to unmarshal event: %v\n", err)
				} else if e.handler != nil {
					e.handler(&event)
				}
			}

			// Maintain roughly one task every 10ms
			elapsed := time.Since(start)
			if elapsed < 10*time.Millisecond {
				time.Sleep(10*time.Millisecond - elapsed)
			}
		}
	}
}

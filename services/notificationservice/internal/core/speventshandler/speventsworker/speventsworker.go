package speventsworker

import (
	"encoding/json"
	"fmt"
	"log"
	"notificationservice/internal/core/kafkaclient"
	"notificationservice/internal/core/websockets"
	workerpocessor "notificationservice/internal/core/workerprocessor"
	"notificationservice/internal/model"
	"notificationservice/utils/safecontainer"
	"time"

	"github.com/gorilla/websocket"
)

type SPEventsWorker struct {
	workerpocessor.BaseWorkerProcessor
	KafkaConsumer *kafkaclient.KafkaConsumer
	SPEventMap    *safecontainer.SafeMap
	WSClientMap   *safecontainer.SafeMap
	WSServer      *websockets.WebSocketServer
	done          chan struct{}
}

func NewSPEventsWorker(kafka *kafkaclient.KafkaConsumer, spmap *safecontainer.SafeMap,
	wsmap *safecontainer.SafeMap, wss *websockets.WebSocketServer) *SPEventsWorker {
	s := &SPEventsWorker{
		KafkaConsumer: kafka,
		SPEventMap:    spmap,
		WSClientMap:   wsmap,
		WSServer:      wss,
		done:          make(chan struct{}),
	}
	s.Init(s)
	return s
}

func (e *SPEventsWorker) Start() error {
	if e.IsRunning() {
		return nil
	}

	log.Println("[SPEventsWorker] Starting...")
	if err := e.KafkaConsumer.Open(); err != nil {
		return err
	}

	return e.BaseWorkerProcessor.Start()
}

func (e *SPEventsWorker) Stop() error {
	if !e.IsRunning() {
		return nil
	}
	close(e.done)
	e.KafkaConsumer.Close()
	log.Println("[SPEventsWorker] Stopping...")
	return e.BaseWorkerProcessor.Stop()
}

func (sp *SPEventsWorker) RunningTask() error {
	for {
		select {
		case <-sp.done:
			fmt.Println("[SPEventsWorker] stopping running task")
			return nil
		default:
			start := time.Now()

			// pull SPEvent
			spevent, err := sp.KafkaConsumer.ReadMsg(10 * time.Millisecond)
			if err == nil && spevent != nil {
				spstruct := &model.SPEvent{}
				err = json.Unmarshal(spevent, spstruct)

				if err != nil {
					log.Printf("[SPEventsWorker] failed to unmarshal event: %v\n", err)
				} else { // get wrb socket client
					requestID := spstruct.RequestID
					if sp.SPEventMap.Contains(requestID) {
						val, ok := sp.SPEventMap.Load(requestID)
						if ok {
							spevents := val.([]*model.SPEvent)
							spevents = append(spevents, spstruct)
							sp.SPEventMap.Store(requestID, spevents)
						}
					} else {
						if sp.WSClientMap.Contains(requestID) {
							addr, ok := sp.WSClientMap.Load(requestID)
							if ok {
								wsc, _ := sp.WSServer.GetWSClientInfo(addr.(string))
								if wsc != nil {
									// Convert to JSON
									data, err := json.Marshal(spstruct)
									if err != nil {
										fmt.Printf("JSON marshal error: %v\n", err)
									} else {
										if err := wsc.Send(websocket.TextMessage, data); err != nil {
											fmt.Printf("Send error to %s: %v\n", wsc.Addr, err)
										}
									}
								}
							}
						} else {
							spevents := make([]*model.SPEvent, 0)
							spevents = append(spevents, spstruct)
							sp.SPEventMap.Store(requestID, spevents)
						}
					}
				}
			}
			elapsed := time.Since(start)
			if elapsed < 10*time.Millisecond {
				time.Sleep(10*time.Millisecond - elapsed)
			}
			return nil
		}
	}
}

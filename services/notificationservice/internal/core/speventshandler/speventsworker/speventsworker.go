package speventsworker

import (
	"encoding/json"
	"fmt"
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
}

func NewSPEventsWorker(kafka *kafkaclient.KafkaConsumer, spmap *safecontainer.SafeMap,
	wsmap *safecontainer.SafeMap, wss *websockets.WebSocketServer) *SPEventsWorker {
	return &SPEventsWorker{
		KafkaConsumer: kafka,
		SPEventMap:    spmap,
		WSClientMap:   wsmap,
		WSServer:      wss,
	}
}

func (sp *SPEventsWorker) RunningTask() error {
	start := time.Now()

	// pull SPEvent
	spevent, err := sp.KafkaConsumer.Poll(10 * time.Millisecond)
	if err != nil {

	}
	spstruct := &model.SPEvent{}
	err = json.Unmarshal(spevent, spstruct)

	if err != nil {

	}
	// get wrb socket client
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

	elapsed := time.Since(start)
	if elapsed < 10*time.Millisecond {
		time.Sleep(10*time.Millisecond - elapsed)
	}
	return nil
}

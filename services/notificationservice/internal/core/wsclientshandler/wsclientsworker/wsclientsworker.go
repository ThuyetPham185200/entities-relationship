package wsclientsworker

import (
	"encoding/json"
	"fmt"
	"notificationservice/internal/core/websockets"
	workerpocessor "notificationservice/internal/core/workerprocessor"
	"notificationservice/internal/model"
	"notificationservice/utils/safecontainer"
	"notificationservice/utils/workers"
	tasks "notificationservice/utils/workers/task"
	"time"

	"github.com/gorilla/websocket"
)

type WSClientWorker struct {
	workerpocessor.BaseWorkerProcessor
	SPEventMap       *safecontainer.SafeMap
	WSClientMap      *safecontainer.SafeMap
	WSServer         *websockets.WebSocketServer
	WSCUpgradedInfos chan *websockets.WSClientInfo
	workerPool       *workers.WorkerPool
}

func NewWSClientWorker(spmap *safecontainer.SafeMap, wsmap *safecontainer.SafeMap,
	wss *websockets.WebSocketServer, WSCUpgradedInfosQ chan *websockets.WSClientInfo, wkp *workers.WorkerPool) *WSClientWorker {
	s := &WSClientWorker{
		SPEventMap:       spmap,
		WSClientMap:      wsmap,
		WSServer:         wss,
		WSCUpgradedInfos: WSCUpgradedInfosQ,
		workerPool:       wkp,
	}
	s.Init(s)
	return s
}

func (sp *WSClientWorker) RunningTask() error {
	start := time.Now()

	select {
	case wsc, _ := <-sp.WSCUpgradedInfos:
		if wsc != nil {
			// We received a new *WSClientInfo
			fmt.Printf("[Worker] New upgraded WS client: %s\n", wsc.Addr)
			requestID := wsc.URL.Query().Get("request_id")

			if sp.SPEventMap.Contains(requestID) {
				task := tasks.NewTask(sp.sendingTask, requestID, wsc.Addr)
				ok := sp.workerPool.Tasks.Push(task)
				if !ok {
					return fmt.Errorf("failed to queue shortest path task")
				}
			} else {
				sp.WSClientMap.Store(requestID, wsc.Addr)
			}
		}
	default:
	}

	// pacing loop to prevent CPU spin
	elapsed := time.Since(start)
	if elapsed < 10*time.Millisecond {
		time.Sleep(10*time.Millisecond - elapsed)
	}

	return nil
}

func (sp *WSClientWorker) sendingTask(requestID, wscAddr string) {
	exitedResult := false
	for !exitedResult {
		start := time.Now()

		val, ok := sp.SPEventMap.LoadVsDelete(requestID)
		sp.SPEventMap.Store(requestID, make([]*model.SPEvent, 0))

		if !ok {
			fmt.Printf("[sendingTask] requestID %s not found in SPEventMap\n", requestID)
			return
		}

		spevents, ok := val.([]*model.SPEvent)
		if !ok || len(spevents) == 0 {
			fmt.Printf("[sendingTask] requestID %s has no events\n", requestID)
			return
		}

		// Find WS client by requestID
		wsc, ok := sp.WSServer.GetWSClientInfo(wscAddr)
		if !ok || wsc == nil {
			fmt.Printf("[sendingTask] no websocket client for requestID %s\n", requestID)
			return
		}

		for _, event := range spevents {
			if event.Type == model.SPEventTypeResult {
				exitedResult = true
			}

			data, err := json.Marshal(event)
			if err != nil {
				fmt.Printf("JSON marshal error: %v\n", err)
				continue
			}

			if err := wsc.Send(websocket.TextMessage, data); err != nil {
				fmt.Printf("Send error to %s: %v\n", wsc.Addr, err)
			}
		}

		// pacing loop to prevent CPU spin
		elapsed := time.Since(start)
		if elapsed < 10*time.Millisecond {
			time.Sleep(10*time.Millisecond - elapsed)
		}
	}
}

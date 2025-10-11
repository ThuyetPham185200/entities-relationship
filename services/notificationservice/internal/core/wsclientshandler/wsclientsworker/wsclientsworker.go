package wsclientsworker

import (
	"fmt"
	"notificationservice/internal/core/websockets"
	workerpocessor "notificationservice/internal/core/wokerprocessor"
	"notificationservice/utils/safecontainer"
	"time"
)

type WSClientWorker struct {
	workerpocessor.BaseWorkerProcessor
	SPEventMap       *safecontainer.SafeMap
	WSClientMap      *safecontainer.SafeMap
	WSServer         *websockets.WebSocketServer
	WSCUpgradedInfos chan *websockets.WSClientInfo
}

func NewWSClientWorker(spmap *safecontainer.SafeMap, wsmap *safecontainer.SafeMap,
	wss *websockets.WebSocketServer, WSCUpgradedInfosQ chan *websockets.WSClientInfo) *WSClientWorker {
	return &WSClientWorker{
		SPEventMap:       spmap,
		WSClientMap:      wsmap,
		WSServer:         wss,
		WSCUpgradedInfos: WSCUpgradedInfosQ,
	}
}

func (sp *WSClientWorker) RunningTask() error {
	start := time.Now()

	select {
	case wsc, _ := <-sp.WSCUpgradedInfos:
		if wsc != nil {
			// We received a new *WSClientInfo
			fmt.Printf("[Worker] New upgraded WS client: %s\n", wsc.Addr)
			if sp.SPEventMap.Contains(wsc.Addr) {

			} else {
				sp.WSClientMap.Store(wsc.Addr, wsc)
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

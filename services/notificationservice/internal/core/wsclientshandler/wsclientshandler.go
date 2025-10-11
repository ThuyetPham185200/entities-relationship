package wsclientshandler

import (
	"notificationservice/internal/core/websockets"
	workerpocessor "notificationservice/internal/core/wsclientshandler/wsclientsworker"
	"notificationservice/utils/safecontainer"
)

type WSClientsHandler struct {
	SPEventMap       *safecontainer.SafeMap
	WSClientMap      *safecontainer.SafeMap
	WSServer         *websockets.WebSocketServer
	WSWorker         *workerpocessor.WSClientWorker
	WSCUpgradedInfos chan *websockets.WSClientInfo
}

func NewWSClientsHandler(wsaddress string, spmap *safecontainer.SafeMap) *WSClientsHandler {
	wsmap := safecontainer.NewSafeMap()
	wss := websockets.NewWebSocketServer(wsaddress)
	wsCUpgradedInfosQ := make(chan *websockets.WSClientInfo, 0)
	wscworker := workerpocessor.NewWSClientWorker(spmap, wsmap, wss, wsCUpgradedInfosQ)
	return &WSClientsHandler{
		SPEventMap:       spmap,
		WSClientMap:      wsmap,
		WSServer:         wss,
		WSWorker:         wscworker,
		WSCUpgradedInfos: wsCUpgradedInfosQ,
	}
}

func (sp *WSClientsHandler) Start() error {

	sp.WSServer.OnNewConnection(func(wsclient *websockets.WSClientInfo) {
		sp.WSCUpgradedInfos <- wsclient
	})

	if err := sp.WSServer.Open(); err != nil {
		return err
	}
	if err := sp.WSWorker.Start(); err != nil {
		return err
	}
	return nil
}

func (sp *WSClientsHandler) Stop() error {

	_ = sp.WSServer.Close()

	if err := sp.WSWorker.Stop(); err != nil {
		return err
	}
	return nil
}

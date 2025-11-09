package speventshandler

import (
	"notificationservice/internal/core/kafkaclient"
	workerpocessor "notificationservice/internal/core/speventshandler/speventsworker"
	"notificationservice/internal/core/websockets"
	"notificationservice/utils/safecontainer"
)

type SPEventsHandler struct {
	SPEventMap    *safecontainer.SafeMap
	SPEventWorker *workerpocessor.SPEventsWorker
}

func NewSPEventHandler(kafkaCfg kafkaclient.KafkaConfig,
	spmap *safecontainer.SafeMap,
	wsmap *safecontainer.SafeMap,
	wss *websockets.WebSocketServer) *SPEventsHandler {
	kafka := &kafkaclient.KafkaConsumer{}
	kafka.Init(kafkaCfg)
	//spmap := safecontainer.NewSafeMap()
	spworker := workerpocessor.NewSPEventsWorker(kafka, spmap, wsmap, wss)
	return &SPEventsHandler{
		SPEventMap:    spmap,
		SPEventWorker: spworker,
	}
}

func (sp *SPEventsHandler) Start() error {
	if err := sp.SPEventWorker.Start(); err != nil {
		return err
	}
	return nil
}

func (sp *SPEventsHandler) Stop() error {

	if err := sp.SPEventWorker.Stop(); err != nil {
		return err
	}
	return nil
}

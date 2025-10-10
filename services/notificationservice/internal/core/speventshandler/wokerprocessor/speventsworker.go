package workerpocessor

import (
	"encoding/json"
	"notificationservice/internal/core/kafkaclient"
	"notificationservice/internal/model"
	"notificationservice/utils/safecontainer"
	"time"
)

type SPEventsWorker struct {
	BaseWorkerProcessor
	KafkaConsumer *kafkaclient.KafkaConsumer
	SPEventMap    *safecontainer.SafeMap
	WSClientMap   *safecontainer.SafeMap
}

func NewSPEventsWorker(kafka *kafkaclient.KafkaConsumer, spmap *safecontainer.SafeMap, wsmap *safecontainer.SafeMap) *SPEventsWorker {
	return &SPEventsWorker{
		KafkaConsumer: kafka,
		SPEventMap:    spmap,
		WSClientMap:   wsmap,
	}
}

func (sp *SPEventsWorker) RunningTask() error {
	// pull SPEvent
	spevent, err := sp.KafkaConsumer.Poll(10 * time.Millisecond)
	if err != nil {

	}
	spstruct := &model.SPEvent{}
	err = json.Unmarshal(spevent, spstruct)

	if err != nil {

	}
	//
	return nil
}

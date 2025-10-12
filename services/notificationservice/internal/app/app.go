package app

import (
	"log"
	"notificationservice/internal/core/kafkaclient"
	"notificationservice/internal/core/speventshandler"
	"notificationservice/internal/core/wsclientshandler"
	"notificationservice/utils/safecontainer"
)

type App struct {
	SPEventsHandler  *speventshandler.SPEventsHandler
	WSClientsHandler *wsclientshandler.WSClientsHandler
}

func NewNotificationServiceApp() *App {
	var app = &App{}
	app.init()
	return app
}

func (a *App) Start() {
	if err := a.SPEventsHandler.Start(); err != nil {
		log.Fatalf("❌ SPEventsHandler Failed to start: %v", err)
	}
	if err := a.WSClientsHandler.Start(); err != nil {
		log.Fatalf("❌ WSClientsHandler Failed to start: %v", err)
	}
}

func (a *App) Stop() {
	if err := a.SPEventsHandler.Stop(); err != nil {
		log.Printf("⚠️ SPEventsHandler Error stopping server: %v", err)
	}
	if err := a.WSClientsHandler.Stop(); err != nil {
		log.Printf("⚠️ WSClientsHandler Error stopping server: %v", err)
	}
	log.Println("✅ Server stopped gracefully")
}

// ///////////////////////////////////////////////////////////////////////////////////////
func (a *App) init() {
	a.WSClientsHandler = wsclientshandler.NewWSClientsHandler(
		"localhost:9000",
		safecontainer.NewSafeMap(),
		10,
		1000,
	)

	a.SPEventsHandler = speventshandler.NewSPEventHandler(
		&kafkaclient.KafkaConfig{
			BootstrapServers: "localhost:19092",
			Topic:            "spevents-topic",
			ExtraConfig: map[string]string{
				"group.id":          "group-1",
				"auto.offset.reset": "earliest",
			},
		},
		a.WSClientsHandler.SPEventMap,
		a.WSClientsHandler.WSClientMap,
		a.WSClientsHandler.WSServer,
	)
}

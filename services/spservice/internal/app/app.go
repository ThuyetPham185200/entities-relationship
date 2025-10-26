package app

import (
	"log"
	"spservice/internal/core/kafkaclient"
	"spservice/internal/core/spmanager"
	"spservice/internal/infra/redisclient"
)

type App struct {
	SPManager *spmanager.SPManager
}

func NewSPServiceApp() *App {
	var app = &App{}
	app.init()
	return app
}

func (a *App) Start() {
	a.SPManager.Start()
	log.Println("✅ SPService Server gracefully")
}

func (a *App) Stop() {
	a.SPManager.Stop()
	log.Println("✅ SPService stopped gracefully")
}

// ///////////////////////////////////////////////////////////////////////////////////////
func (a *App) init() {
	a.SPManager = spmanager.NewSPManager(
		&redisclient.RedisConfig{
			Host:     "localhost",
			Port:     "6379",
			Password: "",
			DBNumber: 1,
		},
		kafkaclient.KafkaConfig{
			BootstrapServers: "localhost:19092",
			Topic:            "relationships",
			ExtraConfig: map[string]string{
				"group.id":          "group-1",
				"auto.offset.reset": "lastest",
			},
		},
		&kafkaclient.KafkaConfig{
			BootstrapServers: "localhost:19092",
			Topic:            "spevents-topic",
		},
		":50051",
		10,
		1000,
		"ERGGraph",
	)
}

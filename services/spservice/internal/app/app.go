package app

import (
	"log"
	"spservice/internal/api"
	"spservice/internal/core/http-server/server"
	"spservice/internal/core/kafkaclient"
	"spservice/internal/core/spmanager"
	"spservice/internal/infra/redisclient"

	"github.com/gorilla/mux"
)

type App struct {
	httpserver *server.HttpServer
	SPManager  *spmanager.SPManager
	spapi      *api.SPAPI
}

func NewSPServiceApp() *App {
	var app = &App{}
	app.init()
	return app
}

func (a *App) Start() {
	if err := a.httpserver.Start(); err != nil {
		log.Fatalf("❌ [SPService] HttpServer Failed to start: %v", err)
	}
	a.SPManager.Start()
	log.Println("✅ SPService Server gracefully")
}

func (a *App) Stop() {
	if err := a.httpserver.Stop(); err != nil {
		log.Printf("⚠️ HttpServer Error stopping server: %v", err)
	}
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
				"auto.offset.reset": "latest",
			},
		},
		kafkaclient.KafkaConfig{
			BootstrapServers: "localhost:19092",
			Topic:            "spevents-topic",
		},
		":50051",
		10,
		1000,
		"ERGGraph",
	)
	router := mux.NewRouter()
	a.spapi = api.NewSPAPI(a.SPManager)
	a.spapi.RegisterRoute(router)
	a.httpserver = server.NewHttpServer("localhost:9011", router)
}

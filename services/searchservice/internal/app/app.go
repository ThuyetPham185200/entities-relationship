package app

import (
	"log"
	"searchservice/internal/api"
	"searchservice/internal/core/http-server/server"
	"searchservice/internal/core/kafkaclient"
	"searchservice/internal/core/searchmanager"

	"github.com/gorilla/mux"
)

type App struct {
	httpserver    *server.HttpServer
	api           *api.SearchAPI
	searchmanager *searchmanager.SearchManger
}

func NewSearchSeviceApp() *App {
	var app = &App{}
	app.init()
	return app
}

func (a *App) Start() {
	if err := a.httpserver.Start(); err != nil {
		log.Fatalf("❌ [SearchSeviceApp] Failed to start: %v", err)
	}
	if err := a.searchmanager.Open(); err != nil {
		log.Fatalf("❌ [SearchSeviceApp] Failed to start: %v", err)
	}
	log.Println("✅ SearchSevice Server gracefully")
}

func (a *App) Stop() {
	if err := a.httpserver.Stop(); err != nil {
		log.Printf("⚠️ Error stopping server: %v", err)
	}
	if err := a.searchmanager.Close(); err != nil {
		log.Fatalf("❌ [SearchSeviceApp] Failed to stop: %v", err)
	}
	log.Println("✅ SearchSevice stopped gracefully")
}

// ///////////////////////////////////////////////////////////////////////////////////////
func (a *App) init() {
	kfcfg := kafkaclient.KafkaConfig{
		BootstrapServers: "localhost:19092",
		Topic:            "entities",
		ExtraConfig: map[string]string{
			"group.id":          "group-1",
			"auto.offset.reset": "latest",
		},
	}
	searchmanager := searchmanager.NewSearchManger(kfcfg, "../internal/infra/sqlite/data/entities.db")
	router := mux.NewRouter()
	api := api.NewSearchAPI(searchmanager)
	api.RegisterRoute(router)
	a.api = api
	a.searchmanager = searchmanager
	a.httpserver = server.NewHttpServer("localhost:9010", router)
}

package app

import (
	"log"
	"searchservice/internal/api"
	"searchservice/internal/core/kafkaclient"
	"searchservice/internal/core/searchmanager"
)

type App struct {
	api           *api.SearchAPI
	searchmanager *searchmanager.SearchManger
}

func NewSearchSeviceApp() *App {
	var app = &App{}
	app.init()
	return app
}

func (a *App) Start() {
	log.Println("✅ SearchSevice Server gracefully")
}

func (a *App) Stop() {
	log.Println("✅ SearchSevice stopped gracefully")
}

// ///////////////////////////////////////////////////////////////////////////////////////
func (a *App) init() {
	kfcfg := kafkaclient.KafkaConfig{
		BootstrapServers: "localhost:19092",
		Topic:            "entities",
		ExtraConfig: map[string]string{
			"group.id":          "group-1",
			"auto.offset.reset": "earliest",
		},
	}
	searchmanager := searchmanager.NewSearchManger(kfcfg, "../data/entity_index")
	api := api.NewSearchAPI(searchmanager)
	a.api = api
	a.searchmanager = searchmanager
}

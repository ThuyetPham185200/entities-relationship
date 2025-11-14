package app

import (
	"log"
	"os"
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
	// ----------------- Kafka -----------------
	kfcfg := kafkaclient.KafkaConfig{
		BootstrapServers: getEnv("KAFKA_BROKER", "broker:9092"),
		Topic:            getEnv("KAFKA_TOPIC_ENTITIES", "entities"),
		ExtraConfig: map[string]string{
			"group.id":          getEnv("KAFKA_GROUP", "group-1"),
			"auto.offset.reset": getEnv("KAFKA_AUTO_OFFSET", "latest"),
		},
	}

	// ----------------- Search Manager -----------------
	sqlitePath := getEnv("SQLITE_PATH", "/data/entities.db") // path inside container
	searchmanager := searchmanager.NewSearchManger(kfcfg, sqlitePath)

	// ----------------- Router & API -----------------
	router := mux.NewRouter()
	api := api.NewSearchAPI(searchmanager)
	api.RegisterRoute(router)
	a.api = api
	a.searchmanager = searchmanager

	// ----------------- HTTP Server -----------------
	httpPort := getEnv("SEARCH_HTTP_PORT", "9010")
	a.httpserver = server.NewHttpServer(":"+httpPort, router)
}

// ----------------- Helper function -----------------
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

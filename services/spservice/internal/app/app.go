package app

import (
	"fmt"
	"log"
	"os"
	"spservice/internal/api"
	"spservice/internal/core/http-server/server"
	"spservice/internal/core/kafkaclient"
	"spservice/internal/core/spmanager"
	"spservice/internal/infra/redisclient"
	"strconv"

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
	// -------- Redis Config from ENV --------
	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
	redisdbnum := os.Getenv("SP_REDIS_DB_NUMBER")
	if redisHost == "" || redisPort == "" {
		panic("Missing REDIS_HOST or REDIS_PORT in environment variables")
	}
	dbNum, err := strconv.Atoi(redisdbnum)
	if err != nil {
		// handle error
		panic("Missing REDIS_HOST or REDIS_PORT in environment variables")
	}

	a.SPManager = spmanager.NewSPManager(
		&redisclient.RedisConfig{
			Host:     redisHost,
			Port:     redisPort,
			Password: "",
			DBNumber: dbNum,
		},
		kafkaclient.KafkaConfig{
			BootstrapServers: getEnv("KAFKA_BROKER", "broker:9092"),
			Topic:            "relationships",
			ExtraConfig: map[string]string{
				"group.id":          getEnv("KAFKA_GROUP", "group-1"),
				"auto.offset.reset": getEnv("KAFKA_AUTO_OFFSET", "latest"),
			},
		},
		kafkaclient.KafkaConfig{
			BootstrapServers: getEnv("KAFKA_BROKER", "broker:9092"),
			Topic:            "spevents-topic",
		},
		getEnv("ERG_GRPC_HOST", "localhost")+":"+getEnv("ERG_GRPC_PORT", "50051"),
		10,
		1000,
		"ERGGraph",
	)
	router := mux.NewRouter()
	a.spapi = api.NewSPAPI(a.SPManager)
	a.spapi.RegisterRoute(router)
	port := os.Getenv("SP_SERVICE_PORT")
	if port == "" {
		port = "9094" // fallback default
	}
	addr := fmt.Sprintf(":%s", port)
	a.httpserver = server.NewHttpServer(addr, router)
}

// ----------------- Helper function -----------------
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

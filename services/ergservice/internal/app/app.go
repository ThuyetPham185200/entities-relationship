package app

import (
	"ergservice/internal/api"
	"ergservice/internal/api/grpcerg/pb"
	"ergservice/internal/core/cdcmanager"
	"ergservice/internal/core/cdcmanager/cdc"
	"ergservice/internal/core/grpcserver/server"
	"ergservice/internal/core/kafkaclient"
	dbclient "ergservice/internal/infra/postgresclient"
	"ergservice/internal/infra/store"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
)

type App struct {
	grpcserser *server.GRPCServer
	erggrpcapi *api.ERGGrpcAPI
	cdcmanager *cdcmanager.CDCManager
}

func NewSRGServiceApp() *App {
	var app = &App{}
	app.init()
	return app
}

func (a *App) Start() {
	if err := a.cdcmanager.Open(); err != nil {
		log.Fatalf("[SRGServiceApp] Failed to start: %v", err)
		return
	}

	time.Sleep(2 * time.Second)
	if err := a.erggrpcapi.Open(); err != nil {
		log.Fatalf("[SRGServiceApp] Failed to start: %v", err)
		return
	}

	time.Sleep(1 * time.Second)
	if err := a.grpcserser.Start(); err != nil {
		log.Fatalf("[SRGServiceApp] Failed to start: %v", err)
		return
	}
}

func (a *App) Stop() {
	if err := a.erggrpcapi.Close(); err != nil {
		log.Fatalf("[SRGServiceApp] Failed to close: %v", err)
		return
	}

	if err := a.grpcserser.Stop(); err != nil {
		log.Printf("[SRGServiceApp] Error stopping server: %v", err)
	}
	if err := a.cdcmanager.Close(); err != nil {
		log.Printf("[SRGServiceApp] Error stopping server: %v", err)
	}
	log.Println("[SRGServiceApp] Server stopped gracefully")
}

// ///////////////////////////////////////////////////////////////////////////////////////
func (a *App) init() {
	// ----------------- Postgres -----------------
	dbcfg := dbclient.PostGresConfig{
		Host:     getEnv("POSTGRES_HOST", "postgres"),
		Port:     getEnv("POSTGRES_PORT", "5432"),
		User:     getEnv("POSTGRES_USER", "erduser"),
		Password: getEnv("POSTGRES_PASSWORD", "erdp@ss"),
		DBname:   getEnv("POSTGRES_DB", "erddb"),
	}

	// ----------------- Kafka -----------------
	consCfgr := kafkaclient.KafkaConfig{
		BootstrapServers: getEnv("KAFKA_BROKER", "broker:9092"),
		Topic:            getEnv("KAFKA_TOPIC_PAIRS", "pairs"),
		ExtraConfig: map[string]string{
			"group.id":          getEnv("KAFKA_GROUP", "group-1"),
			"auto.offset.reset": getEnv("KAFKA_AUTO_OFFSET", "latest"),
		},
	}

	consCfge := kafkaclient.KafkaConfig{
		BootstrapServers: getEnv("KAFKA_BROKER", "broker:9092"),
		Topic:            getEnv("KAFKA_TOPIC_TITLES", "titles"),
		ExtraConfig: map[string]string{
			"group.id":          getEnv("KAFKA_GROUP", "group-1"),
			"auto.offset.reset": getEnv("KAFKA_AUTO_OFFSET", "latest"),
		},
	}

	// ----------------- ERG Store & gRPC -----------------
	ergstore := store.NewERGStore(dbcfg, consCfgr, consCfge)
	a.erggrpcapi = api.NewERGGrpcAPI(ergstore)

	grpcPort := getEnv("ERG_GRPC_PORT", "50051")
	a.grpcserser = server.NewGRPCServer(
		":"+grpcPort, // bind all interfaces
		func(s *grpc.Server) {
			pb.RegisterERGServiceServer(s, a.erggrpcapi)
		},
	)

	// ----------------- CDC -----------------
	cdccfg := &cdc.CDCConfig{
		Replicator:       getEnv("CDC_REPLICATOR", "replicator"),
		Psw:              getEnv("CDC_PASSWORD", "erdp@ss"),
		Address:          getEnv("POSTGRES_HOST", "postgres") + ":" + getEnv("POSTGRES_PORT", "5432"),
		DB:               getEnv("POSTGRES_DB", "erddb"),
		Replication_slot: getEnv("CDC_SLOT", "mydb_slot"),
		OutputPlugin:     getEnv("CDC_PLUGIN", "pgoutput"),
		Publication:      getEnv("CDC_PUBLICATION", "mydb_pub"),
	}

	cfgrelpro := kafkaclient.KafkaConfig{
		BootstrapServers: getEnv("KAFKA_BROKER", "broker:9092"),
		Topic:            ergstore.RelationshipsTable.TableName,
	}
	cfgentpro := kafkaclient.KafkaConfig{
		BootstrapServers: getEnv("KAFKA_BROKER", "broker:9092"),
		Topic:            ergstore.EntitiesTable.TableName,
	}

	a.cdcmanager = cdcmanager.NewCDCManager(
		cdccfg,
		cfgrelpro,
		cfgentpro,
		ergstore.RelationshipsTable.TableName,
		ergstore.EntitiesTable.TableName,
	)
}

// ----------------- Helper function -----------------
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

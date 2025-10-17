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
	if err := a.grpcserser.Start(); err != nil {
		log.Fatalf("❌ Failed to start: %v", err)
		return
	}

	if err := a.cdcmanager.Open(); err != nil {
		log.Fatalf("❌ Failed to start: %v", err)
		return
	}
}

func (a *App) Stop() {
	if err := a.grpcserser.Stop(); err != nil {
		log.Printf("⚠️ Error stopping server: %v", err)
	}
	if err := a.cdcmanager.Close(); err != nil {
		log.Printf("⚠️ Error stopping server: %v", err)
	}
	log.Println("✅ Server stopped gracefully")
}

// ///////////////////////////////////////////////////////////////////////////////////////
func (a *App) init() {
	dbcfg := dbclient.PostGresConfig{
		Host:     "localhost", // IP
		Port:     "5432",      // Port
		User:     "taopq",     // user_name
		Password: "123456a@",  // password
		DBname:   "mydb",      // db
	}
	ergstore := store.NewERGStore(dbcfg)
	a.erggrpcapi = api.NewERGGrpcAPI(ergstore)
	a.grpcserser = server.NewGRPCServer(
		":50051",
		func(s *grpc.Server) {
			pb.RegisterERGServiceServer(s, a.erggrpcapi)
		},
	)

	// cdc
	cdccfg := &cdc.CDCConfig{
		Replicator:       "replicator",
		Psw:              "123456a@",
		Address:          "localhost:5432",
		DB:               "mydb",
		Replication_slot: "mydb_slot",
		OutputPlugin:     "pgoutput",
		Publication:      "mydb_pub",
	}
	cfgrelpro := kafkaclient.KafkaConfig{
		BootstrapServers: "localhost:19092",
		Topic:            ergstore.RelationshipsTable.TableName,
	}
	cfgentpro := kafkaclient.KafkaConfig{
		BootstrapServers: "localhost:19092",
		Topic:            ergstore.EntitiesTable.TableName,
	}
	a.cdcmanager = cdcmanager.NewCDCManager(cdccfg, cfgrelpro,
		cfgentpro, ergstore.RelationshipsTable.TableName,
		ergstore.EntitiesTable.TableName)
}

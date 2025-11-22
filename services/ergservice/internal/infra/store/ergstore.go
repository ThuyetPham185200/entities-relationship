package store

import (
	"ergservice/internal/core/kafkaclient"
	dbclient "ergservice/internal/infra/postgresclient"
	"ergservice/internal/infra/postgresclient/tables"
	"ergservice/internal/infra/store/dataseeding"
	"ergservice/internal/model"
	"fmt"
)

type ERGStore struct {
	DBclient           *dbclient.PostgresClient
	EntitiesTable      *tables.EntitiesTable
	RelationshipsTable *tables.RelationshipsTable
	DataSeeding        *dataseeding.DataSeeding
}

func NewERGStore(cfg dbclient.PostGresConfig, consCfgR kafkaclient.KafkaConfig, consCfgE kafkaclient.KafkaConfig) *ERGStore {
	db := dbclient.NewPostgresClient(cfg)
	et := tables.NewEntitiesTable(db)
	rt := tables.NewRelationshipsTable(db)
	fmt.Printf("Checking and creating tables if not exist...\n")
	if !db.SearchTable(et.TableName) {
		fmt.Printf("%s NOT EXIST - CREATION PROCESS STARTING\n", et.TableName)
		et.CreateTable()
	} else {
		fmt.Printf("%s EXISTED\n", et.TableName)
	}

	if !db.SearchTable(rt.TableName) {
		fmt.Printf("%s NOT EXIST - CREATION PROCESS STARTING\n", rt.TableName)
		rt.CreateTable()
	} else {
		fmt.Printf("%s EXISTED\n", rt.TableName)
	}

	return &ERGStore{
		DBclient:           db,
		EntitiesTable:      et,
		RelationshipsTable: rt,
		DataSeeding:        dataseeding.NewDataSeeding(consCfgR, rt, consCfgE, et),
	}
}

func (s *ERGStore) Open() error {
	return s.DataSeeding.Open()
}

func (s *ERGStore) Close() error {
	return s.DataSeeding.Close()
}

func (e *ERGStore) SuggestEntityName(keyword string, limit int) ([]string, error) {
	return nil, nil
}

func (e *ERGStore) GetEntityByID(id string) (model.GetEntitiesResponse, error) {
	return e.EntitiesTable.GetEntityByID(id)
}

func (e *ERGStore) GetRelationship(src, dst string) (model.GetRelationshipsResponse, error) {
	return e.RelationshipsTable.GetRelationship(src, dst)
}

package store

import (
	"ergservice/internal/core/kafkaclient"
	dbclient "ergservice/internal/infra/postgresclient"
	"ergservice/internal/infra/postgresclient/tables"
	"ergservice/internal/infra/store/dataseeding"
	"ergservice/internal/model"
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

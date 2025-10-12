package store

import (
	dbclient "ergservice/internal/infra/postgresclient"
	"ergservice/internal/infra/postgresclient/tables"
	"ergservice/internal/model"
)

type ERGStore struct {
	DBclient           *dbclient.PostgresClient
	EntitiesTable      *tables.EntitiesTable
	RelationshipsTable *tables.RelationshipsTable
}

func NewERGStore(host, port, user, password, dbname string) *ERGStore {
	db := dbclient.NewPostgresClient(host, port, user, password, dbname)
	return &ERGStore{
		DBclient:           db,
		EntitiesTable:      tables.NewEntitiesTable(db),
		RelationshipsTable: tables.NewRelationshipsTable(db),
	}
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

package store

import (
	"fmt"
	"searchservice/internal/infra/sqlite/dbclient"
	"searchservice/internal/infra/sqlite/dbclient/tables"
)

type SearchStore struct {
	dbclient      *dbclient.SQLiteClient
	entitiestable *tables.EntitiesTable
}

func NewSearchStore(dbpath string) *SearchStore {
	db := dbclient.NewSQLiteClient(dbpath)
	tb := tables.NewEntitiesTable(db)
	if !db.SearchTable(tb.TableName) {
		fmt.Printf("%s NOT EXIST - CREATION PROCESS STARTING\n", tb.TableName)
		tb.CreateTable()
	} else {
		fmt.Printf("%s EXISTED\n", tb.TableName)
	}
	return &SearchStore{
		dbclient:      db,
		entitiestable: tb,
	}
}

func (s *SearchStore) IndexEntity(id, name string) error {
	return s.entitiestable.Insert(map[string]interface{}{
		"id":   id,
		"name": name,
	})
}

func (s *SearchStore) DeleteEntity(id string) error {
	return s.entitiestable.DeleteEntity(id)
}

func (s *SearchStore) GetAllEntities() []map[string]interface{} {
	return s.entitiestable.GetAll()
}

func (s *SearchStore) Close() {
	s.dbclient.Close()
}

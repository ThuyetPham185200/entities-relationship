package main

import (
	"fmt"
	"searchservice/internal/infra/sqlite/dbclient"
	"searchservice/internal/infra/sqlite/dbclient/tables"
)

func main() {
	sqlite := dbclient.NewSQLiteClient("../data/entities.db")
	defer sqlite.Close()

	entities := tables.NewEntitiesTable(sqlite)
	entities.CreateTable()

	// entities.Insert(map[string]interface{}{
	// 	"id":   "123e4567-e89b-12d3-a456-426614174000",
	// 	"name": "Albert Einstein",
	// })

	res := entities.GetAll()
	fmt.Println(res)
}

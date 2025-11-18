package main

import (
	"fmt"
	"log"
	"os"
	"searchservice/internal/infra/sqlite/dbclient"
	"searchservice/internal/infra/sqlite/dbclient/tables"
)

func main() {
	sqlitePath := os.Getenv("SQLITE_PATH")
	if sqlitePath == "" {
		log.Fatal("❌ SQLITE_PATH environment variable is not set")
	}

	sqlite := dbclient.NewSQLiteClient(sqlitePath)
	defer sqlite.Close()

	entities := tables.NewEntitiesTable(sqlite)
	entities.CreateTable()

	// Optional: insert seed data
	// entities.Insert(map[string]interface{}{
	// 	"id":   "123e4567-e89b-12d3-a456-426614174000",
	// 	"name": "Albert Einstein",
	// })

	res := entities.GetAll()
	fmt.Println(res)
}

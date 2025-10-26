package main

import (
	dbclient "ergservice/internal/infra/postgresclient"
	"ergservice/internal/infra/postgresclient/tables"
	"fmt"
	"log"
)

func main() {
	client := dbclient.NewPostgresClient(
		dbclient.PostGresConfig{
			Host:     "localhost", // IP
			Port:     "5432",      // Port
			User:     "taopq",     // user_name
			Password: "123456a@",  // password
			DBname:   "mydb",      // db
		})
	defer client.Close()
	// ////////////////////////////////////////////////////////////////////////////////////
	// // Tạo bảng Domains
	// domainsTable := tables.NewDomainsTable(client)

	// if !client.SearchTable(domainsTable.TableName) {
	// 	fmt.Printf("%s NOT EXIST - CREATION PROCESS STARTING\n", domainsTable.TableName)
	// 	domainsTable.CreateTable()
	// } else {
	// 	fmt.Printf("%s EXISTED\n", domainsTable.TableName)
	// }

	// // Lấy tất cả Domains
	// rows, err := domainsTable.GetAll()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// for _, row := range rows {
	// 	fmt.Println(row)
	// }
	// ////////////////////////////////////////////////////////////////////////////////////
	// // Tạo bảng Entity Type
	// entityTypeTable := tables.NewEntityTypesTable(client)

	// if !client.SearchTable(entityTypeTable.TableName) {
	// 	fmt.Printf("%s NOT EXIST - CREATION PROCESS STARTING\n", entityTypeTable.TableName)
	// 	entityTypeTable.CreateTable()
	// } else {
	// 	fmt.Printf("%s EXISTED\n", entityTypeTable.TableName)
	// }

	// // Lấy tất cả Entity Type
	// rows, err = entityTypeTable.GetAll()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// for _, row := range rows {
	// 	fmt.Println(row)
	// }
	// ////////////////////////////////////////////////////////////////////////////////////
	// // Tạo bảng RelationshipTypes
	// relationshipTypeTable := tables.NewRelationshipTypesTable(client)

	// if !client.SearchTable(relationshipTypeTable.TableName) {
	// 	fmt.Printf("%s NOT EXIST - CREATION PROCESS STARTING\n", relationshipTypeTable.TableName)
	// 	relationshipTypeTable.CreateTable()
	// } else {
	// 	fmt.Printf("%s EXISTED\n", relationshipTypeTable.TableName)
	// }

	// // Lấy tất cả RelationshipTypes
	// rows, err = relationshipTypeTable.GetAll()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// for _, row := range rows {
	// 	fmt.Println(row)
	// }
	////////////////////////////////////////////////////////////////////////////////////
	// Tạo bảng Entities
	entitiesTable := tables.NewEntitiesTable(client)

	if !client.SearchTable(entitiesTable.TableName) {
		fmt.Printf("%s NOT EXIST - CREATION PROCESS STARTING\n", entitiesTable.TableName)
		entitiesTable.CreateTable()
	} else {
		fmt.Printf("%s EXISTED\n", entitiesTable.TableName)
	}

	// Lấy tất cả Entities
	rows, err := entitiesTable.GetAll()
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range rows {
		fmt.Println(row)
	}
	////////////////////////////////////////////////////////////////////////////////////
	// Tạo bảng Relationships
	relationshipsTable := tables.NewRelationshipsTable(client)

	if !client.SearchTable(relationshipsTable.TableName) {
		fmt.Printf("%s NOT EXIST - CREATION PROCESS STARTING\n", relationshipsTable.TableName)
		relationshipsTable.CreateTable()
	} else {
		fmt.Printf("%s EXISTED\n", relationshipsTable.TableName)
	}

	// Lấy tất cả Relationships
	rows, err = relationshipsTable.GetAll()
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range rows {
		fmt.Println(row)
	}
}

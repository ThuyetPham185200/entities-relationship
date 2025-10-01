package main

import (
	dbclient "ergservice/internal/infra/postgresclient"
	"ergservice/internal/infra/postgresclient/tables"
	"fmt"
	"log"
)

func main() {
	client := dbclient.NewPostgresClient(
		"localhost", // IP
		"5432",      // Port
		"taopq",     // user_name
		"123456a@",  // password
		"mydb",      // db
	)
	defer client.Close()

	// Tạo bảng rules
	domainsTable := tables.NewDomainsTable(client)

	if !client.SearchTable(domainsTable.TableName) {
		fmt.Printf("%s NOT EXIST - CREATION PROCESS STARTING\n", domainsTable.TableName)
		domainsTable.CreateTable()
	} else {
		fmt.Printf("%s EXISTED\n", domainsTable.TableName)
	}

	// Lấy tất cả rules
	rows, err := domainsTable.GetAll()
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range rows {
		fmt.Println(row)
	}
}

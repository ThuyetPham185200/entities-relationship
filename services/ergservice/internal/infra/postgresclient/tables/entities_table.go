package tables

import dbclient "ergservice/internal/infra/postgresclient"

// EntitiesTable kế thừa BaseTable
type EntitiesTable struct {
	dbclient.BaseTable
}

// NewEntitiesTable khởi tạo table entities
func NewEntitiesTable(client *dbclient.PostgresClient) *EntitiesTable {
	return &EntitiesTable{
		BaseTable: dbclient.BaseTable{
			Client:    client,
			TableName: "entities",
			Columns: map[string]string{
				"entity_id":         "UUID PRIMARY KEY",
				"name":              "VARCHAR(255) NOT NULL",
				"entity_type_id":    "UUID NOT NULL",
				"short_description": "TEXT",
				"ref_link":          "VARCHAR(500)",
				"created_at":        "TIMESTAMP NOT NULL DEFAULT now()",
				"updated_at":        "TIMESTAMP NOT NULL DEFAULT now()",
			},
			Constraints: []string{
				"FOREIGN KEY (entity_type_id) REFERENCES entity_types(entity_type_id)",
				"UNIQUE (name, entity_type_id)",
			},
		},
	}
}

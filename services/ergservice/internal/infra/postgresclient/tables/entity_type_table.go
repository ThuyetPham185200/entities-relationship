package tables

import dbclient "ergservice/internal/infra/postgresclient"

// EntityTypesTable kế thừa BaseTable
type EntityTypesTable struct {
	dbclient.BaseTable
}

// NewEntityTypesTable khởi tạo table entity_types
func NewEntityTypesTable(client *dbclient.PostgresClient) *EntityTypesTable {
	return &EntityTypesTable{
		BaseTable: dbclient.BaseTable{
			Client:    client,
			TableName: "entity_types",
			Columns: map[string]string{
				"entity_type_id": "UUID PRIMARY KEY",
				"name":           "VARCHAR(100) NOT NULL",
				"description":    "TEXT",
				"domain_id":      "UUID NOT NULL",
				"created_at":     "TIMESTAMP NOT NULL DEFAULT now()",
				"updated_at":     "TIMESTAMP NOT NULL DEFAULT now()",
			},
			Constraints: []string{
				"FOREIGN KEY (domain_id) REFERENCES domains(domain_id)",
				"UNIQUE (name, domain_id)",
			},
		},
	}
}

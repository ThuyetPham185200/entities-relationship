package tables

import (
	dbclient "ergservice/internal/infra/postgresclient"
)

// RelationshipTypesTable kế thừa BaseTable
type RelationshipTypesTable struct {
	dbclient.BaseTable
}

// NewRelationshipTypesTable khởi tạo table relationship_types
func NewRelationshipTypesTable(client *dbclient.PostgresClient) *RelationshipTypesTable {
	return &RelationshipTypesTable{
		BaseTable: dbclient.BaseTable{
			Client:    client,
			TableName: "relationship_types",
			Columns: map[string]string{
				"rel_type_id": "UUID PRIMARY KEY",
				"name":        "VARCHAR(100) NOT NULL",
				"description": "TEXT",
				"domain_id":   "UUID NOT NULL",
				"created_at":  "TIMESTAMP NOT NULL DEFAULT now()",
				"updated_at":  "TIMESTAMP NOT NULL DEFAULT now()",
			},
			Constraints: []string{
				"FOREIGN KEY (domain_id) REFERENCES domains(domain_id)",
				"UNIQUE (name, domain_id)",
			},
		},
	}
}

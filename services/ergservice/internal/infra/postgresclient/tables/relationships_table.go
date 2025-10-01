package tables

import dbclient "ergservice/internal/infra/postgresclient"

// RelationshipsTable kế thừa BaseTable
type RelationshipsTable struct {
	dbclient.BaseTable
}

// NewRelationshipsTable khởi tạo table relationships
func NewRelationshipsTable(client *dbclient.PostgresClient) *RelationshipsTable {
	return &RelationshipsTable{
		BaseTable: dbclient.BaseTable{
			Client:    client,
			TableName: "relationships",
			Columns: map[string]string{
				"rel_id":            "UUID PRIMARY KEY",
				"entity_src":        "UUID NOT NULL",
				"entity_dst":        "UUID NOT NULL",
				"rel_type_id":       "UUID NOT NULL",
				"short_description": "TEXT",
				"ref_link":          "VARCHAR(500)",
				"created_at":        "TIMESTAMP NOT NULL DEFAULT now()",
				"updated_at":        "TIMESTAMP NOT NULL DEFAULT now()",
			},
			Constraints: []string{
				"FOREIGN KEY (entity_src) REFERENCES entities(entity_id)",
				"FOREIGN KEY (entity_dst) REFERENCES entities(entity_id)",
				"FOREIGN KEY (rel_type_id) REFERENCES relationship_types(rel_type_id)",
			},
		},
	}
}

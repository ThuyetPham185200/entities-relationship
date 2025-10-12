package tables

import (
	dbclient "ergservice/internal/infra/postgresclient"
	"ergservice/internal/model"
)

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

func (e *EntitiesTable) GetEntityByID(id string) (model.GetEntitiesResponse, error) {
	var resp model.GetEntitiesResponse

	query := `SELECT entity_id, name, short_description, ref_link, entity_type_id, created_at, updated_at FROM entities WHERE entity_id = $1`
	var EntityTypeID string
	err := e.Client.DB.QueryRow(query, id).Scan(
		&resp.EntityID,
		&resp.Name,
		&resp.ShortDescription,
		&resp.RefLink,
		&EntityTypeID,
		&resp.CreatedAt,
		&resp.UpdatedAt,
	)
	if err != nil {
		return resp, err
	}

	// Step 2: get entity type name
	queryType := `SELECT name FROM entity_types WHERE entity_type_id = $1`
	err = e.Client.DB.QueryRow(queryType, EntityTypeID).Scan(&resp.EntityType)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

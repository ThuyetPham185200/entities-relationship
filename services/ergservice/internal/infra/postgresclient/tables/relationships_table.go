package tables

import (
	"database/sql"
	dbclient "ergservice/internal/infra/postgresclient"
	"ergservice/internal/model"
	"errors"
	"fmt"
)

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
				"short_description": "TEXT",
				"ref_link":          "VARCHAR(500)",
				"created_at":        "TIMESTAMP NOT NULL DEFAULT now()",
				"updated_at":        "TIMESTAMP NOT NULL DEFAULT now()",
			},
			Constraints: []string{
				"FOREIGN KEY (entity_src) REFERENCES entities(entity_id)",
				"FOREIGN KEY (entity_dst) REFERENCES entities(entity_id)",
				// ✅ Thêm composite index
				"CREATE INDEX IF NOT EXISTS idx_relationships_src_dst ON relationships (entity_src, entity_dst)",
			},
		},
	}
}

func (e *RelationshipsTable) GetRelationship(srcid, dstid string) (model.GetRelationshipsResponse, error) {
	var resp model.GetRelationshipsResponse

	// Step 1: lấy dữ liệu từ bảng relationships
	query := `
		SELECT 
			rel_id, 
			entity_src, 
			entity_dst, 
			short_description, 
			ref_link, 
			created_at, 
			updated_at
		FROM relationships
		WHERE entity_src = $1 AND entity_dst = $2
		LIMIT 1;
	`

	err := e.Client.DB.QueryRow(query, srcid, dstid).Scan(
		&resp.RelID,
		&resp.EntitySrc,
		&resp.EntityDst,
		&resp.ShortDescription,
		&resp.RefLink,
		&resp.CreatedAt,
		&resp.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return resp, fmt.Errorf("relationship not found between %s and %s", srcid, dstid)
		}
		return resp, err
	}

	return resp, nil
}

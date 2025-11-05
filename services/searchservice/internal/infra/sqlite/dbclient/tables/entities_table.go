package tables

import (
	"fmt"
	"log"
	"searchservice/internal/infra/sqlite/dbclient"
)

type EntitiesTable struct {
	dbclient.BaseTable
}

// NewEntitiesTable initializes the "entities" table in SQLite
func NewEntitiesTable(client *dbclient.SQLiteClient) *EntitiesTable {
	return &EntitiesTable{
		BaseTable: dbclient.BaseTable{
			Client:    client,
			TableName: "entities",
			Columns: map[string]string{
				"id":   "TEXT PRIMARY KEY", // SQLite doesn't have UUID, store as TEXT
				"name": "TEXT NOT NULL",
			},
			Constraints: []string{
				"CREATE INDEX IF NOT EXISTS idx_entities_id ON entities(id);",
				"CREATE INDEX IF NOT EXISTS idx_entities_name ON entities(name);",
			},
		},
	}
}

func (e *EntitiesTable) DeleteEntity(id string) error {
	query := fmt.Sprintf(`DELETE FROM %s WHERE id = ?;`, e.TableName)
	result, err := e.Client.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("❌ [EntitiesTable] Lỗi xóa entity %s: %v", id, err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("⚠️ [EntitiesTable] Không tìm thấy entity với id %s", id)
	}

	log.Printf("✅ [EntitiesTable] Entity %s đã được xóa.", id)
	return nil
}

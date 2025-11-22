package dbclient

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type SQLiteClient struct {
	DB *sql.DB
}

// NewSQLiteClient creates or opens a SQLite database file.
func NewSQLiteClient(filepath string) *SQLiteClient {
	db, err := sql.Open("sqlite3", filepath)
	if err != nil {
		log.Fatalf("❌ Không thể mở kết nối SQLite: %v", err)
	}

	// Check connection
	if err := db.Ping(); err != nil {
		log.Fatalf("❌ Không thể ping SQLite DB: %v", err)
	}

	log.Printf("✅ Kết nối SQLite thành công! (File: %s)\n", filepath)
	return &SQLiteClient{DB: db}
}

// Close closes the SQLite DB connection
func (sc *SQLiteClient) Close() {
	if sc.DB != nil {
		sc.DB.Close()
	}
}

// SearchTable checks whether a table exists in SQLite
func (sc *SQLiteClient) SearchTable(table string) bool {
	if sc.DB == nil {
		log.Println("❌ Database connection is not initialized")
		return false
	}

	var exists bool

	// SQLite stores schema info in sqlite_master
	query := `
		SELECT COUNT(*) > 0
		FROM sqlite_master
		WHERE type='table' AND name = ?
	`

	err := sc.DB.QueryRow(query, table).Scan(&exists)
	if err != nil {
		log.Printf("❌ Error checking table existence: %v", err)
		return false
	}

	return exists
}

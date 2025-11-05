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

func (sc *SQLiteClient) Close() {
	if sc.DB != nil {
		sc.DB.Close()
	}
}

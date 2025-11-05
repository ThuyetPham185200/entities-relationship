package dbclient

import (
	"fmt"
	"log"
	"strings"
)

type BaseTable struct {
	Client      *SQLiteClient
	TableName   string
	Columns     map[string]string // column_name -> type (e.g. "id": "INTEGER PRIMARY KEY AUTOINCREMENT")
	Constraints []string          // danh sách constraint ở mức table (FOREIGN KEY, UNIQUE, CHECK, ...)
}

// CreateTable tạo bảng dựa trên metadata và tạo index/constraints
func (bt *BaseTable) CreateTable() {
	// 1️⃣ Create table
	var cols []string
	for col, typ := range bt.Columns {
		cols = append(cols, fmt.Sprintf("%s %s", col, typ))
	}

	query := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (%s);`,
		bt.TableName,
		strings.Join(cols, ", "),
	)

	_, err := bt.Client.DB.Exec(query)
	if err != nil {
		log.Fatalf("❌ Lỗi tạo bảng %s: %v", bt.TableName, err)
	}
	log.Printf("✅ Bảng %s sẵn sàng.", bt.TableName)

	// 2️⃣ Execute constraints/indexes if any
	for _, c := range bt.Constraints {
		_, err := bt.Client.DB.Exec(c)
		if err != nil {
			log.Fatalf("❌ Lỗi tạo constraint/index trên %s: %v", bt.TableName, err)
		}
		log.Printf("✅ Constraint/Index executed: %s", c)
	}
}

// Insert thêm dữ liệu vào bảng SQLite, an toàn với duplicate key
func (bt *BaseTable) Insert(values map[string]interface{}) error {
	cols := []string{}
	vals := []interface{}{}
	placeholders := []string{}

	for col, val := range values {
		cols = append(cols, col)
		vals = append(vals, val)
		placeholders = append(placeholders, "?") // SQLite uses ? placeholders
	}

	// Build insert query with "INSERT OR IGNORE" to avoid duplicate key errors
	query := fmt.Sprintf(`INSERT OR IGNORE INTO %s (%s) VALUES (%s);`,
		bt.TableName,
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)

	_, err := bt.Client.DB.Exec(query, vals...)
	if err != nil {
		log.Printf("❌ Lỗi insert vào %s: %v", bt.TableName, err)
		return err
	}

	log.Printf("✅ Insert (hoặc bỏ qua nếu trùng) thành công vào %s", bt.TableName)
	return nil
}

// GetAll lấy tất cả dữ liệu
func (bt *BaseTable) GetAll() []map[string]interface{} {
	query := fmt.Sprintf(`SELECT * FROM %s;`, bt.TableName)
	rows, err := bt.Client.DB.Query(query)
	if err != nil {
		log.Printf("❌ Lỗi query %s: %v", bt.TableName, err)
		return nil
	}
	defer rows.Close()

	cols, _ := rows.Columns()
	var results []map[string]interface{}

	for rows.Next() {
		values := make([]interface{}, len(cols))
		valuePtrs := make([]interface{}, len(cols))
		for i := range cols {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			log.Printf("❌ Lỗi scan row: %v", err)
			continue
		}

		row := make(map[string]interface{})
		for i, col := range cols {
			val := values[i]
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}

		results = append(results, row)
	}

	log.Printf("✅ Lấy %d dòng từ %s", len(results), bt.TableName)
	return results
}

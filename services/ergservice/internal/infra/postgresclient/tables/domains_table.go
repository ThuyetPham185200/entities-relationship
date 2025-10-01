package tables

import dbclient "ergservice/internal/infra/postgresclient"

// DomainsTable kế thừa BaseTable
type DomainsTable struct {
	dbclient.BaseTable
}

// NewDomainsTable khởi tạo table domains
func NewDomainsTable(client *dbclient.PostgresClient) *DomainsTable {
	return &DomainsTable{
		BaseTable: dbclient.BaseTable{
			Client:    client,
			TableName: "domains",
			Columns: map[string]string{
				"domain_id":   "UUID PRIMARY KEY",
				"name":        "VARCHAR(100) NOT NULL UNIQUE",
				"description": "TEXT",
			},
			Constraints: []string{
				"UNIQUE (name)",
			},
		},
	}
}

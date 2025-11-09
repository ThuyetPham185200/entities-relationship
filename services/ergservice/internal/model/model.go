package model

import "database/sql"

type GetRelationshipsResponse struct {
	RelID            string         `json:"rel_id"`
	EntitySrc        string         `json:"entity_src"`
	EntityDst        string         `json:"entity_dst"`
	ShortDescription sql.NullString `json:"short_description"`
	RefLink          sql.NullString `json:"ref_link"`
	CreatedAt        sql.NullString `json:"created_at,omitempty"`
	UpdatedAt        sql.NullString `json:"updated_at,omitempty"`
}

type GetEntitiesResponse struct {
	EntityID         string         `json:"entity_id"`
	Name             string         `json:"name"`
	ShortDescription sql.NullString `json:"short_description"`
	RefLink          sql.NullString `json:"ref_link"`
	CreatedAt        sql.NullString `json:"created_at,omitempty"`
	UpdatedAt        sql.NullString `json:"updated_at,omitempty"`
}

type DBEvent struct {
	DBName string      `json:"db_name"`
	DBID   uint32      `json:"db_id"`
	CMD    string      `json:"cmd"`
	Data   interface{} `json:"data"`
}

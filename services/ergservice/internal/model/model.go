package model

// GetEntitiesResponse represents detailed information of an entity.
type GetEntitiesResponse struct {
	EntityID         string `json:"entity_id"`
	Name             string `json:"name"`
	EntityType       string `json:"entity_type"`
	ShortDescription string `json:"short_description"`
	RefLink          string `json:"ref_link"`
	CreatedAt        string `json:"created_at,omitempty"`
	UpdatedAt        string `json:"updated_at,omitempty"`
}

// GetRelationshipsResponse represents information of a relationship between two entities.
type GetRelationshipsResponse struct {
	RelID            string `json:"rel_id"`
	EntitySrc        string `json:"entity_src"`
	EntityDst        string `json:"entity_dst"`
	RelType          string `json:"rel_type"`
	ShortDescription string `json:"short_description"`
	RefLink          string `json:"ref_link"`
	CreatedAt        string `json:"created_at,omitempty"`
	UpdatedAt        string `json:"updated_at,omitempty"`
}

type DBEvent struct {
	DBName string      `json:"db_name"`
	DBID   uint32      `json:"db_id"`
	CMD    string      `json:"cmd"`
	Data   interface{} `json:"data"`
}

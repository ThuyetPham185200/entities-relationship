package model

type EntityInformation struct {
	Name             string `json:"name"`
	Id               string `json:"id"`
	EntityType       string `json:"entity_type"`
	ShortDescription string `json:"short_description"`
	RefLink          string `json:"ref_link"`
}

type SPEventType string

const (
	SPEventTypeLog    SPEventType = "log"
	SPEventTypeResult SPEventType = "result"
)

type SPEvent struct {
	RequestID string      `json:"request_id"`
	Type      SPEventType `json:"type"` // "log" or "result"
	PathIndex int32       `json:"pathidx"`
	// Log event
	Message string `json:"message,omitempty"`

	Entities      []EntityInformation
	Relationships []RelationshipInformation
}

type RelationshipInformation struct {
	EntitySrc        string `json:"entity_src"`
	EntityDst        string `json:"entity_dst"`
	RelationshipType string `json:"relationship_type"`
	ShortDescription string `json:"short_description"`
	RefLink          string `json:"ref_link"`
}

type DBEvent struct {
	DBName string      `json:"db_name"`
	DBID   uint32      `json:"db_id"`
	CMD    string      `json:"cmd"`
	Data   interface{} `json:"data"`
}

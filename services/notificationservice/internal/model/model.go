package model

type EntityInformation struct {
	Name             string `json:"name"`
	EntityType       string `json:"entity_type"`
	ShortDescription string `json:"short_description"`
	RefLink          string `json:"ref_link"`
}

type SPEvent struct {
	RequestID     string `json:"request_id"`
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

type WSClientInfo struct {
	// Network info
	IP   string `json:"ip"`
	Port string `json:"port"`
}

package model

type DBEvent struct {
	DBName string      `json:"db_name"`
	DBID   uint32      `json:"db_id"`
	CMD    string      `json:"cmd"`
	Data   interface{} `json:"data"`
}

type Entity struct {
	EntityID string `json:"entity_id"`
	Name     string `json:"name"`
}

package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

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

type ERGStore interface {
	SuggestEntityName(keyword string, limit int) ([]string, error)

	GetEntityByID(id string) (GetEntitiesResponse, error)

	GetRelationship(src, dst string) (GetRelationshipsResponse, error)
}

type ERGAPI struct {
}

func (e *ERGAPI) RegisterRoute(r *mux.Router) {
	r.HandleFunc("api/v1/suggest", e.handleSuggestEntityName).Methods("GET")
	r.HandleFunc("api/v1/erg/entities/details", e.handleGetEntitiesInforbyIDs).Methods("GET")
	r.HandleFunc("api/v1/erg/relationships/details", e.handleGetRelationshipsInforbyIDs).Methods("GET")
}

func (e *ERGAPI) handleSuggestEntityName(w http.ResponseWriter, r *http.Request) {

}

func (e *ERGAPI) handleGetEntitiesInforbyIDs(w http.ResponseWriter, r *http.Request) {

}

func (e *ERGAPI) handleGetRelationshipsInforbyIDs(w http.ResponseWriter, r *http.Request) {

}

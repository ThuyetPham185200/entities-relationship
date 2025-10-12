package api

import (
	"ergservice/internal/model"
	"net/http"

	"github.com/gorilla/mux"
)

type ERGStore interface {
	SuggestEntityName(keyword string, limit int) ([]string, error)

	GetEntityByID(id string) (model.GetEntitiesResponse, error)

	GetRelationship(src, dst string) (model.GetRelationshipsResponse, error)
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

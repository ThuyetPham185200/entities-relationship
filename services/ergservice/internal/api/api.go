package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

type ERGStore interface {
}

type ERGAPI struct {
}

func (e *ERGAPI) RegisterRoute(r *mux.Router) {
	r.HandleFunc("api/v1/suggest", e.handleSuggestEntityName).Methods("GET")
	r.HandleFunc("api/v1/srp/search", e.handleGetShortestPath).Methods("GET")
	r.HandleFunc("api/v1/erg/entities/details", e.handleGetEntitiesInforbyIDs).Methods("GET")
	r.HandleFunc("api/v1/erg/relationships/details", e.handleGetRelationshipsInforbyIDs).Methods("GET")

}

func (e *ERGAPI) handleSuggestEntityName(w http.ResponseWriter, r *http.Request) {

}

func (e *ERGAPI) handleGetShortestPath(w http.ResponseWriter, r *http.Request) {

}

func (e *ERGAPI) handleGetEntitiesInforbyIDs(w http.ResponseWriter, r *http.Request) {

}

func (e *ERGAPI) handleGetRelationshipsInforbyIDs(w http.ResponseWriter, r *http.Request) {

}

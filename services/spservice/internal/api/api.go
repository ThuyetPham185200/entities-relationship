package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

type SPAPI struct {
}

func NewSPAPI() *SPAPI {
	return &SPAPI{}
}

func (e *SPAPI) RegisterRoute(r *mux.Router) {
	r.HandleFunc("api/v1/srp/search", e.handleGetShortestPath).Methods("GET")
}

func (e *SPAPI) handleGetShortestPath(w http.ResponseWriter, r *http.Request) {

}

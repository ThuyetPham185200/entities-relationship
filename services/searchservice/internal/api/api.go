package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"searchservice/internal/core/searchengine/trie"
	"strconv"

	"golang.org/x/text/unicode/norm"

	"github.com/gorilla/mux"
)

type SearchManger interface {
	Search(keyword string, size int) ([]trie.WordWithID, error)
}

type SearchAPI struct {
	searchmanager SearchManger
}

func NewSearchAPI(s SearchManger) *SearchAPI {
	return &SearchAPI{
		searchmanager: s,
	}
}

func (e *SearchAPI) RegisterRoute(r *mux.Router) {
	r.HandleFunc("/api/v1/et/search", e.handleSeachNameEntity).Methods("GET")
}

// handleGetShortestPath xử lý request shortest path
func (e *SearchAPI) handleSeachNameEntity(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.URL.String())
	keyword := r.URL.Query().Get("keyword")
	sizeStr := r.URL.Query().Get("size")

	size := 5 // default
	if s, err := strconv.Atoi(sizeStr); err == nil {
		size = s
	}
	// ⚡ Normalize keyword to NFC to match Trie
	keyword = norm.NFC.String(keyword)

	fmt.Printf("[SearchAPI] search for: %q\n", keyword)
	fmt.Println("[SearchAPI] search for:", keyword)
	results, err := e.searchmanager.Search(keyword, size)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Println(results)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

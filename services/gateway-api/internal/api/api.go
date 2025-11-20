package apis

import (
	"net/http"
	"os"
	"strconv"
)

// ===== Struct cho 1 Endpoint =====
type Endpoint struct {
	Name        string
	Method      string
	Path        string
	RequireAuth bool
	RateLimit   int // per second
}

// ===== Struct cho Group Endpoint / Internal Service =====
type ServiceGroup struct {
	Name      string
	IP        string
	Port      int
	Endpoints []Endpoint
}

// helper to read port from env or fallback
func getPort(envVar string, defaultPort int) int {
	if p, ok := os.LookupEnv(envVar); ok {
		if port, err := strconv.Atoi(p); err == nil {
			return port
		}
	}
	return defaultPort
}

// helper to read host from env or fallback
func getHost(envVar string, defaultHost string) string {
	if v, ok := os.LookupEnv(envVar); ok && v != "" {
		return v
	}
	return defaultHost
}

// ===== SP Service =====
var SPService = ServiceGroup{
	Name: "SPService",
	IP:   getHost("SP_SERVICE_HOST", "spservice"), // <── FIXED
	Port: getPort("SP_SERVICE_PORT", 9094),        // <── FIXED
	Endpoints: []Endpoint{
		{
			Name:        "SRPSearch",
			Method:      http.MethodGet,
			Path:        "/api/v1/srp/search",
			RequireAuth: false,
			RateLimit:   1,
		},
	},
}

// ===== Search Service =====
var SearchService = ServiceGroup{
	Name: "SearchService",
	IP:   getHost("SEARCH_SERVICE_HOST", "searchservice"), // <── FIXED
	Port: getPort("SEARCH_HTTP_PORT", 9010),               // <── FIXED
	Endpoints: []Endpoint{
		{
			Name:        "SearchEntity",
			Method:      http.MethodGet,
			Path:        "/api/v1/et/search",
			RequireAuth: false,
			RateLimit:   5,
		},
	},
}

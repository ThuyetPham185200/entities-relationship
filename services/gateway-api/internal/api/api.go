package apis

import "net/http"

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

// ===== SP Service =====
var SPService = ServiceGroup{
	Name: "SPService",
	IP:   "localhost",
	Port: 9094,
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
	IP:   "localhost",
	Port: 9095,
	Endpoints: []Endpoint{
		{
			Name:        "SearchEntity",
			Method:      http.MethodGet,
			Path:        "/api/v1/et/search",
			RequireAuth: false, // tùy chọn
			RateLimit:   5,
		},
	},
}

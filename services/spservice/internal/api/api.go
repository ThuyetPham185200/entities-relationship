package api

import (
	"fmt"
	"net/http"
	"spservice/internal/core/notificationserviceclient"
	"spservice/utils/apihelper"

	"github.com/gorilla/mux"
)

type SPManager interface {
	Start()
	Stop()
	Submit(requestID, start, end string) error
}

type NotificationServiceClient interface {
	GetWebsocketServerInfo() (*notificationserviceclient.WSResponse, error)
}

type SPAPI struct {
	spmanager   SPManager
	notiservice notificationserviceclient.NotificationServiceClient
}

func NewSPAPI() *SPAPI {
	return &SPAPI{}
}

func (e *SPAPI) RegisterRoute(r *mux.Router) {
	r.HandleFunc("api/v1/srp/search", e.handleGetShortestPath).Methods("GET")
}

// handleGetShortestPath xử lý request shortest path
func (e *SPAPI) handleGetShortestPath(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	domain := query.Get("domain")
	entityOne := query.Get("entity_one")
	entityTwo := query.Get("entity_two")

	if domain == "" || entityOne == "" || entityTwo == "" {
		apihelper.WriteError(w, http.StatusBadRequest, "missing required query parameters: domain, entity_one, entity_two")
		return
	}

	// Tạo request ID
	requestID := apihelper.NewRequestID()

	// Get WebSocket server info from Notification Service
	wsinfo, err := e.notiservice.GetWebsocketServerInfo()
	if err != nil {
		apihelper.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("failed to get websocket info: %v", err))
		return
	}
	// Trả về thông tin cho client
	resp := map[string]interface{}{
		"request_id": requestID,
		"websocket_server_info": map[string]string{
			"ip":   wsinfo.IP,
			"port": wsinfo.PORT,
		},
		"status": "shortest path processing",
	}

	// Submit job tới SPManager (xử lý async)
	err = e.spmanager.Submit(requestID, entityOne, entityTwo)
	if err != nil {
		apihelper.WriteError(w, http.StatusInternalServerError, "failed to submit shortest path task")
		return
	}

	apihelper.WriteJSON(w, http.StatusOK, resp)
}

package notificationserviceclient

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type NotificationServiceClient struct {
	BaseURL string
	Client  *http.Client
}

func NewNotificationServiceClient(baseURL string) *NotificationServiceClient {
	return &NotificationServiceClient{
		BaseURL: baseURL,
		Client:  &http.Client{},
	}
}

type WSResponse struct {
	IP   string `json:"ip"`
	PORT string `json:"port"`
}

func (u *NotificationServiceClient) GetWebsocketServerInfo() (*WSResponse, error) {
	url := fmt.Sprintf("%s/api/v1/notification-service/ws/info", u.BaseURL)

	resp, err := u.Client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call notification service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("notification service error: %s", string(body))
	}

	var ws WSResponse
	if err := json.NewDecoder(resp.Body).Decode(&ws); err != nil {
		return nil, fmt.Errorf("invalid JSON from notification service: %w", err)
	}

	return &ws, nil
}

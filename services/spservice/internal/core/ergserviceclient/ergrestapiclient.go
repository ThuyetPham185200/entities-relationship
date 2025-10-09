package ergserviceclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

type ERGServiceClient struct {
	BaseURL string
	Client  *http.Client
}

func NewERGServiceClient(baseURL string) *ERGServiceClient {
	return &ERGServiceClient{
		BaseURL: baseURL,
		Client:  &http.Client{},
	}
}

type GetEntitiesRequest struct {
	IDs []string `json:"ids"`
}

type GetEntitiesResponse struct {
	Name             string `json:"name"`
	EntityType       string `json:"entity_type"`
	ShortDescription string `json:"short_description"`
	RefLink          string `json:"ref_link"`
}

type GetRelationshipsResponse struct {
	EntitySrc        string `json:"entity_src"`
	EntityDst        string `json:"entity_dst"`
	RelationshipType string `json:"relationship_type"`
	ShortDescription string `json:"short_description"`
	RefLink          string `json:"ref_link"`
}

type GetRelationshipsRequest struct {
	Pairs [][2]string `json:"ids"` // Example: [["E5001", "E5002"], ["E6003", "E6010"]]
}

// GetEntitiesProfile queries ERGService for multiple entity profiles
func (u *ERGServiceClient) GetEntitiesProfile(entityIDs []string) ([]GetEntitiesResponse, error) {
	url := fmt.Sprintf("%s/api/v1/erg/entities/details", u.BaseURL)

	reqPayload := GetEntitiesRequest{IDs: entityIDs}
	body, err := json.Marshal(reqPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := u.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("ERGService returned %d: %s", resp.StatusCode, string(b))
	}

	var result []GetEntitiesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func (u *ERGServiceClient) GetRelationshipsProfile(entitiesPairs [][2]string) ([]GetRelationshipsResponse, error) {
	url := fmt.Sprintf("%s/api/v1/erg/relationships/details", u.BaseURL)

	reqBody := GetRelationshipsRequest{
		Pairs: entitiesPairs,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %v", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to send request to ERG service: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ERG service returned status %d", resp.StatusCode)
	}

	var relationships []GetRelationshipsResponse
	if err := json.NewDecoder(resp.Body).Decode(&relationships); err != nil {
		return nil, fmt.Errorf("failed to decode ERG response: %v", err)
	}

	return relationships, nil
}

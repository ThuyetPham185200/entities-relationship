package ergserviceclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type ERGService struct {
	BaseURL string
	Client  *http.Client
}

func NewERGServiceClient(baseURL string) *ERGService {
	return &ERGService{
		BaseURL: baseURL,
		Client:  &http.Client{},
	}
}

type createUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

type createUserResponse struct {
	UserID string `json:"user_id"`
}

type getUserIDResponse struct {
	UserID string `json:"user_id"`
}

// CreateUserProfile calls ERGService API to create user
func (u *ERGService) CreateUserProfile(username, email string) (string, error) {
	url := fmt.Sprintf("%s/users", u.BaseURL)

	reqBody, err := json.Marshal(&createUserRequest{
		Username: username,
		Email:    email,
	})
	if err != nil {
		log.Printf("[ERGServiceClient] failed to marshal request body (username=%s, email=%s): %v", username, email, err)
		return "", err
	}

	// set timeout = 3s (có thể config)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(reqBody))
	if err != nil {
		log.Printf("[ERGServiceClient] failed to create request: %v", err)
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	log.Printf("[ERGServiceClient] sending CreateUserProfile request to %s with username=%s, email=%s", url, username, email)
	resp, err := u.Client.Do(req)
	if err != nil {
		// check if timeout
		if ctx.Err() == context.DeadlineExceeded {
			log.Printf("[ERGServiceClient] request timeout to %s", url)
		} else {
			log.Printf("[ERGServiceClient] error calling ERGService: %v", err)
		}
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("failed to create user, status: %d", resp.StatusCode)
	}

	var res createUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		log.Printf("[ERGServiceClient] failed to decode response: %v", err)
		return "", err
	}

	log.Printf("[ERGServiceClient] successfully created user with ID=%s", res.UserID)
	return res.UserID, nil
}

// CheckUserExists calls ERGService API to check if a username/email already exists
func (u *ERGService) CheckUserExists(username, email string) (bool, bool, error) {
	url := fmt.Sprintf("%s/users/exists?username=%s&email=%s", u.BaseURL, username, email)

	resp, err := u.Client.Get(url)
	if err != nil {
		return false, false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, false, fmt.Errorf("[ERGServiceClient] failed to check user exists, status: %d", resp.StatusCode)
	}

	var res struct {
		ExistsUsername bool `json:"exists_username"`
		ExistsEmail    bool `json:"exists_email"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return false, false, err
	}

	return res.ExistsUsername, res.ExistsEmail, nil
}

func (u *ERGService) GetUserIdByName(username string) (string, error) {
	url := fmt.Sprintf("%s/users/by-username/%s", u.BaseURL, username)
	fmt.Printf("%s - %s\n", username, url)

	resp, err := u.Client.Get(url)
	if err != nil {
		return "", fmt.Errorf("[ERGServiceClient] failed to call user service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", fmt.Errorf("[ERGServiceClient] user not found")
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("[ERGServiceClient] user service returned status %d", resp.StatusCode)
	}

	var result getUserIDResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("[ERGServiceClient] failed to decode response: %w", err)
	}

	return result.UserID, nil
}

func (u *ERGService) DeleteUserProfile(userID string) error {
	url := fmt.Sprintf("%s/users/%s", u.BaseURL, userID)

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("[ERGServiceClient] failed to build delete request: %w", err)
	}

	resp, err := u.Client.Do(req)
	if err != nil {
		return fmt.Errorf("[ERGServiceClient] failed to delete user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("[ERGServiceClient] unexpected status when deleting user: %d", resp.StatusCode)
	}
	return nil
}

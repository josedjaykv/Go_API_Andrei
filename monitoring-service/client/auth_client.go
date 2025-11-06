package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// UserResponse representa la respuesta de Auth Service al pedir un usuario
type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

// HTTPClient es una interfaz para facilitar testing
var HTTPClient = &http.Client{
	Timeout: 10 * time.Second,
}

// GetUserByID obtiene un usuario por ID desde Auth Service
func GetUserByID(authServiceURL string, userID uint) (*UserResponse, error) {
	url := fmt.Sprintf("%s/internal/users/%d", authServiceURL, userID)

	resp, err := HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call auth service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user not found")
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("auth service returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		User UserResponse `json:"user"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result.User, nil
}

// GetUsersByIDs obtiene múltiples usuarios por sus IDs desde Auth Service
func GetUsersByIDs(authServiceURL string, userIDs []uint) ([]UserResponse, error) {
	url := fmt.Sprintf("%s/internal/users/batch", authServiceURL)

	requestBody := map[string][]uint{
		"ids": userIDs,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := HTTPClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to call auth service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("auth service returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Users []UserResponse `json:"users"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Users, nil
}

// GetUsersByRole obtiene usuarios filtrados por rol desde Auth Service
func GetUsersByRole(authServiceURL string, role string) ([]UserResponse, error) {
	url := fmt.Sprintf("%s/internal/users/by-role?role=%s", authServiceURL, role)

	resp, err := HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call auth service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("auth service returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Users []UserResponse `json:"users"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Users, nil
}

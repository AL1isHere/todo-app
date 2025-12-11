package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"ms-auth/internal/model"
	"net/http"
)

type UserClient struct {
	baseURL       string
	internalToken string
	httpClient    *http.Client
}

func NewUserClient(baseURL, internalToken string) *UserClient {
	return &UserClient{
		baseURL:       baseURL,
		internalToken: internalToken,
		httpClient:    &http.Client{},
	}
}

func (c *UserClient) CreateUser(req *model.CreateUserRequest) (interface{}, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", c.baseURL+"/internal/users", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Internal-Token", c.internalToken)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		
		// Try to parse error response to extract clean error message
		var errorResp map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &errorResp); err == nil {
			// If we have a clean error message, return it
			if errMsg, ok := errorResp["error"].(string); ok {
				return nil, fmt.Errorf("%s", errMsg)
			}
			// If we have a message field, use that
			if msg, ok := errorResp["message"].(string); ok {
				return nil, fmt.Errorf("%s", msg)
			}
		}
		
		// Fallback to raw body if parsing fails
		return nil, fmt.Errorf("failed to create user: %s", string(bodyBytes))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result["data"], nil
}

func (c *UserClient) ValidateUser(req *model.ValidateUserRequest) (*model.ValidateUserResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", c.baseURL+"/internal/users/validate", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Internal-Token", c.internalToken)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		
		// Try to parse error response to extract clean error message
		var errorResp map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &errorResp); err == nil {
			// If we have a clean error message, return it
			if errMsg, ok := errorResp["error"].(string); ok {
				return nil, fmt.Errorf("%s", errMsg)
			}
			// If we have a message field, use that
			if msg, ok := errorResp["message"].(string); ok {
				return nil, fmt.Errorf("%s", msg)
			}
		}
		
		// Fallback to raw body if parsing fails
		return nil, fmt.Errorf("failed to validate user: %s", string(bodyBytes))
	}

	var result model.ValidateUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

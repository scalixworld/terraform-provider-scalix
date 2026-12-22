package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ScalixClient struct {
	BaseURL    string
	Token      string
	ProjectID  string
	HTTPClient *http.Client
}

func New(baseURL, token string) *ScalixClient {
	return &ScalixClient{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *ScalixClient) WithProjectID(projectID string) *ScalixClient {
	c.ProjectID = projectID
	return c
}

type ApiError struct {
	StatusCode int
	Message    string
}

func (e *ApiError) Error() string {
	return fmt.Sprintf("scalix api error (status %d): %s", e.StatusCode, e.Message)
}

func (c *ScalixClient) do(method, path string, body any) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.Token)
	if c.ProjectID != "" {
		req.Header.Set("X-Scalix-Project", c.ProjectID)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, &ApiError{StatusCode: resp.StatusCode, Message: string(data)}
	}

	return data, nil
}

func (c *ScalixClient) Get(path string) ([]byte, error) {
	return c.do(http.MethodGet, path, nil)
}

func (c *ScalixClient) Post(path string, body any) ([]byte, error) {
	return c.do(http.MethodPost, path, body)
}

func (c *ScalixClient) Put(path string, body any) ([]byte, error) {
	return c.do(http.MethodPut, path, body)
}

func (c *ScalixClient) Patch(path string, body any) ([]byte, error) {
	return c.do(http.MethodPatch, path, body)
}

func (c *ScalixClient) Delete(path string) ([]byte, error) {
	return c.do(http.MethodDelete, path, nil)
}

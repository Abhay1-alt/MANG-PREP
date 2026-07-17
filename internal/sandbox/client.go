// Package sandbox provides a client for communicating with the sandbox worker.
package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ExecutionRequest is sent to the sandbox worker.
type ExecutionRequest struct {
	Language      string `json:"language"`
	Code          string `json:"code"`
	Stdin         string `json:"stdin"`
	TimeoutMS     int    `json:"timeout_ms"`
	MemoryLimitMB int    `json:"memory_limit_mb"`
}

// ExecutionResult is returned by the sandbox worker.
type ExecutionResult struct {
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	ExitCode  int    `json:"exit_code"`
	RuntimeMS int    `json:"runtime_ms"`
	MemoryKB  int    `json:"memory_kb"`
	Error     string `json:"error,omitempty"`
}

// Client communicates with the sandbox worker service.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new sandbox client.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Execute sends code to the sandbox worker for execution.
func (c *Client) Execute(ctx context.Context, req *ExecutionRequest) (*ExecutionResult, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/execute", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sandbox error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result ExecutionResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}

	return &result, nil
}

// HealthCheck checks if the sandbox worker is running.
func (c *Client) HealthCheck(ctx context.Context) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sandbox worker unhealthy: status %d", resp.StatusCode)
	}
	return nil
}

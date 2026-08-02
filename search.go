package kipsdk

import (
	"context"
	"fmt"
)

// Search performs a search query.
func (c *Client) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	var resp SearchResponse
	if err := c.do(ctx, "POST", "/v1/search", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Retrieve retrieves context for a query.
func (c *Client) Retrieve(ctx context.Context, req RetrieveRequest) (*RetrieveResponse, error) {
	var resp RetrieveResponse
	if err := c.do(ctx, "POST", "/v1/retrieve", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Health checks the platform health.
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	var resp HealthResponse
	if err := c.do(ctx, "GET", "/health", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SearchRequest represents a search request.
type SearchRequest struct {
	Query    string         `json:"query"`
	TopK     int            `json:"top_k"`
	Filters  map[string]any `json:"filters,omitempty"`
	TenantID string         `json:"tenant_id,omitempty"`
}

// SearchResponse represents a search response.
type SearchResponse struct {
	Query   string         `json:"query"`
	Results []SearchResult `json:"results"`
	Total   int            `json:"total"`
	Metrics map[string]any `json:"metrics"`
}

// SearchResult represents a single search result.
type SearchResult struct {
	ID       string            `json:"id"`
	Score    float64           `json:"score"`
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// RetrieveRequest represents a retrieve request.
type RetrieveRequest struct {
	Query     string `json:"query"`
	MaxTokens int    `json:"max_tokens"`
	TenantID  string `json:"tenant_id,omitempty"`
}

// RetrieveResponse represents a retrieve response.
type RetrieveResponse struct {
	Query   string         `json:"query"`
	Context string         `json:"context"`
	Sources []string       `json:"sources"`
	Metrics map[string]any `json:"metrics"`
}

// HealthResponse represents a health response.
type HealthResponse struct {
	Status     string                     `json:"status"`
	Components map[string]ComponentHealth `json:"components"`
	Timestamp  string                     `json:"timestamp"`
}

// ComponentHealth represents component health.
type ComponentHealth struct {
	Status  string            `json:"status"`
	Details map[string]string `json:"details,omitempty"`
	Error   string            `json:"error,omitempty"`
}

// Error represents an API error.
type Error struct {
	Code    string
	Message string
	Details map[string]string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

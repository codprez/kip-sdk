package kipsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Config holds client configuration.
type Config struct {
	BaseURL   string
	AuthToken string
	Timeout   time.Duration
	UserAgent string
}

// Client is the Knowledge Platform API client.
type Client struct {
	config     Config
	httpClient *http.Client
}

// NewClient creates a new API client.
func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:8080"
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = "kip-go-sdk/v1"
	}
	if cfg.AuthToken == "" {
		cfg.AuthToken = os.Getenv("KIP_API_KEY")
	}

	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// Documents is the documents service.
type Documents struct {
	client *Client
}

// NewDocuments creates the documents service.
func NewDocuments(client *Client) *Documents {
	return &Documents{client: client}
}

// CreateRequest is the request to create a document.
type CreateRequest struct {
	TenantID string            `json:"tenant_id"`
	Title    string            `json:"title"`
	Content  []byte            `json:"content,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// CreateResponse is the response from creating a document.
type CreateResponse struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	Title     string            `json:"title"`
	Status    string            `json:"status"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// ListResponse is the response from listing documents.
type ListResponse struct {
	Documents []CreateResponse `json:"documents"`
	Total     int              `json:"total"`
}

// Create creates a new document.
func (d *Documents) Create(ctx context.Context, req CreateRequest) (*CreateResponse, error) {
	var resp CreateResponse
	if err := d.client.do(ctx, "POST", "/v1/documents", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a document by ID.
func (d *Documents) Get(ctx context.Context, tenantID, documentID string) (*CreateResponse, error) {
	var resp CreateResponse
	path := fmt.Sprintf("/v1/documents/%s?tenant_id=%s", documentID, tenantID)
	if err := d.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// List retrieves documents for a tenant.
func (d *Documents) List(ctx context.Context, tenantID string, page, pageSize int) (*ListResponse, error) {
	var resp ListResponse
	path := fmt.Sprintf("/v1/documents?tenant_id=%s&page=%d&page_size=%d", tenantID, page, pageSize)
	if err := d.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Delete deletes a document by ID.
func (d *Documents) Delete(ctx context.Context, tenantID, documentID string) error {
	path := fmt.Sprintf("/v1/documents/%s?tenant_id=%s", documentID, tenantID)
	return d.client.do(ctx, "DELETE", path, nil, nil)
}

// APIKeys is the API keys service.
type APIKeys struct {
	client *Client
}

// NewAPIKeys creates the API keys service.
func NewAPIKeys(client *Client) *APIKeys {
	return &APIKeys{client: client}
}

// CreateRequest is the request to create an API key.
type CreateAPIKeyRequest struct {
	TenantID    string   `json:"tenant_id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

// CreateResponse is the response from creating an API key.
type CreateAPIKeyResponse struct {
	ID          string   `json:"id"`
	Key         string   `json:"key"`
	KeyPrefix   string   `json:"key_prefix"`
	TenantID    string   `json:"tenant_id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	CreatedAt   string   `json:"created_at"`
}

// APIKeyRecord represents a stored API key (without the raw key value).
type APIKeyRecord struct {
	ID          string   `json:"id"`
	KeyPrefix   string   `json:"key_prefix"`
	TenantID    string   `json:"tenant_id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions,omitempty"`
	CreatedAt   string   `json:"created_at"`
	LastUsedAt  string   `json:"last_used_at,omitempty"`
	ExpiresAt   string   `json:"expires_at,omitempty"`
	Revoked     bool     `json:"revoked"`
}

// ListResponse is the response from listing API keys.
type ListAPIKeysResponse struct {
	Keys []APIKeyRecord `json:"keys"`
}

// Create creates a new API key.
func (a *APIKeys) Create(ctx context.Context, req CreateAPIKeyRequest) (*CreateAPIKeyResponse, error) {
	var resp CreateAPIKeyResponse
	if err := a.client.do(ctx, "POST", "/v1/api-keys", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// List retrieves API keys for a tenant.
func (a *APIKeys) List(ctx context.Context, tenantID string) (*ListAPIKeysResponse, error) {
	var resp ListAPIKeysResponse
	path := fmt.Sprintf("/v1/api-keys?tenant_id=%s", tenantID)
	if err := a.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// IngestRequest is the request to ingest content.
type IngestRequest struct {
	TenantID string            `json:"tenant_id"`
	Source   string            `json:"source"`
	URI      string            `json:"uri,omitempty"`
	Content  []byte            `json:"content,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
	Async    bool              `json:"async,omitempty"`
}

// IngestResponse is the response from an ingest request.
type IngestResponse struct {
	RunID   string `json:"run_id"`
	AssetID string `json:"asset_id"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// Ingest ingests content into the knowledge platform.
func (c *Client) Ingest(ctx context.Context, req IngestRequest) (*IngestResponse, error) {
	var resp IngestResponse
	if err := c.do(ctx, "POST", "/v1/ingest", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Documents returns the documents service.
func (c *Client) Documents() *Documents {
	return NewDocuments(c)
}

// APIKeys returns the API keys service.
func (c *Client) APIKeys() *APIKeys {
	return NewAPIKeys(c)
}

// do performs an HTTP request.
func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.config.BaseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.config.UserAgent)
	if c.config.AuthToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.AuthToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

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
		cfg.UserAgent = "kip-go-sdk/v1.0.1"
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

// DocumentResponse is the response for a single document.
type DocumentResponse struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	Title        string            `json:"title"`
	Name         string            `json:"name,omitempty"`
	Status       string            `json:"status"`
	ContentType  string            `json:"content_type,omitempty"`
	FileSize     int64             `json:"file_size,omitempty"`
	TotalTokens  int               `json:"total_tokens,omitempty"`
	ChunkCount   int               `json:"chunk_count,omitempty"`
	StorageURL   string            `json:"storage_url,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// DocumentListResponse is the response from listing documents.
type DocumentListResponse struct {
	Documents []DocumentResponse `json:"documents"`
	Total     int                `json:"total"`
	Page      int                `json:"page"`
	PageSize  int                `json:"page_size"`
}

// Create creates a new document.
func (d *Documents) Create(ctx context.Context, req CreateRequest) (*DocumentResponse, error) {
	var resp DocumentResponse
	if err := d.client.do(ctx, "POST", "/v1/documents", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a document by ID.
func (d *Documents) Get(ctx context.Context, tenantID, documentID string) (*DocumentResponse, error) {
	var resp DocumentResponse
	path := fmt.Sprintf("/v1/documents/%s?tenant_id=%s", documentID, tenantID)
	if err := d.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// List retrieves documents for a tenant.
func (d *Documents) List(ctx context.Context, tenantID string, page, pageSize int) (*DocumentListResponse, error) {
	var resp DocumentListResponse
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

// UpdateRequest is the request to update a document.
type UpdateRequest struct {
	Title    string            `json:"title,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// UpdateResponse is the response from updating a document.
type UpdateResponse struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	Title        string            `json:"title"`
	Name         string            `json:"name,omitempty"`
	Status       string            `json:"status"`
	ContentType  string            `json:"content_type,omitempty"`
	FileSize     int64             `json:"file_size,omitempty"`
	TotalTokens  int               `json:"total_tokens,omitempty"`
	ChunkCount   int               `json:"chunk_count,omitempty"`
	StorageURL   string            `json:"storage_url,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// UpdateContentRequest is the request to update document content.
type UpdateContentRequest struct {
	Content []byte `json:"content"`
}

// UpdateContentResponse is the response from updating document content.
type UpdateContentResponse struct {
	ID          string `json:"id"`
	ChunksCount int    `json:"chunks_count"`
	TotalTokens int    `json:"total_tokens"`
}

// Chunk represents a document chunk.
type Chunk struct {
	ID         string            `json:"id"`
	DocumentID string            `json:"document_id"`
	ChunkNumber int              `json:"chunk_number"`
	Content    string            `json:"content"`
	TokenCount int               `json:"token_count"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// ChunksResponse is the response from getting document chunks.
type ChunksResponse struct {
	DocumentID string    `json:"document_id"`
	Chunks     []Chunk   `json:"chunks"`
	Count      int       `json:"count"`
}

// Update updates a document.
func (d *Documents) Update(ctx context.Context, tenantID, documentID string, req UpdateRequest) (*UpdateResponse, error) {
	var resp UpdateResponse
	path := fmt.Sprintf("/v1/documents/%s?tenant_id=%s", documentID, tenantID)
	if err := d.client.do(ctx, "PUT", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateContent updates document content.
func (d *Documents) UpdateContent(ctx context.Context, tenantID, documentID string, req UpdateContentRequest) (*UpdateContentResponse, error) {
	var resp UpdateContentResponse
	path := fmt.Sprintf("/v1/documents/%s/content?tenant_id=%s", documentID, tenantID)
	if err := d.client.do(ctx, "PUT", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetChunks retrieves chunks for a document.
func (d *Documents) GetChunks(ctx context.Context, tenantID, documentID string) (*ChunksResponse, error) {
	var resp ChunksResponse
	path := fmt.Sprintf("/v1/documents/%s/chunks?tenant_id=%s", documentID, tenantID)
	if err := d.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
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

// Tenants is the tenants service.
type Tenants struct {
	client *Client
}

// NewTenants creates the tenants service.
func NewTenants(client *Client) *Tenants {
	return &Tenants{client: client}
}

// OnboardRequest is the request to onboard a new tenant.
type OnboardRequest struct {
	Name      string            `json:"name"`
	Slug      string            `json:"slug"`
	Config    map[string]any    `json:"config,omitempty"`
	Isolation *IsolationContext `json:"isolation,omitempty"`
	Billing   *BillingContext   `json:"billing,omitempty"`
}

// OnboardResponse is the response from onboarding a tenant.
type OnboardResponse struct {
	Tenant TenantResponse `json:"tenant"`
}

// TenantResponse represents a tenant.
type TenantResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Slug      string            `json:"slug"`
	Config    map[string]any    `json:"config,omitempty"`
	Quotas    QuotaSet          `json:"quotas,omitempty"`
	Billing   BillingContext    `json:"billing,omitempty"`
	Isolation IsolationContext  `json:"isolation,omitempty"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at,omitempty"`
}

// QuotaSet represents per-tenant quotas.
type QuotaSet struct {
	MaxDocuments     int64   `json:"max_documents,omitempty"`
	MaxChunks        int64   `json:"max_chunks,omitempty"`
	MaxEmbeddings    int64   `json:"max_embeddings,omitempty"`
	MaxStorageBytes  int64   `json:"max_storage_bytes,omitempty"`
	MaxEmbeddingCost float64 `json:"max_embedding_cost_usd,omitempty"`
}

// BillingContext represents billing configuration.
type BillingContext struct {
	Currency          string  `json:"currency,omitempty"`
	BudgetUSD         float64 `json:"budget_usd,omitempty"`
	SpentUSD          float64 `json:"spent_usd,omitempty"`
	OverBudgetPolicy  string  `json:"over_budget_policy,omitempty"`
	AttributionWindow string  `json:"attribution_window,omitempty"`
}

// IsolationContext represents tenant isolation configuration.
type IsolationContext struct {
	PartitionKey   string            `json:"partition_key,omitempty"`
	Shard          string            `json:"shard,omitempty"`
	Tags           map[string]string `json:"tags,omitempty"`
	IsSystemTenant bool              `json:"is_system_tenant,omitempty"`
}

// Onboard creates a new tenant with default quotas applied.
func (t *Tenants) Onboard(ctx context.Context, req OnboardRequest) (*OnboardResponse, error) {
	var resp OnboardResponse
	if err := t.client.do(ctx, "POST", "/v1/tenants/onboard", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// List retrieves all tenants.
func (t *Tenants) List(ctx context.Context, page, pageSize int) ([]TenantResponse, error) {
	var resp struct {
		Tenants  []TenantResponse `json:"tenants"`
		Total    int              `json:"total"`
		Page     int              `json:"page"`
		PageSize int              `json:"page_size"`
	}
	path := fmt.Sprintf("/v1/tenants?page=%d&page_size=%d", page, pageSize)
	if err := t.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Tenants, nil
}

// Get retrieves a tenant by ID.
func (t *Tenants) Get(ctx context.Context, tenantID string) (*TenantResponse, error) {
	var resp TenantResponse
	path := fmt.Sprintf("/v1/tenants/%s", tenantID)
	if err := t.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Landlord is the platform management service.
type Landlord struct {
	client *Client
}

// NewLandlord creates the landlord service.
func NewLandlord(client *Client) *Landlord {
	return &Landlord{client: client}
}

// LandlordHealthResponse is the platform health overview for landlord.
type LandlordHealthResponse struct {
	Status      string            `json:"status"`
	Version     string            `json:"version"`
	Started     bool              `json:"started"`
	Ready       bool              `json:"ready"`
	Components  map[string]any    `json:"components"`
	TotalIssues int               `json:"total_issues"`
	CheckedAt   string            `json:"checked_at"`
}

// PlatformInfoResponse is the platform configuration info.
type PlatformInfoResponse struct {
	Server       ServerInfo        `json:"server"`
	Database     DatabaseInfo      `json:"database"`
	ObjectStorage StorageInfo      `json:"object_storage"`
	MessageBus   MessageBusInfo    `json:"message_bus"`
	TenantDefaults TenantDefaultsInfo `json:"tenant_defaults"`
	FeatureFlags FeatureFlagsInfo  `json:"feature_flags"`
	Workers      int               `json:"workers"`
}

type ServerInfo struct {
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

type DatabaseInfo struct {
	Driver string `json:"driver"`
	DSN    string `json:"dsn"`
}

type StorageInfo struct {
	Driver string `json:"driver"`
	Bucket string `json:"bucket"`
	Region string `json:"region"`
}

type MessageBusInfo struct {
	Driver    string   `json:"driver"`
	Addresses []string `json:"addresses"`
}

type TenantDefaultsInfo struct {
	DefaultQuotas    QuotaSet `json:"default_quotas"`
	IsolationStrategy string   `json:"isolation_strategy"`
}

type FeatureFlagsInfo struct {
	TenantPartitioning    bool `json:"tenant_partitioning"`
	ParallelEmbedding     bool `json:"parallel_embedding"`
	ContentAddressedCache bool `json:"content_addressed_cache"`
}

// Health returns the platform health overview.
func (l *Landlord) Health(ctx context.Context) (*LandlordHealthResponse, error) {
	var resp LandlordHealthResponse
	if err := l.client.do(ctx, "GET", "/v1/landlord/health", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Info returns the platform configuration info.
func (l *Landlord) Info(ctx context.Context) (*PlatformInfoResponse, error) {
	var resp PlatformInfoResponse
	if err := l.client.do(ctx, "GET", "/v1/landlord/info", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Tenants returns the tenants service.
func (c *Client) Tenants() *Tenants {
	return NewTenants(c)
}

// Landlord returns the landlord service.
func (c *Client) Landlord() *Landlord {
	return NewLandlord(c)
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

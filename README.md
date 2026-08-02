# KIP SDK

Official Go SDK for the Knowledge Infrastructure Platform (KIP).

## Overview

KIP SDK provides a Go client library for interacting with the Knowledge Infrastructure Platform. This SDK enables Go applications to ingest documents, manage knowledge, and perform semantic search and retrieval.

## Installation

```bash
go get github.com/codprez/kip-sdk
```

## Usage

```go
import kipsdk "github.com/codprez/kip-sdk"

client := kipsdk.NewClient(kipsdk.Config{
    BaseURL:   "http://localhost:8080",
    AuthToken: "your-api-key",
})

// Create a document
doc, err := client.Documents().Create(ctx, kipsdk.CreateRequest{
    TenantID: "tenant-123",
    Title:    "My Document",
    Content:  []byte("Document content"),
    Metadata: map[string]string{"author": "john"},
})

// Search documents
results, err := client.Documents().List(ctx, "tenant-123", 1, 10)

// Ingest content
result, err := client.Ingest(ctx, kipsdk.IngestRequest{
    TenantID: "tenant-123",
    Source:   "web",
    URI:      "https://example.com/document",
})

// Semantic search
searchResp, err := client.Search(ctx, kipsdk.SearchRequest{
    Query:    "knowledge management",
    TopK:     5,
    TenantID: "tenant-123",
})

// Retrieval with context
retrieveResp, err := client.Retrieve(ctx, kipsdk.RetrieveRequest{
    Query:     "knowledge platform architecture",
    MaxTokens: 256,
    TenantID:  "tenant-123",
})
```

## Features

- Document management (create, get, list, delete)
- API key management
- Content ingestion from various sources
- Semantic search
- Context-aware retrieval
- Health checks
- Configurable HTTP client with timeout and authentication

## Configuration

The SDK client accepts the following configuration options:

```go
type Config struct {
    BaseURL   string        // KIP API base URL (default: http://localhost:8080)
    AuthToken string        // API authentication token (or set KIP_API_KEY env var)
    Timeout   time.Duration // HTTP request timeout (default: 30s)
    UserAgent string        // Custom user agent (default: kip-go-sdk/v1)
}
```

## Documentation

For full API documentation, see the [KIP Platform documentation](https://github.com/codprez/kip-platform).

## License

MIT License - see LICENSE file for details.

## Support

For issues and questions, please use the [GitHub Issues](https://github.com/codprez/kip-sdk/issues) page.

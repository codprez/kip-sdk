# KIP SDK

Official SDKs for the Knowledge Infrastructure Platform (KIP).

## Overview

KIP SDK provides client libraries for interacting with the Knowledge Infrastructure Platform. This repository contains SDKs for multiple programming languages.

## Available SDKs

- **Go**: `github.com/codprez/kip-sdk/go`
- **Python**: Coming soon
- **TypeScript**: Coming soon
- **Laravel**: Coming soon

## Go SDK

### Installation

```bash
go get github.com/codprez/kip-sdk/go
```

### Usage

```go
import kip_sdk "github.com/codprez/kip-sdk/go"

client := kip_sdk.NewClient(kip_sdk.Config{
    BaseURL:   "http://localhost:8080",
    AuthToken: "your-api-key",
})

// Create a document
doc, err := client.Documents().Create(ctx, kip_sdk.CreateRequest{
    TenantID: "tenant-123",
    Title:    "My Document",
    Content:  []byte("Document content"),
    Metadata: map[string]string{"author": "john"},
})

// Search documents
results, err := client.Documents().List(ctx, "tenant-123", 1, 10)

// Ingest content
result, err := client.Ingest(ctx, kip_sdk.IngestRequest{
    TenantID: "tenant-123",
    Source:   "web",
    URI:      "https://example.com/document",
})
```

### Features

- Document management (create, get, list, delete)
- API key management
- Content ingestion
- Search and retrieval
- Configurable HTTP client with timeout and authentication

## Documentation

For full API documentation, see the [KIP Platform documentation](https://github.com/codprez/kip-platform).

## License

MIT License - see LICENSE file for details.

## Support

For issues and questions, please use the [GitHub Issues](https://github.com/codprez/kip-sdk/issues) page.

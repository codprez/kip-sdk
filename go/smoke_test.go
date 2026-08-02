package sdk_test

import (
	"context"
	"testing"
	"time"

	"github.com/codprez/kip-platform/sdk/go"
)

func TestSmokeAgainstDeployed(t *testing.T) {
	c := sdk.NewClient(sdk.Config{
		BaseURL:   "https://knowledge.codprez.com",
		Timeout:   15 * time.Second,
		AuthToken: "kp_dev_bootstrap_key_for_codprez_integration",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	health, err := c.Health(ctx)
	if err != nil {
		t.Fatalf("health: %v", err)
	}
	if health.Status != "healthy" {
		t.Fatalf("expected healthy, got %s", health.Status)
	}

	searchResp, err := c.Search(ctx, sdk.SearchRequest{
		Query:    "knowledge",
		TopK:     5,
		TenantID: "system",
	})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if searchResp.Total == 0 {
		t.Fatalf("expected search results, got 0")
	}

	retrieveResp, err := c.Retrieve(ctx, sdk.RetrieveRequest{
		Query:     "knowledge platform",
		MaxTokens: 256,
		TenantID:  "system",
	})
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if len(retrieveResp.Sources) == 0 {
		t.Fatalf("expected sources, got none")
	}
}

package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestStorageBucketResourceMetadata(t *testing.T) {
	r := NewStorageBucketResource()
	req := resource.MetadataRequest{ProviderTypeName: "scalix"}
	resp := &resource.MetadataResponse{}
	r.Metadata(context.Background(), req, resp)

	if resp.TypeName != "scalix_storage_bucket" {
		t.Fatalf("expected scalix_storage_bucket, got %s", resp.TypeName)
	}
}

func TestStorageBucketResourceSchema(t *testing.T) {
	r := NewStorageBucketResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	expected := []string{"name", "public", "created_at"}
	for _, attr := range expected {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Fatalf("expected attribute %s in schema", attr)
		}
	}
	if len(resp.Schema.Attributes) != len(expected) {
		t.Fatalf("expected %d attributes, got %d", len(expected), len(resp.Schema.Attributes))
	}
}

func TestStorageBucketResourceSchemaDescription(t *testing.T) {
	r := NewStorageBucketResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	if resp.Schema.Description == "" {
		t.Fatal("expected non-empty schema description")
	}
}

func TestStorageBucketResourceConfigureNilProvider(t *testing.T) {
	r := &StorageBucketResource{}
	req := resource.ConfigureRequest{ProviderData: nil}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatal("expected no error with nil provider data")
	}
}

func TestStorageBucketResourceConfigureWrongType(t *testing.T) {
	r := &StorageBucketResource{}
	req := resource.ConfigureRequest{ProviderData: []string{"bad"}}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error with wrong provider data type")
	}
}

func TestStorageBucketResourceInterface(t *testing.T) {
	var _ resource.Resource = NewStorageBucketResource()
}

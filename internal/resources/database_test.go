package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestDatabaseResourceMetadata(t *testing.T) {
	r := NewDatabaseResource()
	req := resource.MetadataRequest{ProviderTypeName: "scalix"}
	resp := &resource.MetadataResponse{}
	r.Metadata(context.Background(), req, resp)

	if resp.TypeName != "scalix_database" {
		t.Fatalf("expected scalix_database, got %s", resp.TypeName)
	}
}

func TestDatabaseResourceSchema(t *testing.T) {
	r := NewDatabaseResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	expected := []string{"id", "name", "pg_version", "isolation", "pg_database", "tenant_id", "connection_string", "status", "created_at"}
	for _, attr := range expected {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Fatalf("expected attribute %s in schema", attr)
		}
	}
	if len(resp.Schema.Attributes) != len(expected) {
		t.Fatalf("expected %d attributes, got %d", len(expected), len(resp.Schema.Attributes))
	}
}

func TestDatabaseResourceSchemaSensitiveConnectionString(t *testing.T) {
	r := NewDatabaseResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	if !resp.Schema.Attributes["connection_string"].IsSensitive() {
		t.Fatal("expected connection_string to be sensitive")
	}
}

func TestDatabaseResourceSchemaDescription(t *testing.T) {
	r := NewDatabaseResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	if resp.Schema.Description == "" {
		t.Fatal("expected non-empty schema description")
	}
}

func TestDatabaseResourceConfigureNilProvider(t *testing.T) {
	r := &DatabaseResource{}
	req := resource.ConfigureRequest{ProviderData: nil}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatal("expected no error with nil provider data")
	}
}

func TestDatabaseResourceConfigureWrongType(t *testing.T) {
	r := &DatabaseResource{}
	req := resource.ConfigureRequest{ProviderData: []string{"bad"}}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error with wrong provider data type")
	}
}

func TestDatabaseResourceInterface(t *testing.T) {
	var _ resource.Resource = NewDatabaseResource()
	var _ resource.ResourceWithImportState = &DatabaseResource{}
}

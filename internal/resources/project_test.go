package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestProjectResourceMetadata(t *testing.T) {
	r := NewProjectResource()
	req := resource.MetadataRequest{ProviderTypeName: "scalix"}
	resp := &resource.MetadataResponse{}
	r.Metadata(context.Background(), req, resp)

	if resp.TypeName != "scalix_project" {
		t.Fatalf("expected scalix_project, got %s", resp.TypeName)
	}
}

func TestProjectResourceSchema(t *testing.T) {
	r := NewProjectResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	expected := []string{"org_id", "id", "name", "slug"}
	for _, attr := range expected {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Fatalf("expected attribute %s in schema", attr)
		}
	}
	if len(resp.Schema.Attributes) != len(expected) {
		t.Fatalf("expected %d attributes, got %d", len(expected), len(resp.Schema.Attributes))
	}
}

func TestProjectResourceSchemaDescription(t *testing.T) {
	r := NewProjectResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	if resp.Schema.Description == "" {
		t.Fatal("expected non-empty schema description")
	}
}

func TestProjectResourceConfigureNilProvider(t *testing.T) {
	r := &ProjectResource{}
	req := resource.ConfigureRequest{ProviderData: nil}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatal("expected no error with nil provider data")
	}
	if r.client != nil {
		t.Fatal("expected nil client when provider data is nil")
	}
}

func TestProjectResourceConfigureWrongType(t *testing.T) {
	r := &ProjectResource{}
	req := resource.ConfigureRequest{ProviderData: "wrong-type"}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error with wrong provider data type")
	}
}

func TestProjectResourceInterface(t *testing.T) {
	var _ resource.Resource = NewProjectResource()
}

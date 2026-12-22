package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestFunctionResourceMetadata(t *testing.T) {
	r := NewFunctionResource()
	req := resource.MetadataRequest{ProviderTypeName: "scalix"}
	resp := &resource.MetadataResponse{}
	r.Metadata(context.Background(), req, resp)

	if resp.TypeName != "scalix_function" {
		t.Fatalf("expected scalix_function, got %s", resp.TypeName)
	}
}

func TestFunctionResourceSchema(t *testing.T) {
	r := NewFunctionResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	expected := []string{"id", "name", "image", "status", "url"}
	for _, attr := range expected {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Fatalf("expected attribute %s in schema", attr)
		}
	}
	if len(resp.Schema.Attributes) != len(expected) {
		t.Fatalf("expected %d attributes, got %d", len(expected), len(resp.Schema.Attributes))
	}
}

func TestFunctionResourceSchemaDescription(t *testing.T) {
	r := NewFunctionResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	if resp.Schema.Description == "" {
		t.Fatal("expected non-empty schema description")
	}
}

func TestFunctionResourceConfigureNilProvider(t *testing.T) {
	r := &FunctionResource{}
	req := resource.ConfigureRequest{ProviderData: nil}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatal("expected no error with nil provider data")
	}
}

func TestFunctionResourceConfigureWrongType(t *testing.T) {
	r := &FunctionResource{}
	req := resource.ConfigureRequest{ProviderData: "bad"}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error with wrong provider data type")
	}
}

func TestFunctionResourceInterface(t *testing.T) {
	var _ resource.Resource = NewFunctionResource()
}

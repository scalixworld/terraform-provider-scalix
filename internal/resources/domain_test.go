package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestDomainResourceMetadata(t *testing.T) {
	r := NewDomainResource()
	req := resource.MetadataRequest{ProviderTypeName: "scalix"}
	resp := &resource.MetadataResponse{}
	r.Metadata(context.Background(), req, resp)

	if resp.TypeName != "scalix_domain" {
		t.Fatalf("expected scalix_domain, got %s", resp.TypeName)
	}
}

func TestDomainResourceSchema(t *testing.T) {
	r := NewDomainResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	expected := []string{"id", "domain", "target", "status", "ssl_status"}
	for _, attr := range expected {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Fatalf("expected attribute %s in schema", attr)
		}
	}
	if len(resp.Schema.Attributes) != len(expected) {
		t.Fatalf("expected %d attributes, got %d", len(expected), len(resp.Schema.Attributes))
	}
}

func TestDomainResourceSchemaDescription(t *testing.T) {
	r := NewDomainResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	if resp.Schema.Description == "" {
		t.Fatal("expected non-empty schema description")
	}
}

func TestDomainResourceConfigureNilProvider(t *testing.T) {
	r := &DomainResource{}
	req := resource.ConfigureRequest{ProviderData: nil}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatal("expected no error with nil provider data")
	}
}

func TestDomainResourceConfigureWrongType(t *testing.T) {
	r := &DomainResource{}
	req := resource.ConfigureRequest{ProviderData: 3.14}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error with wrong provider data type")
	}
}

func TestDomainResourceInterface(t *testing.T) {
	var _ resource.Resource = NewDomainResource()
}

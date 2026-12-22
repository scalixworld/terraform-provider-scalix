package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func TestHealthDataSourceMetadata(t *testing.T) {
	d := NewHealthDataSource()
	req := datasource.MetadataRequest{ProviderTypeName: "scalix"}
	resp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), req, resp)

	if resp.TypeName != "scalix_health" {
		t.Fatalf("expected scalix_health, got %s", resp.TypeName)
	}
}

func TestHealthDataSourceSchema(t *testing.T) {
	d := NewHealthDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)

	expected := []string{"status", "version", "uptime"}
	for _, attr := range expected {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Fatalf("expected attribute %s in schema", attr)
		}
	}
	if len(resp.Schema.Attributes) != len(expected) {
		t.Fatalf("expected %d attributes, got %d", len(expected), len(resp.Schema.Attributes))
	}
}

func TestHealthDataSourceSchemaDescription(t *testing.T) {
	d := NewHealthDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)

	if resp.Schema.Description == "" {
		t.Fatal("expected non-empty schema description")
	}
}

func TestHealthDataSourceConfigureNilProvider(t *testing.T) {
	d := &HealthDataSource{}
	req := datasource.ConfigureRequest{ProviderData: nil}
	resp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatal("expected no error with nil provider data")
	}
}

func TestHealthDataSourceConfigureWrongType(t *testing.T) {
	d := &HealthDataSource{}
	req := datasource.ConfigureRequest{ProviderData: "nope"}
	resp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error with wrong provider data type")
	}
}

func TestHealthDataSourceInterface(t *testing.T) {
	var _ datasource.DataSource = NewHealthDataSource()
}

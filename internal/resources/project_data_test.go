package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func TestProjectDataSourceMetadata(t *testing.T) {
	d := NewProjectDataSource()
	req := datasource.MetadataRequest{ProviderTypeName: "scalix"}
	resp := &datasource.MetadataResponse{}
	d.Metadata(context.Background(), req, resp)

	if resp.TypeName != "scalix_project" {
		t.Fatalf("expected scalix_project, got %s", resp.TypeName)
	}
}

func TestProjectDataSourceSchema(t *testing.T) {
	d := NewProjectDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)

	expected := []string{"org_id", "slug", "id", "name"}
	for _, attr := range expected {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Fatalf("expected attribute %s in schema", attr)
		}
	}
	if len(resp.Schema.Attributes) != len(expected) {
		t.Fatalf("expected %d attributes, got %d", len(expected), len(resp.Schema.Attributes))
	}
}

func TestProjectDataSourceSchemaDescription(t *testing.T) {
	d := NewProjectDataSource()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)

	if resp.Schema.Description == "" {
		t.Fatal("expected non-empty schema description")
	}
}

func TestProjectDataSourceConfigureNilProvider(t *testing.T) {
	d := &ProjectDataSource{}
	req := datasource.ConfigureRequest{ProviderData: nil}
	resp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatal("expected no error with nil provider data")
	}
}

func TestProjectDataSourceConfigureWrongType(t *testing.T) {
	d := &ProjectDataSource{}
	req := datasource.ConfigureRequest{ProviderData: 42}
	resp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error with wrong provider data type")
	}
}

func TestProjectDataSourceInterface(t *testing.T) {
	var _ datasource.DataSource = NewProjectDataSource()
}

package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestCronScheduleResourceMetadata(t *testing.T) {
	r := NewCronScheduleResource()
	req := resource.MetadataRequest{ProviderTypeName: "scalix"}
	resp := &resource.MetadataResponse{}
	r.Metadata(context.Background(), req, resp)

	if resp.TypeName != "scalix_cron_schedule" {
		t.Fatalf("expected scalix_cron_schedule, got %s", resp.TypeName)
	}
}

func TestCronScheduleResourceSchema(t *testing.T) {
	r := NewCronScheduleResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	expected := []string{"id", "name", "expression", "action_type", "action_ref", "status"}
	for _, attr := range expected {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Fatalf("expected attribute %s in schema", attr)
		}
	}
	if len(resp.Schema.Attributes) != len(expected) {
		t.Fatalf("expected %d attributes, got %d", len(expected), len(resp.Schema.Attributes))
	}
}

func TestCronScheduleResourceSchemaDescription(t *testing.T) {
	r := NewCronScheduleResource()
	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)

	if resp.Schema.Description == "" {
		t.Fatal("expected non-empty schema description")
	}
}

func TestCronScheduleResourceConfigureNilProvider(t *testing.T) {
	r := &CronScheduleResource{}
	req := resource.ConfigureRequest{ProviderData: nil}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatal("expected no error with nil provider data")
	}
}

func TestCronScheduleResourceConfigureWrongType(t *testing.T) {
	r := &CronScheduleResource{}
	req := resource.ConfigureRequest{ProviderData: true}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error with wrong provider data type")
	}
}

func TestCronScheduleResourceInterface(t *testing.T) {
	var _ resource.Resource = NewCronScheduleResource()
}

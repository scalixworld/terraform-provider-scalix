package resources

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scalixworld/terraform-provider-scalix/internal/client"
)

var _ datasource.DataSource = &HealthDataSource{}

type HealthDataSource struct {
	client *client.ScalixClient
}

type HealthDataSourceModel struct {
	Status  types.String `tfsdk:"status"`
	Version types.String `tfsdk:"version"`
	Uptime  types.String `tfsdk:"uptime"`
}

func NewHealthDataSource() datasource.DataSource {
	return &HealthDataSource{}
}

func (d *HealthDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_health"
}

func (d *HealthDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads the health status of the Scalix Cloud gateway.",
		Attributes: map[string]schema.Attribute{
			"status": schema.StringAttribute{
				Description: "Gateway health status (healthy, degraded, down).",
				Computed:    true,
			},
			"version": schema.StringAttribute{
				Description: "Gateway version.",
				Computed:    true,
			},
			"uptime": schema.StringAttribute{
				Description: "Gateway uptime.",
				Computed:    true,
			},
		},
	}
}

func (d *HealthDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.ScalixClient)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", "Expected *client.ScalixClient")
		return
	}
	d.client = c
}

func (d *HealthDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	data, err := d.client.Get("/healthz")
	if err != nil {
		resp.Diagnostics.AddError("Failed to read health", err.Error())
		return
	}

	var result struct {
		Status  string `json:"status"`
		Version string `json:"version"`
		Uptime  string `json:"uptime"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	state := HealthDataSourceModel{
		Status:  types.StringValue(result.Status),
		Version: types.StringValue(result.Version),
		Uptime:  types.StringValue(result.Uptime),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

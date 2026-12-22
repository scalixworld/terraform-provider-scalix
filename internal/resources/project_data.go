package resources

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scalixworld/terraform-provider-scalix/internal/client"
)

var _ datasource.DataSource = &ProjectDataSource{}

type ProjectDataSource struct {
	client *client.ScalixClient
}

type ProjectDataSourceModel struct {
	OrgId types.String `tfsdk:"org_id"`
	Slug  types.String `tfsdk:"slug"`
	Id    types.String `tfsdk:"id"`
	Name  types.String `tfsdk:"name"`
}

func NewProjectDataSource() datasource.DataSource {
	return &ProjectDataSource{}
}

func (d *ProjectDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project"
}

func (d *ProjectDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up a Scalix Cloud project by org and slug.",
		Attributes: map[string]schema.Attribute{
			"org_id": schema.StringAttribute{
				Description: "Organization ID.",
				Required:    true,
			},
			"slug": schema.StringAttribute{
				Description: "Project slug to look up.",
				Required:    true,
			},
			"id": schema.StringAttribute{
				Description: "Project ID.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Project name.",
				Computed:    true,
			},
		},
	}
}

func (d *ProjectDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ProjectDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ProjectDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data, err := d.client.Get(fmt.Sprintf("/v1/iam/orgs/%s/projects", config.OrgId.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Failed to list projects", err.Error())
		return
	}

	var projects []struct {
		Id   string `json:"id"`
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := json.Unmarshal(data, &projects); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	slug := config.Slug.ValueString()
	for _, p := range projects {
		if p.Slug == slug {
			config.Id = types.StringValue(p.Id)
			config.Name = types.StringValue(p.Name)
			resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
			return
		}
	}

	resp.Diagnostics.AddError("Project not found", fmt.Sprintf("No project with slug %q in org %s", slug, config.OrgId.ValueString()))
}

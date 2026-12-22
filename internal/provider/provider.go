package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scalixworld/terraform-provider-scalix/internal/client"
	"github.com/scalixworld/terraform-provider-scalix/internal/resources"
)

var _ provider.Provider = &ScalixProvider{}

type ScalixProvider struct {
	version string
}

type ScalixProviderModel struct {
	ApiUrl    types.String `tfsdk:"api_url"`
	Token     types.String `tfsdk:"token"`
	ProjectId types.String `tfsdk:"project_id"`
}

func New() provider.Provider {
	return &ScalixProvider{version: "0.1.0"}
}

func (p *ScalixProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "scalix"
	resp.Version = p.version
}

func (p *ScalixProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Terraform provider for Scalix Cloud — the agent-native cloud platform.",
		Attributes: map[string]schema.Attribute{
			"api_url": schema.StringAttribute{
				Description: "Scalix Cloud API URL. Defaults to https://api.scalix.world. Can also be set with SCALIX_API_URL env var.",
				Optional:    true,
			},
			"token": schema.StringAttribute{
				Description: "Scalix API token (scalix_sk_* or scalix_pat_*). Can also be set with SCALIX_TOKEN env var.",
				Optional:    true,
				Sensitive:   true,
			},
			"project_id": schema.StringAttribute{
				Description: "Default Scalix project ID sent via X-Scalix-Project for org-scoped tokens. Can also be set with SCALIX_PROJECT_ID env var.",
				Optional:    true,
			},
		},
	}
}

func (p *ScalixProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config ScalixProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiUrl := "https://api.scalix.world"
	if !config.ApiUrl.IsNull() && !config.ApiUrl.IsUnknown() {
		apiUrl = config.ApiUrl.ValueString()
	} else if v := os.Getenv("SCALIX_API_URL"); v != "" {
		apiUrl = v
	}

	token := ""
	if !config.Token.IsNull() && !config.Token.IsUnknown() {
		token = config.Token.ValueString()
	} else if v := os.Getenv("SCALIX_TOKEN"); v != "" {
		token = v
	}

	if token == "" {
		resp.Diagnostics.AddError("Missing token", "A Scalix API token must be provided via the 'token' attribute or SCALIX_TOKEN environment variable.")
		return
	}

	projectId := ""
	if !config.ProjectId.IsNull() && !config.ProjectId.IsUnknown() {
		projectId = config.ProjectId.ValueString()
	} else if v := os.Getenv("SCALIX_PROJECT_ID"); v != "" {
		projectId = v
	}

	c := client.New(apiUrl, token).WithProjectID(projectId)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *ScalixProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		resources.NewProjectResource,
		resources.NewDatabaseResource,
		resources.NewFunctionResource,
		resources.NewDomainResource,
		resources.NewStorageBucketResource,
		resources.NewCronScheduleResource,
		resources.NewRunServiceResource,
	}
}

func (p *ScalixProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		resources.NewProjectDataSource,
		resources.NewHealthDataSource,
	}
}

package resources

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scalixworld/terraform-provider-scalix/internal/client"
)

var _ resource.Resource = &RunServiceResource{}
var _ resource.ResourceWithImportState = &RunServiceResource{}

type RunServiceResource struct {
	client *client.ScalixClient
}

type RunServiceResourceModel struct {
	Id           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	ImageRef     types.String `tfsdk:"image_ref"`
	Port         types.Int64  `tfsdk:"port"`
	MinInstances types.Int64  `tfsdk:"min_instances"`
	MaxInstances types.Int64  `tfsdk:"max_instances"`
	Instances    types.Int64  `tfsdk:"instances"`
	Status       types.String `tfsdk:"status"`
}

func NewRunServiceResource() resource.Resource {
	return &RunServiceResource{}
}

func (r *RunServiceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_run_service"
}

func (r *RunServiceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Deploys a container service on Scalix Run.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Service ID (assigned by Scalix).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Service name.",
				Required:    true,
			},
			"image_ref": schema.StringAttribute{
				Description: "Container image reference.",
				Required:    true,
			},
			"port": schema.Int64Attribute{
				Description: "Container port to expose. Defaults to 8080.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(8080),
			},
			"min_instances": schema.Int64Attribute{
				Description: "Minimum number of instances. Defaults to 0 (scale to zero).",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(0),
			},
			"max_instances": schema.Int64Attribute{
				Description: "Maximum number of instances. Defaults to 10.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(10),
			},
			"instances": schema.Int64Attribute{
				Description: "Current number of running instances.",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: "Current service status.",
				Computed:    true,
			},
		},
	}
}

func (r *RunServiceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.ScalixClient)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", "Expected *client.ScalixClient")
		return
	}
	r.client = c
}

func (r *RunServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan RunServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{
		"name":          plan.Name.ValueString(),
		"image_ref":     plan.ImageRef.ValueString(),
		"port":          plan.Port.ValueInt64(),
		"min_instances": plan.MinInstances.ValueInt64(),
		"max_instances": plan.MaxInstances.ValueInt64(),
	}
	data, err := r.client.Post("/v1/run/services", body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to deploy service", err.Error())
		return
	}

	var result runServiceResponse
	if err := json.Unmarshal(data, &result); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	plan.Id = types.StringValue(result.Id)
	plan.Status = types.StringValue(result.Status)
	plan.Instances = types.Int64Value(result.Instances)
	plan.Port = types.Int64Value(result.Port)
	plan.MinInstances = types.Int64Value(result.MinInstances)
	plan.MaxInstances = types.Int64Value(result.MaxInstances)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RunServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state RunServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data, err := r.client.Get(fmt.Sprintf("/v1/run/services/%s", state.Id.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Failed to read service", err.Error())
		return
	}

	var result runServiceResponse
	if err := json.Unmarshal(data, &result); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	state.Name = types.StringValue(result.Name)
	state.ImageRef = types.StringValue(result.ImageRef)
	state.Port = types.Int64Value(result.Port)
	state.MinInstances = types.Int64Value(result.MinInstances)
	state.MaxInstances = types.Int64Value(result.MaxInstances)
	state.Instances = types.Int64Value(result.Instances)
	state.Status = types.StringValue(result.Status)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *RunServiceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan RunServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{
		"image_ref":     plan.ImageRef.ValueString(),
		"port":          plan.Port.ValueInt64(),
		"min_instances": plan.MinInstances.ValueInt64(),
		"max_instances": plan.MaxInstances.ValueInt64(),
	}
	data, err := r.client.Put(fmt.Sprintf("/v1/run/services/%s", plan.Id.ValueString()), body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update service", err.Error())
		return
	}

	var result runServiceResponse
	if err := json.Unmarshal(data, &result); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	plan.Status = types.StringValue(result.Status)
	plan.Instances = types.Int64Value(result.Instances)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RunServiceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *RunServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state RunServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Delete(fmt.Sprintf("/v1/run/services/%s", state.Id.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete service", err.Error())
		return
	}
}

type runServiceResponse struct {
	Id           string `json:"id"`
	Name         string `json:"name"`
	ImageRef     string `json:"image_ref"`
	Port         int64  `json:"port"`
	MinInstances int64  `json:"min_instances"`
	MaxInstances int64  `json:"max_instances"`
	Instances    int64  `json:"instances"`
	Status       string `json:"status"`
}

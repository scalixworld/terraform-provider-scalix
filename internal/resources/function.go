package resources

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scalixworld/terraform-provider-scalix/internal/client"
)

var _ resource.Resource = &FunctionResource{}
var _ resource.ResourceWithImportState = &FunctionResource{}

type FunctionResource struct {
	client *client.ScalixClient
}

type FunctionResourceModel struct {
	Id      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Image   types.String `tfsdk:"image"`
	Status  types.String `tfsdk:"status"`
	Url     types.String `tfsdk:"url"`
}

func NewFunctionResource() resource.Resource {
	return &FunctionResource{}
}

func (r *FunctionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_function"
}

func (r *FunctionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Deploys a serverless function on Scalix Cloud.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Function ID (assigned by Scalix).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Function name.",
				Required:    true,
			},
			"image": schema.StringAttribute{
				Description: "Container image to deploy.",
				Required:    true,
			},
			"status": schema.StringAttribute{
				Description: "Current deployment status.",
				Computed:    true,
			},
			"url": schema.StringAttribute{
				Description: "Invocation URL.",
				Computed:    true,
			},
		},
	}
}

func (r *FunctionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *FunctionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FunctionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]string{
		"name":  plan.Name.ValueString(),
		"image": plan.Image.ValueString(),
	}
	data, err := r.client.Post("/v1/functions/functions", body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to deploy function", err.Error())
		return
	}

	var result struct {
		Id     string `json:"id"`
		Name   string `json:"name"`
		Image  string `json:"image"`
		Status string `json:"status"`
		Url    string `json:"url"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	plan.Id = types.StringValue(result.Id)
	plan.Status = types.StringValue(result.Status)
	plan.Url = types.StringValue(result.Url)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *FunctionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FunctionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data, err := r.client.Get("/v1/functions/functions")
	if err != nil {
		resp.Diagnostics.AddError("Failed to read functions", err.Error())
		return
	}

	var functions []struct {
		Id     string `json:"id"`
		Name   string `json:"name"`
		Image  string `json:"image"`
		Status string `json:"status"`
		Url    string `json:"url"`
	}
	if err := json.Unmarshal(data, &functions); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	for _, f := range functions {
		if f.Id == state.Id.ValueString() {
			state.Name = types.StringValue(f.Name)
			state.Image = types.StringValue(f.Image)
			state.Status = types.StringValue(f.Status)
			state.Url = types.StringValue(f.Url)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *FunctionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan FunctionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]string{
		"name":  plan.Name.ValueString(),
		"image": plan.Image.ValueString(),
	}
	_, err := r.client.Put(fmt.Sprintf("/v1/functions/functions/%s", plan.Id.ValueString()), body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update function", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *FunctionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *FunctionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state FunctionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Delete(fmt.Sprintf("/v1/functions/functions/%s", state.Id.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete function", err.Error())
		return
	}
}

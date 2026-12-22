package resources

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scalixworld/terraform-provider-scalix/internal/client"
)

var _ resource.Resource = &StorageBucketResource{}
var _ resource.ResourceWithImportState = &StorageBucketResource{}

type StorageBucketResource struct {
	client *client.ScalixClient
}

type StorageBucketResourceModel struct {
	Name      types.String `tfsdk:"name"`
	Public    types.Bool   `tfsdk:"public"`
	CreatedAt types.String `tfsdk:"created_at"`
}

func NewStorageBucketResource() resource.Resource {
	return &StorageBucketResource{}
}

func (r *StorageBucketResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_storage_bucket"
}

func (r *StorageBucketResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a storage bucket on Scalix Cloud.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description: "Bucket name (unique within project).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"public": schema.BoolAttribute{
				Description: "Whether the bucket is publicly readable.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
					boolplanmodifier.RequiresReplace(),
				},
			},
			"created_at": schema.StringAttribute{
				Description: "Bucket creation timestamp.",
				Computed:    true,
			},
		},
	}
}

func (r *StorageBucketResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *StorageBucketResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan StorageBucketResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{
		"name":   plan.Name.ValueString(),
		"public": plan.Public.ValueBool(),
	}
	data, err := r.client.Post("/v1/storage/buckets", body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create bucket", err.Error())
		return
	}

	var result struct {
		Name      string `json:"name"`
		Public    bool   `json:"public"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	plan.Public = types.BoolValue(result.Public)
	plan.CreatedAt = types.StringValue(result.CreatedAt)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *StorageBucketResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state StorageBucketResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data, err := r.client.Get("/v1/storage/buckets")
	if err != nil {
		resp.Diagnostics.AddError("Failed to read buckets", err.Error())
		return
	}

	var buckets []struct {
		Name      string `json:"name"`
		Public    bool   `json:"public"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(data, &buckets); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	for _, b := range buckets {
		if b.Name == state.Name.ValueString() {
			state.Public = types.BoolValue(b.Public)
			state.CreatedAt = types.StringValue(b.CreatedAt)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *StorageBucketResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Gateway storage API only exposes POST/GET /v1/storage/buckets and DELETE /v1/storage/buckets/{name}.
	// `public` has RequiresReplace(), so Terraform replaces instead of calling PUT.
	resp.Diagnostics.AddError(
		"Bucket update not supported",
		"Scalix Storage does not support in-place bucket updates; changing public visibility requires replacement.",
	)
}

func (r *StorageBucketResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func (r *StorageBucketResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state StorageBucketResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Delete(fmt.Sprintf("/v1/storage/buckets/%s", state.Name.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete bucket", err.Error())
		return
	}
}

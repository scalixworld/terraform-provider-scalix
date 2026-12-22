package resources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scalixworld/terraform-provider-scalix/internal/client"
)

var _ resource.Resource = &DatabaseResource{}
var _ resource.ResourceWithImportState = &DatabaseResource{}

type DatabaseResource struct {
	client *client.ScalixClient
}

type DatabaseResourceModel struct {
	Id               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	PgVersion        types.String `tfsdk:"pg_version"`
	Isolation        types.String `tfsdk:"isolation"`
	PgDatabase       types.String `tfsdk:"pg_database"`
	TenantId         types.String `tfsdk:"tenant_id"`
	ConnectionString types.String `tfsdk:"connection_string"`
	Status           types.String `tfsdk:"status"`
	CreatedAt        types.String `tfsdk:"created_at"`
}

type databaseJson struct {
	Id         string  `json:"id"`
	Name       string  `json:"name"`
	PgDatabase *string `json:"pg_database"`
	TenantId   *string `json:"tenant_id"`
	Status     string  `json:"status"`
	Isolation  string  `json:"isolation"`
	PgVersion  string  `json:"pg_version"`
	CreatedAt  *string `json:"created_at"`
}

func NewDatabaseResource() resource.Resource {
	return &DatabaseResource{}
}

func (r *DatabaseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database"
}

func (r *DatabaseResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a ScalixNova database on Scalix Cloud.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Database id (UUID).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Display name, unique within the org. Changing it forces a new database.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"pg_version": schema.StringAttribute{
				Description: "PostgreSQL major version: \"16\" (default), \"17\", or \"18\". Fixed for the life of the database - branches and point-in-time restores keep this major. Changing it forces a new database.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"isolation": schema.StringAttribute{
				Description: "Isolation tier: \"shared\" (default) or \"dedicated\" (Firecracker microVM; PostgreSQL 16 only). Changing it forces a new database.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"pg_database": schema.StringAttribute{
				Description: "Physical PostgreSQL database name (db_<hex>).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tenant_id": schema.StringAttribute{
				Description: "Tenant id backing this database on the compute plane.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"connection_string": schema.StringAttribute{
				Description: "Postgres connection string (replace YOUR_API_KEY with an API key). Only returned at creation - null on imported databases.",
				Computed:    true,
				Sensitive:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Description: "active, or deleting while soft-deleted inside the recovery grace window.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "RFC 3339 creation time.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *DatabaseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *DatabaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DatabaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{"name": plan.Name.ValueString()}
	if !plan.PgVersion.IsNull() && !plan.PgVersion.IsUnknown() {
		body["pg_version"] = plan.PgVersion.ValueString()
	}
	if !plan.Isolation.IsNull() && !plan.Isolation.IsUnknown() {
		body["isolation"] = plan.Isolation.ValueString()
	}

	data, err := r.client.Post("/v1/databases", body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create database", err.Error())
		return
	}

	var created struct {
		Id               string `json:"id"`
		Name             string `json:"name"`
		PgDatabase       string `json:"pg_database"`
		TenantId         string `json:"tenant_id"`
		ConnectionString string `json:"connection_string"`
		Status           string `json:"status"`
		Isolation        string `json:"isolation"`
		PgVersion        string `json:"pg_version"`
	}
	if err := json.Unmarshal(data, &created); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	plan.Id = types.StringValue(created.Id)
	plan.PgDatabase = types.StringValue(created.PgDatabase)
	plan.TenantId = types.StringValue(created.TenantId)
	plan.ConnectionString = types.StringValue(created.ConnectionString)
	plan.Status = types.StringValue(created.Status)
	plan.Isolation = types.StringValue(created.Isolation)
	plan.PgVersion = types.StringValue(created.PgVersion)

	// created_at only appears on the read shape, not the create response.
	plan.CreatedAt = types.StringNull()
	if data, err := r.client.Get(fmt.Sprintf("/v1/databases/%s", created.Id)); err == nil {
		var db databaseJson
		if json.Unmarshal(data, &db) == nil && db.CreatedAt != nil {
			plan.CreatedAt = types.StringValue(*db.CreatedAt)
		}
	} else {
		resp.Diagnostics.AddWarning("Database created but read-back failed",
			fmt.Sprintf("created_at left null; it will populate on the next refresh: %s", err))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DatabaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DatabaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data, err := r.client.Get(fmt.Sprintf("/v1/databases/%s", state.Id.ValueString()))
	if err != nil {
		var apiErr *client.ApiError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read database", err.Error())
		return
	}

	var db databaseJson
	if err := json.Unmarshal(data, &db); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	state.Name = types.StringValue(db.Name)
	state.Status = types.StringValue(db.Status)
	state.Isolation = types.StringValue(db.Isolation)
	state.PgVersion = types.StringValue(db.PgVersion)
	state.PgDatabase = types.StringPointerValue(db.PgDatabase)
	state.TenantId = types.StringPointerValue(db.TenantId)
	state.CreatedAt = types.StringPointerValue(db.CreatedAt)
	// connection_string is only issued at creation; keep whatever state holds.

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// All configurable attributes force replacement, so Update only runs for
// plans with no config change; persist the plan as-is.
func (r *DatabaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DatabaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DatabaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DatabaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Delete(fmt.Sprintf("/v1/databases/%s", state.Id.ValueString()))
	if err != nil {
		var apiErr *client.ApiError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			return
		}
		resp.Diagnostics.AddError("Failed to delete database", err.Error())
	}
}

func (r *DatabaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

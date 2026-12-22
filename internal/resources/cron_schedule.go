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

var _ resource.Resource = &CronScheduleResource{}
var _ resource.ResourceWithImportState = &CronScheduleResource{}

type CronScheduleResource struct {
	client *client.ScalixClient
}

type CronScheduleResourceModel struct {
	Id         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Expression types.String `tfsdk:"expression"`
	ActionType types.String `tfsdk:"action_type"`
	ActionRef  types.String `tfsdk:"action_ref"`
	Status     types.String `tfsdk:"status"`
}

func NewCronScheduleResource() resource.Resource {
	return &CronScheduleResource{}
}

func (r *CronScheduleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cron_schedule"
}

func (r *CronScheduleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a cron schedule on Scalix Cloud.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Schedule ID (assigned by Scalix).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Schedule name.",
				Required:    true,
			},
			"expression": schema.StringAttribute{
				Description: "Cron expression (e.g. '*/5 * * * *').",
				Required:    true,
			},
			"action_type": schema.StringAttribute{
				Description: "Action type: 'function', 'webhook', or 'event'.",
				Required:    true,
			},
			"action_ref": schema.StringAttribute{
				Description: "Reference for the action (function ID, webhook URL, or topic ID).",
				Required:    true,
			},
			"status": schema.StringAttribute{
				Description: "Schedule status (active, paused).",
				Computed:    true,
			},
		},
	}
}

func (r *CronScheduleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

type cronScheduleAPIModel struct {
	Id             string         `json:"id"`
	Name           string         `json:"name"`
	CronExpression string         `json:"cron_expression"`
	Expression     string         `json:"expression"`
	ActionType     string         `json:"action_type"`
	ActionConfig   map[string]any `json:"action_config"`
	ActionRef      string         `json:"action_ref"`
	Enabled        *bool          `json:"enabled"`
	Status         string         `json:"status"`
}

func (s cronScheduleAPIModel) resolvedExpression() string {
	if s.CronExpression != "" {
		return s.CronExpression
	}
	return s.Expression
}

func (s cronScheduleAPIModel) resolvedStatus() string {
	if s.Status != "" {
		return s.Status
	}
	if s.Enabled != nil {
		if *s.Enabled {
			return "active"
		}
		return "paused"
	}
	return "active"
}

func (s cronScheduleAPIModel) resolvedActionRef() string {
	if s.ActionRef != "" {
		return s.ActionRef
	}
	for _, key := range []string{"url", "function_id", "topic", "ref"} {
		if v, ok := s.ActionConfig[key].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func buildCronActionConfig(actionType, actionRef string) map[string]any {
	var parsed map[string]any
	if err := json.Unmarshal([]byte(actionRef), &parsed); err == nil && parsed != nil {
		return parsed
	}
	switch actionType {
	case "webhook":
		return map[string]any{"url": actionRef}
	case "function":
		return map[string]any{"function_id": actionRef}
	case "event":
		return map[string]any{"topic": actionRef}
	default:
		return map[string]any{"ref": actionRef}
	}
}

func (r *CronScheduleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CronScheduleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{
		"name":            plan.Name.ValueString(),
		"cron_expression": plan.Expression.ValueString(),
		"action_type":     plan.ActionType.ValueString(),
		"action_config":   buildCronActionConfig(plan.ActionType.ValueString(), plan.ActionRef.ValueString()),
	}
	data, err := r.client.Post("/v1/cron/schedules", body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create schedule", err.Error())
		return
	}

	var result cronScheduleAPIModel
	if err := json.Unmarshal(data, &result); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	plan.Id = types.StringValue(result.Id)
	plan.Status = types.StringValue(result.resolvedStatus())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CronScheduleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CronScheduleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data, err := r.client.Get("/v1/cron/schedules")
	if err != nil {
		resp.Diagnostics.AddError("Failed to read schedules", err.Error())
		return
	}

	var wrapped struct {
		Schedules []cronScheduleAPIModel `json:"schedules"`
	}
	var schedules []cronScheduleAPIModel
	if err := json.Unmarshal(data, &wrapped); err == nil && wrapped.Schedules != nil {
		schedules = wrapped.Schedules
	} else if err := json.Unmarshal(data, &schedules); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	for _, s := range schedules {
		if s.Id == state.Id.ValueString() {
			state.Name = types.StringValue(s.Name)
			state.Expression = types.StringValue(s.resolvedExpression())
			state.ActionType = types.StringValue(s.ActionType)
			if ref := s.resolvedActionRef(); ref != "" {
				state.ActionRef = types.StringValue(ref)
			}
			state.Status = types.StringValue(s.resolvedStatus())
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *CronScheduleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CronScheduleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{
		"name":            plan.Name.ValueString(),
		"cron_expression": plan.Expression.ValueString(),
	}
	_, err := r.client.Put(fmt.Sprintf("/v1/cron/schedules/%s", plan.Id.ValueString()), body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update schedule", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CronScheduleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *CronScheduleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CronScheduleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Delete(fmt.Sprintf("/v1/cron/schedules/%s", state.Id.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete schedule", err.Error())
		return
	}
}

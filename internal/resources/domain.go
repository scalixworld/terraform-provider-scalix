package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/scalixworld/terraform-provider-scalix/internal/client"
)

var _ resource.Resource = &DomainResource{}
var _ resource.ResourceWithImportState = &DomainResource{}

type DomainResource struct {
	client *client.ScalixClient
}

type DomainResourceModel struct {
	Id        types.String `tfsdk:"id"`
	Domain    types.String `tfsdk:"domain"`
	Target    types.String `tfsdk:"target"`
	Status    types.String `tfsdk:"status"`
	SslStatus types.String `tfsdk:"ssl_status"`
}

func NewDomainResource() resource.Resource {
	return &DomainResource{}
}

func (r *DomainResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (r *DomainResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a custom domain on Scalix Cloud.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Domain ID (assigned by Scalix).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain": schema.StringAttribute{
				Description: "The custom domain name (e.g. app.example.com).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"target": schema.StringAttribute{
				Description: "Target service or function to route traffic to.",
				Required:    true,
			},
			"status": schema.StringAttribute{
				Description: "Domain verification status.",
				Computed:    true,
			},
			"ssl_status": schema.StringAttribute{
				Description: "SSL certificate status.",
				Computed:    true,
			},
		},
	}
}

func (r *DomainResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

type domainAPIModel struct {
	Id            string `json:"id"`
	Domain        string `json:"domain"`
	Target        string `json:"target"`
	RunService    string `json:"run_service"`
	StorageBucket string `json:"storage_bucket"`
	FunctionName  string `json:"function_name"`
	Status        string `json:"status"`
	SslStatus     string `json:"ssl_status"`
}

func (d domainAPIModel) resolvedTarget() string {
	switch {
	case d.RunService != "":
		return d.RunService
	case d.StorageBucket != "":
		return "storage:" + d.StorageBucket
	case d.FunctionName != "":
		return "function:" + d.FunctionName
	default:
		return d.Target
	}
}

func applyDomainTarget(body map[string]any, target string) {
	t := strings.TrimSpace(target)
	switch {
	case strings.HasPrefix(t, "storage:"):
		body["storage_bucket"] = strings.TrimPrefix(t, "storage:")
	case strings.HasPrefix(t, "bucket:"):
		body["storage_bucket"] = strings.TrimPrefix(t, "bucket:")
	case strings.HasPrefix(t, "function:"):
		body["function_name"] = strings.TrimPrefix(t, "function:")
	case strings.HasPrefix(t, "fn:"):
		body["function_name"] = strings.TrimPrefix(t, "fn:")
	case strings.HasPrefix(t, "run:"):
		body["run_service"] = strings.TrimPrefix(t, "run:")
	case t != "":
		body["run_service"] = t
	}
}

func (r *DomainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DomainResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{
		"domain": plan.Domain.ValueString(),
	}
	applyDomainTarget(body, plan.Target.ValueString())
	data, err := r.client.Post("/v1/domains/", body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to add domain", err.Error())
		return
	}

	var wrapped struct {
		Domain domainAPIModel `json:"domain"`
	}
	var result domainAPIModel
	if err := json.Unmarshal(data, &wrapped); err == nil && wrapped.Domain.Id != "" {
		result = wrapped.Domain
	} else if err := json.Unmarshal(data, &result); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	plan.Id = types.StringValue(result.Id)
	plan.Status = types.StringValue(result.Status)
	plan.SslStatus = types.StringValue(result.SslStatus)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DomainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DomainResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data, err := r.client.Get("/v1/domains/")
	if err != nil {
		resp.Diagnostics.AddError("Failed to read domains", err.Error())
		return
	}

	var wrapped struct {
		Domains []domainAPIModel `json:"domains"`
	}
	var domains []domainAPIModel
	if err := json.Unmarshal(data, &wrapped); err == nil && wrapped.Domains != nil {
		domains = wrapped.Domains
	} else if err := json.Unmarshal(data, &domains); err != nil {
		resp.Diagnostics.AddError("Failed to parse response", err.Error())
		return
	}

	for _, d := range domains {
		if d.Id == state.Id.ValueString() {
			state.Domain = types.StringValue(d.Domain)
			if t := d.resolvedTarget(); t != "" {
				state.Target = types.StringValue(t)
			}
			state.Status = types.StringValue(d.Status)
			state.SslStatus = types.StringValue(d.SslStatus)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *DomainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DomainResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{}
	applyDomainTarget(body, plan.Target.ValueString())
	_, err := r.client.Patch(fmt.Sprintf("/v1/domains/%s", plan.Id.ValueString()), body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update domain", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DomainResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *DomainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DomainResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Delete(fmt.Sprintf("/v1/domains/%s", state.Id.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete domain", err.Error())
		return
	}
}

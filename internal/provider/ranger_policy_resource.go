package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/VargaFoundation/terraform-provider-vargafoundation/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource              = &RangerPolicyResource{}
	_ resource.ResourceWithConfigure = &RangerPolicyResource{}
)

// RangerPolicyResource manages an Apache Ranger policy.
type RangerPolicyResource struct {
	client *client.Client
}

type RangerPolicyResourceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Service        types.String `tfsdk:"service"`
	Description    types.String `tfsdk:"description"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	IsAuditEnabled types.Bool   `tfsdk:"is_audit_enabled"`
	Resources      types.Map    `tfsdk:"resources"`
	PolicyItems    types.List   `tfsdk:"policy_items"`
}

func NewRangerPolicyResource() resource.Resource {
	return &RangerPolicyResource{}
}

func (r *RangerPolicyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ranger_policy"
}

func policyResourceObjectType() types.ObjectType {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"values":       types.ListType{ElemType: types.StringType},
			"is_excludes":  types.BoolType,
			"is_recursive": types.BoolType,
		},
	}
}

func policyAccessObjectType() types.ObjectType {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"type":       types.StringType,
			"is_allowed": types.BoolType,
		},
	}
}

func policyItemObjectType() types.ObjectType {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"users":          types.ListType{ElemType: types.StringType},
			"groups":         types.ListType{ElemType: types.StringType},
			"accesses":       types.ListType{ElemType: policyAccessObjectType()},
			"delegate_admin": types.BoolType,
		},
	}
}

func (r *RangerPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Apache Ranger policy via the Ranger REST API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The Ranger policy ID.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the Ranger policy.",
				Required:    true,
			},
			"service": schema.StringAttribute{
				Description: "The Ranger service name this policy belongs to.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "A description of the policy.",
				Optional:    true,
				Computed:    true,
			},
			"is_enabled": schema.BoolAttribute{
				Description: "Whether the policy is enabled.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
			},
			"is_audit_enabled": schema.BoolAttribute{
				Description: "Whether auditing is enabled for this policy.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
			},
			"resources": schema.MapNestedAttribute{
				Description: "The resources this policy applies to (e.g., path, database, table).",
				Required:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"values": schema.ListAttribute{
							Description: "The resource values.",
							Required:    true,
							ElementType: types.StringType,
						},
						"is_excludes": schema.BoolAttribute{
							Description: "Whether these values are excluded.",
							Optional:    true,
							Computed:    true,
							Default:     booldefault.StaticBool(false),
						},
						"is_recursive": schema.BoolAttribute{
							Description: "Whether the policy applies recursively.",
							Optional:    true,
							Computed:    true,
							Default:     booldefault.StaticBool(false),
						},
					},
				},
			},
			"policy_items": schema.ListNestedAttribute{
				Description: "The access policy items.",
				Required:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"users": schema.ListAttribute{
							Description: "Users granted access.",
							Optional:    true,
							ElementType: types.StringType,
						},
						"groups": schema.ListAttribute{
							Description: "Groups granted access.",
							Optional:    true,
							ElementType: types.StringType,
						},
						"accesses": schema.ListNestedAttribute{
							Description: "The access types.",
							Required:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"type": schema.StringAttribute{
										Description: "The access type (e.g., read, write, execute).",
										Required:    true,
									},
									"is_allowed": schema.BoolAttribute{
										Description: "Whether this access is allowed.",
										Optional:    true,
										Computed:    true,
										Default:     booldefault.StaticBool(true),
									},
								},
							},
						},
						"delegate_admin": schema.BoolAttribute{
							Description: "Whether to delegate admin to these users/groups.",
							Optional:    true,
							Computed:    true,
							Default:     booldefault.StaticBool(false),
						},
					},
				},
			},
		},
	}
}

func (r *RangerPolicyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *RangerPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan RangerPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policy := modelToRangerPolicy(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.Ranger.CreatePolicy(policy)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Ranger policy", err.Error())
		return
	}

	plan.ID = types.StringValue(strconv.FormatInt(created.ID, 10))
	plan.Description = types.StringValue(created.Description)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RangerPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state RangerPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, _ := strconv.ParseInt(state.ID.ValueString(), 10, 64)
	policy, err := r.client.Ranger.GetPolicy(id)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Ranger policy", err.Error())
		return
	}
	if policy == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	state.Name = types.StringValue(policy.Name)
	state.Service = types.StringValue(policy.Service)
	state.Description = types.StringValue(policy.Description)
	state.IsEnabled = types.BoolValue(policy.IsEnabled)
	state.IsAuditEnabled = types.BoolValue(policy.IsAuditEnabled)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *RangerPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan RangerPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state RangerPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, _ := strconv.ParseInt(state.ID.ValueString(), 10, 64)
	policy := modelToRangerPolicy(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	policy.ID = id

	updated, err := r.client.Ranger.UpdatePolicy(id, policy)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Ranger policy", err.Error())
		return
	}

	plan.ID = types.StringValue(strconv.FormatInt(updated.ID, 10))
	plan.Description = types.StringValue(updated.Description)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RangerPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state RangerPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, _ := strconv.ParseInt(state.ID.ValueString(), 10, 64)
	if err := r.client.Ranger.DeletePolicy(id); err != nil {
		resp.Diagnostics.AddError("Error deleting Ranger policy", err.Error())
	}
}

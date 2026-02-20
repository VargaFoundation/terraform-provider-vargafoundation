package provider

import (
	"context"
	"fmt"

	"github.com/VargaFoundation/terraform-provider-vargafoundation/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource              = &HBaseNamespaceResource{}
	_ resource.ResourceWithConfigure = &HBaseNamespaceResource{}
)

// HBaseNamespaceResource manages an HBase namespace.
type HBaseNamespaceResource struct {
	client *client.Client
}

type HBaseNamespaceResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Properties types.Map    `tfsdk:"properties"`
}

func NewHBaseNamespaceResource() resource.Resource {
	return &HBaseNamespaceResource{}
}

func (r *HBaseNamespaceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_hbase_namespace"
}

func (r *HBaseNamespaceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an HBase namespace via the HBase REST API (Stargate).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The resource identifier (same as the namespace name).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the HBase namespace.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"properties": schema.MapAttribute{
				Description: "Key-value properties for the namespace.",
				Optional:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (r *HBaseNamespaceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *HBaseNamespaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan HBaseNamespaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()
	props := make(map[string]string)
	if !plan.Properties.IsNull() {
		resp.Diagnostics.Append(plan.Properties.ElementsAs(ctx, &props, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if err := r.client.HBase.CreateNamespace(name, props); err != nil {
		resp.Diagnostics.AddError("Error creating HBase namespace", err.Error())
		return
	}

	plan.ID = types.StringValue(name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *HBaseNamespaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state HBaseNamespaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ns, err := r.client.HBase.GetNamespace(state.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading HBase namespace", err.Error())
		return
	}
	if ns == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	if len(ns.Properties) > 0 {
		propsMap, diags := types.MapValueFrom(ctx, types.StringType, ns.Properties)
		resp.Diagnostics.Append(diags...)
		state.Properties = propsMap
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *HBaseNamespaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan HBaseNamespaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()
	props := make(map[string]string)
	if !plan.Properties.IsNull() {
		resp.Diagnostics.Append(plan.Properties.ElementsAs(ctx, &props, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if err := r.client.HBase.UpdateNamespace(name, props); err != nil {
		resp.Diagnostics.AddError("Error updating HBase namespace", err.Error())
		return
	}

	plan.ID = types.StringValue(name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *HBaseNamespaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state HBaseNamespaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.HBase.DeleteNamespace(state.Name.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting HBase namespace", err.Error())
	}
}

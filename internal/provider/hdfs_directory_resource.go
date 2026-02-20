package provider

import (
	"context"
	"fmt"

	"github.com/VargaFoundation/terraform-provider-vargafoundation/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource              = &HDFSDirectoryResource{}
	_ resource.ResourceWithConfigure = &HDFSDirectoryResource{}
)

// HDFSDirectoryResource manages an HDFS directory.
type HDFSDirectoryResource struct {
	client *client.Client
}

type HDFSDirectoryResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Path       types.String `tfsdk:"path"`
	Owner      types.String `tfsdk:"owner"`
	Group      types.String `tfsdk:"group"`
	Permission types.String `tfsdk:"permission"`
}

func NewHDFSDirectoryResource() resource.Resource {
	return &HDFSDirectoryResource{}
}

func (r *HDFSDirectoryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_hdfs_directory"
}

func (r *HDFSDirectoryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an HDFS directory via the WebHDFS REST API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The resource identifier (same as the path).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"path": schema.StringAttribute{
				Description: "The absolute HDFS path of the directory (e.g., /data/warehouse).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"owner": schema.StringAttribute{
				Description: "The owner of the directory.",
				Optional:    true,
				Computed:    true,
			},
			"group": schema.StringAttribute{
				Description: "The group of the directory.",
				Optional:    true,
				Computed:    true,
			},
			"permission": schema.StringAttribute{
				Description: "The POSIX permission of the directory (e.g., 755).",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("755"),
			},
		},
	}
}

func (r *HDFSDirectoryResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *HDFSDirectoryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan HDFSDirectoryResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := plan.Path.ValueString()
	permission := plan.Permission.ValueString()

	if err := r.client.HDFS.CreateDirectory(path, permission); err != nil {
		resp.Diagnostics.AddError("Error creating HDFS directory", err.Error())
		return
	}

	// Set owner/group if specified
	owner := plan.Owner.ValueString()
	group := plan.Group.ValueString()
	if owner != "" || group != "" {
		if err := r.client.HDFS.SetOwner(path, owner, group); err != nil {
			resp.Diagnostics.AddError("Error setting HDFS directory owner", err.Error())
			return
		}
	}

	// Read back the state
	status, err := r.client.HDFS.GetFileStatus(path)
	if err != nil {
		resp.Diagnostics.AddError("Error reading HDFS directory after creation", err.Error())
		return
	}

	plan.ID = types.StringValue(path)
	plan.Owner = types.StringValue(status.Owner)
	plan.Group = types.StringValue(status.Group)
	plan.Permission = types.StringValue(status.Permission)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *HDFSDirectoryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state HDFSDirectoryResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	status, err := r.client.HDFS.GetFileStatus(state.Path.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading HDFS directory", err.Error())
		return
	}
	if status == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	state.Owner = types.StringValue(status.Owner)
	state.Group = types.StringValue(status.Group)
	state.Permission = types.StringValue(status.Permission)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *HDFSDirectoryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan HDFSDirectoryResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state HDFSDirectoryResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := plan.Path.ValueString()

	// Update owner/group
	if !plan.Owner.Equal(state.Owner) || !plan.Group.Equal(state.Group) {
		if err := r.client.HDFS.SetOwner(path, plan.Owner.ValueString(), plan.Group.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error updating HDFS directory owner", err.Error())
			return
		}
	}

	// Update permission
	if !plan.Permission.Equal(state.Permission) {
		if err := r.client.HDFS.SetPermission(path, plan.Permission.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error updating HDFS directory permission", err.Error())
			return
		}
	}

	// Read back
	status, err := r.client.HDFS.GetFileStatus(path)
	if err != nil {
		resp.Diagnostics.AddError("Error reading HDFS directory after update", err.Error())
		return
	}

	plan.ID = types.StringValue(path)
	plan.Owner = types.StringValue(status.Owner)
	plan.Group = types.StringValue(status.Group)
	plan.Permission = types.StringValue(status.Permission)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *HDFSDirectoryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state HDFSDirectoryResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.HDFS.Delete(state.Path.ValueString(), true); err != nil {
		resp.Diagnostics.AddError("Error deleting HDFS directory", err.Error())
	}
}

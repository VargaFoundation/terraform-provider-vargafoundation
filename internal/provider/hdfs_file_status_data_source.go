package provider

import (
	"context"
	"fmt"

	"github.com/VargaFoundation/terraform-provider-vargafoundation/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &HDFSFileStatusDataSource{}
	_ datasource.DataSourceWithConfigure = &HDFSFileStatusDataSource{}
)

// HDFSFileStatusDataSource reads the status of an HDFS file or directory.
type HDFSFileStatusDataSource struct {
	client *client.Client
}

type HDFSFileStatusDataSourceModel struct {
	ID         types.String `tfsdk:"id"`
	Path       types.String `tfsdk:"path"`
	Type       types.String `tfsdk:"type"`
	Owner      types.String `tfsdk:"owner"`
	Group      types.String `tfsdk:"group"`
	Permission types.String `tfsdk:"permission"`
}

func NewHDFSFileStatusDataSource() datasource.DataSource {
	return &HDFSFileStatusDataSource{}
}

func (d *HDFSFileStatusDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_hdfs_file_status"
}

func (d *HDFSFileStatusDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads the status of an HDFS file or directory via the WebHDFS REST API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The resource identifier.",
				Computed:    true,
			},
			"path": schema.StringAttribute{
				Description: "The absolute HDFS path to query.",
				Required:    true,
			},
			"type": schema.StringAttribute{
				Description: "The type of the path (FILE or DIRECTORY).",
				Computed:    true,
			},
			"owner": schema.StringAttribute{
				Description: "The owner of the path.",
				Computed:    true,
			},
			"group": schema.StringAttribute{
				Description: "The group of the path.",
				Computed:    true,
			},
			"permission": schema.StringAttribute{
				Description: "The POSIX permission of the path.",
				Computed:    true,
			},
		},
	}
}

func (d *HDFSFileStatusDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *HDFSFileStatusDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config HDFSFileStatusDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := config.Path.ValueString()
	status, err := d.client.HDFS.GetFileStatus(path)
	if err != nil {
		resp.Diagnostics.AddError("Error reading HDFS file status", err.Error())
		return
	}
	if status == nil {
		resp.Diagnostics.AddError("HDFS path not found", fmt.Sprintf("Path %s does not exist", path))
		return
	}

	config.ID = types.StringValue(path)
	config.Type = types.StringValue(status.Type)
	config.Owner = types.StringValue(status.Owner)
	config.Group = types.StringValue(status.Group)
	config.Permission = types.StringValue(status.Permission)

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

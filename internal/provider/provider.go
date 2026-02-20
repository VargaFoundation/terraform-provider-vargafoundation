package provider

import (
	"context"

	"github.com/VargaFoundation/terraform-provider-vargafoundation/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &VargaFoundationProvider{}

// VargaFoundationProvider implements the Terraform provider for Hadoop resources.
type VargaFoundationProvider struct {
	version string
}

type VargaFoundationProviderModel struct {
	HDFSEndpoint   types.String `tfsdk:"hdfs_endpoint"`
	RangerEndpoint types.String `tfsdk:"ranger_endpoint"`
	HBaseEndpoint  types.String `tfsdk:"hbase_endpoint"`
	Username       types.String `tfsdk:"username"`
	Password       types.String `tfsdk:"password"`
}

// New returns a function that creates a new provider instance.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &VargaFoundationProvider{
			version: version,
		}
	}
}

func (p *VargaFoundationProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "vargafoundation"
	resp.Version = p.version
}

func (p *VargaFoundationProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Terraform provider to manage Apache Hadoop cluster resources including HDFS directories, Ranger policies, and HBase namespaces.",
		Attributes: map[string]schema.Attribute{
			"hdfs_endpoint": schema.StringAttribute{
				Description: "The WebHDFS endpoint URL (e.g., http://namenode:9870). Can also be set via the HDFS_ENDPOINT environment variable.",
				Optional:    true,
			},
			"ranger_endpoint": schema.StringAttribute{
				Description: "The Apache Ranger endpoint URL (e.g., http://ranger:6080). Can also be set via the RANGER_ENDPOINT environment variable.",
				Optional:    true,
			},
			"hbase_endpoint": schema.StringAttribute{
				Description: "The HBase REST (Stargate) endpoint URL (e.g., http://hbase-rest:8080). Can also be set via the HBASE_ENDPOINT environment variable.",
				Optional:    true,
			},
			"username": schema.StringAttribute{
				Description: "Username for authentication. Can also be set via the HADOOP_USERNAME environment variable.",
				Optional:    true,
			},
			"password": schema.StringAttribute{
				Description: "Password for authentication (used by Ranger). Can also be set via the HADOOP_PASSWORD environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *VargaFoundationProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config VargaFoundationProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cfg := client.Config{
		HDFSEndpoint:   envOrValue(config.HDFSEndpoint, "HDFS_ENDPOINT"),
		RangerEndpoint: envOrValue(config.RangerEndpoint, "RANGER_ENDPOINT"),
		HBaseEndpoint:  envOrValue(config.HBaseEndpoint, "HBASE_ENDPOINT"),
		Username:       envOrValue(config.Username, "HADOOP_USERNAME"),
		Password:       envOrValue(config.Password, "HADOOP_PASSWORD"),
	}

	c := client.NewClient(cfg)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *VargaFoundationProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewHDFSDirectoryResource,
		NewRangerPolicyResource,
		NewHBaseNamespaceResource,
	}
}

func (p *VargaFoundationProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewHDFSFileStatusDataSource,
	}
}

package provider

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	phala "github.com/Phala-Network/phala-cloud/sdks/go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	DefaultAPIPrefix = "https://cloud-api.phala.com/api/v1"
	// DefaultAPIVersion must track the SDK's DefaultAPIVersion: the SDK's
	// default response types are the hashed-CVM-id schemas (CVMInfoV20260522,
	// CommitCVMProvisionResponseV20260522, etc.), which decode `id` as the
	// "cvm_<hashid>" string. The backend only emits that shape when the
	// X-Phala-Version header requests it; sending an older version returns
	// integer ids that fail to decode. Sourcing from
	// github.com/Phala-Network/phala-cloud/sdks/go's DefaultAPIVersion
	// guarantees lockstep.
	DefaultAPIVersion = phala.DefaultAPIVersion
	DefaultTimeoutSec = 30
)

var _ provider.Provider = &phalaProvider{}

type phalaProvider struct {
	version string
}

type phalaProviderModel struct {
	APIKey         types.String `tfsdk:"api_key"`
	APIPrefix      types.String `tfsdk:"api_prefix"`
	APIVersion     types.String `tfsdk:"api_version"`
	TimeoutSeconds types.Int64  `tfsdk:"timeout_seconds"`
}

func clientUserAgent(providerVersion, terraformVersion string) string {
	return fmt.Sprintf(
		"terraform-provider-phala/%s terraform/%s %s",
		providerVersion,
		terraformVersion,
		phala.DefaultUserAgent(),
	)
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &phalaProvider{
			version: version,
		}
	}
}

func (p *phalaProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "phala"
	resp.Version = p.version
}

func (p *phalaProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Phala Cloud provider",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Phala Cloud API key. Can also be set by PHALA_CLOUD_API_KEY.",
			},
			"api_prefix": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Phala Cloud API base URL. Can also be set by PHALA_CLOUD_API_PREFIX.",
			},
			"api_version": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Phala API version sent in X-Phala-Version header.",
			},
			"timeout_seconds": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "HTTP timeout in seconds.",
			},
		},
	}
}

func (p *phalaProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config phalaProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.APIKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Unknown API Key",
			"The provider cannot create a client because api_key is unknown.",
		)
		return
	}

	apiKey := nonEmpty(
		stringFromTF(config.APIKey),
		os.Getenv("PHALA_CLOUD_API_KEY"),
	)
	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing API Key",
			"Set api_key in the provider block or PHALA_CLOUD_API_KEY in the environment.",
		)
		return
	}

	apiPrefix := nonEmpty(
		stringFromTF(config.APIPrefix),
		os.Getenv("PHALA_CLOUD_API_PREFIX"),
		DefaultAPIPrefix,
	)

	apiVersion := nonEmpty(
		stringFromTF(config.APIVersion),
		DefaultAPIVersion,
	)

	timeoutSec := int64(DefaultTimeoutSec)
	if !config.TimeoutSeconds.IsNull() && !config.TimeoutSeconds.IsUnknown() {
		timeoutSec = config.TimeoutSeconds.ValueInt64()
		if timeoutSec <= 0 {
			resp.Diagnostics.AddError("Invalid timeout_seconds", "timeout_seconds must be greater than 0.")
			return
		}
	}

	providerHTTPClient, err := newProviderHTTPClient(apiPrefix, apiKey)
	if err != nil {
		resp.Diagnostics.AddError("Invalid API request rate", err.Error())
		return
	}
	client, err := phala.NewClient(
		phala.WithHTTPClient(providerHTTPClient),
		phala.WithBaseURL(apiPrefix),
		phala.WithAPIKey(apiKey),
		phala.WithAPIVersion(apiVersion),
		phala.WithTimeout(time.Duration(timeoutSec)*time.Second),
		phala.WithUserAgent(clientUserAgent(p.version, req.TerraformVersion)),
	)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create API client", err.Error())
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *phalaProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAccountDataSource,
		NewBillingBalanceDataSource,
		NewWorkspaceDataSource,
		NewSizesDataSource,
		NewRegionsDataSource,
		NewImagesDataSource,
		NewNodesDataSource,
		NewAttestationDataSource,
		NewAppPreflightDataSource,
	}
}

func (p *phalaProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAppResource,
		NewAppInstanceResource,
		NewAppPreflightResource,
		NewCVMPowerResource,
		NewCVMEnvResource,
		NewSSHKeyResource,
	}
}

func stringFromTF(v types.String) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return v.ValueString()
}

func nonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// Package provider implements the Bazarr Terraform/OpenTofu provider.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/mcfitz2/terraform-provider-bazarr/internal/client"
)

var _ provider.Provider = &bazarrProvider{}

type bazarrProvider struct {
	version string
}

type providerModel struct {
	URL    types.String `tfsdk:"url"`
	APIKey types.String `tfsdk:"api_key"`
}

// New returns a provider factory.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &bazarrProvider{version: version} }
}

func (p *bazarrProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "bazarr"
	resp.Version = p.version
}

func (p *bazarrProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage the settings of a Bazarr instance through its /api/system/settings API.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				Optional:    true,
				Description: "Bazarr root URL including any URL base, for example http://bazarr.bazarr.svc.cluster.local:6767. Without /api. Can also be set with BAZARR_URL.",
			},
			"api_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Bazarr API key (Settings > General > Security). Can also be set with BAZARR_API_KEY.",
			},
		},
	}
}

func (p *bazarrProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	url := os.Getenv("BAZARR_URL")
	if !cfg.URL.IsNull() && !cfg.URL.IsUnknown() {
		url = cfg.URL.ValueString()
	}
	key := os.Getenv("BAZARR_API_KEY")
	if !cfg.APIKey.IsNull() && !cfg.APIKey.IsUnknown() {
		key = cfg.APIKey.ValueString()
	}
	if url == "" {
		resp.Diagnostics.AddAttributeError(path.Root("url"), "Missing Bazarr URL", "Set url in the provider block or BAZARR_URL.")
	}
	if key == "" {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "Missing Bazarr API key", "Set api_key in the provider block or BAZARR_API_KEY.")
	}
	if resp.Diagnostics.HasError() {
		return
	}
	c := client.New(url, key)
	resp.ResourceData = c
	resp.DataSourceData = c
}

func (p *bazarrProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newSonarrSettingsResource,
		newRadarrSettingsResource,
		newPlexSettingsResource,
		newGeneralSettingsResource,
		newLanguagesResource,
	}
}

func (p *bazarrProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

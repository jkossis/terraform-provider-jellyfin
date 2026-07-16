// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/jkossis/terraform-provider-jellyfin/internal/client"
)

const (
	providerTypeName    = "jellyfin"
	typeNamePrefix      = providerTypeName
	jellyfinEndpointEnv = "JELLYFIN_ENDPOINT"
	jellyfinUsernameEnv = "JELLYFIN_USERNAME"
	jellyfinPasswordEnv = "JELLYFIN_PASSWORD"
)

// Ensure JellyfinProvider satisfies various provider interfaces.
var _ provider.Provider = &JellyfinProvider{}

// JellyfinProvider defines the provider implementation.
type JellyfinProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// JellyfinProviderModel describes the provider data model.
type JellyfinProviderModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
}

type providerConfig struct {
	endpoint string
	username string
	password string
}

type providerStringConfigSource struct {
	value       types.String
	attribute   string
	envVar      string
	displayName string
}

func (p *JellyfinProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = providerTypeName
	resp.Version = p.version
}

func (p *JellyfinProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Terraform provider for managing Jellyfin resources via the Jellyfin API. " +
			"The provider authenticates using username and password credentials.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "The Jellyfin server URL (e.g., http://localhost:8096). Can also be set via the " + jellyfinEndpointEnv + " environment variable.",
				Optional:            true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "The Jellyfin username for authentication. Can also be set via the " + jellyfinUsernameEnv + " environment variable.",
				Optional:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "The Jellyfin password for authentication. Can also be set via the " + jellyfinPasswordEnv + " environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *JellyfinProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data JellyfinProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	config, diags := providerConfigFrom(data, os.Getenv)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	jellyfinClient, err := client.NewClientWithAuth(ctx, config.endpoint, config.username, config.password)
	if err != nil {
		resp.Diagnostics.AddError(
			"Failed to Authenticate with Jellyfin",
			"The provider failed to authenticate with the Jellyfin server. "+
				"Please verify your credentials and ensure the Jellyfin server is accessible. "+
				"Error: "+err.Error(),
		)
		return
	}

	resp.DataSourceData = jellyfinClient
	resp.ResourceData = jellyfinClient
}

func providerConfigFrom(data JellyfinProviderModel, lookupEnv func(string) string) (providerConfig, diag.Diagnostics) {
	var diags diag.Diagnostics

	config := providerConfig{
		endpoint: stringConfigValue(providerStringConfigSource{
			value:       data.Endpoint,
			attribute:   "endpoint",
			envVar:      jellyfinEndpointEnv,
			displayName: "Jellyfin Endpoint",
		}, lookupEnv, &diags),
		username: stringConfigValue(providerStringConfigSource{
			value:       data.Username,
			attribute:   "username",
			envVar:      jellyfinUsernameEnv,
			displayName: "Jellyfin Username",
		}, lookupEnv, &diags),
		password: stringConfigValue(providerStringConfigSource{
			value:       data.Password,
			attribute:   "password",
			envVar:      jellyfinPasswordEnv,
			displayName: "Jellyfin Password",
		}, lookupEnv, &diags),
	}

	return config, diags
}

func stringConfigValue(source providerStringConfigSource, lookupEnv func(string) string, diags *diag.Diagnostics) string {
	if source.value.IsUnknown() {
		diags.AddAttributeError(
			path.Root(source.attribute),
			"Unknown "+source.displayName,
			"The "+source.attribute+" provider attribute must be known and nonempty.",
		)
		return ""
	}

	if !source.value.IsNull() {
		value := source.value.ValueString()
		if value != "" {
			return value
		}
		addMissingProviderConfigDiagnostic(source, diags)
		return value
	}

	value := lookupEnv(source.envVar)
	if value == "" {
		addMissingProviderConfigDiagnostic(source, diags)
	}
	return value
}

func addMissingProviderConfigDiagnostic(source providerStringConfigSource, diags *diag.Diagnostics) {
	diags.AddAttributeError(
		path.Root(source.attribute),
		"Missing "+source.displayName,
		"Set the "+source.attribute+" provider attribute or the "+source.envVar+" environment variable.",
	)
}

func (p *JellyfinProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAPIKeyResource,
	}
}

func (p *JellyfinProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAPIKeyDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &JellyfinProvider{
			version: version,
		}
	}
}

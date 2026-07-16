// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/jkossis/terraform-provider-jellyfin/internal/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &APIKeyDataSource{}

func NewAPIKeyDataSource() datasource.DataSource {
	return &APIKeyDataSource{}
}

// APIKeyDataSource defines the data source implementation.
type APIKeyDataSource struct {
	client *client.Client
}

// APIKeyDataSourceModel describes the data source data model.
type APIKeyDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	AppName     types.String `tfsdk:"app_name"`
	AccessToken types.String `tfsdk:"access_token"`
	DateCreated types.String `tfsdk:"date_created"`
}

func (d *APIKeyDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = typeNamePrefix + "_api_key"
}

func (d *APIKeyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves information about a Jellyfin API key.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Sensitive:           false,
				MarkdownDescription: "The numeric Jellyfin API key ID.",
			},
			"app_name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The name of the application. Exactly one of app_name or access_token must be provided.",
			},
			"access_token": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "The API key token. Exactly one of app_name or access_token must be provided.",
			},
			"date_created": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The date and time when the API key was created.",
			},
		},
	}
}

func (d *APIKeyDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = client
}

func (d *APIKeyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data APIKeyDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	selector, diags := apiKeyDataSourceSelector(data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var key *client.APIKey
	var err error

	if selector == "access_token" {
		key, err = d.client.GetKeyByAccessToken(ctx, data.AccessToken.ValueString())
	} else {
		key, err = d.client.FindKeyByAppName(ctx, data.AppName.ValueString())
	}

	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read API key: %s", err))
		return
	}

	if key == nil {
		resp.Diagnostics.AddError(
			"API Key Not Found",
			"The specified API key was not found.",
		)
		return
	}

	data = apiKeyDataSourceModel(key)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func apiKeyDataSourceSelector(data APIKeyDataSourceModel) (string, diag.Diagnostics) {
	var diags diag.Diagnostics
	if stringSelectorEmpty(data.AppName) {
		diags.AddAttributeError(path.Root("app_name"), "Invalid API Key Selector", "The app_name selector must be nonempty when set.")
	}
	if stringSelectorEmpty(data.AccessToken) {
		diags.AddAttributeError(path.Root("access_token"), "Invalid API Key Selector", "The access_token selector must be nonempty when set.")
	}
	if diags.HasError() {
		return "", diags
	}

	hasAppName := stringSelectorProvided(data.AppName)
	hasAccessToken := stringSelectorProvided(data.AccessToken)

	if hasAppName == hasAccessToken {
		detail := "Set exactly one nonempty selector."
		if hasAppName {
			detail = "Only one nonempty selector may be set."
		}
		diags.AddAttributeError(path.Root("app_name"), "Invalid API Key Selectors", detail)
		diags.AddAttributeError(path.Root("access_token"), "Invalid API Key Selectors", detail)
		return "", diags
	}

	if hasAppName {
		return "app_name", diags
	}
	return "access_token", diags
}

func stringSelectorProvided(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown() && value.ValueString() != ""
}

func stringSelectorEmpty(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown() && value.ValueString() == ""
}

func apiKeyDataSourceModel(key *client.APIKey) APIKeyDataSourceModel {
	return APIKeyDataSourceModel{
		ID:          types.StringValue(strconv.FormatInt(key.Id, 10)),
		AppName:     types.StringValue(key.AppName),
		AccessToken: types.StringValue(key.AccessToken),
		DateCreated: types.StringValue(key.DateCreated),
	}
}

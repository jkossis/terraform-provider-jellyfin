// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestJellyfinProvider_Metadata(t *testing.T) {
	p := &JellyfinProvider{version: "test"}
	req := provider.MetadataRequest{}
	resp := &provider.MetadataResponse{}

	p.Metadata(context.Background(), req, resp)

	if resp.TypeName != "jellyfin" {
		t.Errorf("Expected TypeName 'jellyfin', got %s", resp.TypeName)
	}

	if resp.TypeName != providerTypeName {
		t.Errorf("Expected TypeName to match providerTypeName %q, got %q", providerTypeName, resp.TypeName)
	}

	if resp.Version != "test" {
		t.Errorf("Expected Version 'test', got %s", resp.Version)
	}
}

func TestJellyfinProvider_Schema(t *testing.T) {
	p := &JellyfinProvider{}
	req := provider.SchemaRequest{}
	resp := &provider.SchemaResponse{}

	p.Schema(context.Background(), req, resp)

	// Check that schema has expected attributes
	if resp.Schema.Attributes == nil {
		t.Fatal("Expected schema attributes to be defined")
	}

	// Check endpoint attribute
	endpointAttr, ok := resp.Schema.Attributes["endpoint"]
	if !ok {
		t.Error("Expected 'endpoint' attribute in schema")
	} else {
		if !endpointAttr.IsOptional() {
			t.Error("Expected 'endpoint' attribute to be optional")
		}
		if !containsMarkdownDescription(endpointAttr, jellyfinEndpointEnv) {
			t.Errorf("Expected 'endpoint' description to mention %s", jellyfinEndpointEnv)
		}
	}

	// Check username attribute
	usernameAttr, ok := resp.Schema.Attributes["username"]
	if !ok {
		t.Error("Expected 'username' attribute in schema")
	} else {
		if !usernameAttr.IsOptional() {
			t.Error("Expected 'username' attribute to be optional")
		}
		if !containsMarkdownDescription(usernameAttr, jellyfinUsernameEnv) {
			t.Errorf("Expected 'username' description to mention %s", jellyfinUsernameEnv)
		}
	}

	// Check password attribute
	passwordAttr, ok := resp.Schema.Attributes["password"]
	if !ok {
		t.Error("Expected 'password' attribute in schema")
	} else {
		if !passwordAttr.IsOptional() {
			t.Error("Expected 'password' attribute to be optional")
		}
		if !passwordAttr.IsSensitive() {
			t.Error("Expected 'password' attribute to be sensitive")
		}
		if !containsMarkdownDescription(passwordAttr, jellyfinPasswordEnv) {
			t.Errorf("Expected 'password' description to mention %s", jellyfinPasswordEnv)
		}
	}

	// Check schema has a description
	if resp.Schema.MarkdownDescription == "" {
		t.Error("Expected schema to have a markdown description")
	}
}

func TestJellyfinProvider_Resources(t *testing.T) {
	p := &JellyfinProvider{}
	resources := p.Resources(context.Background())

	if len(resources) != 1 {
		t.Errorf("Expected 1 resource, got %d", len(resources))
	}

	// Verify the resource can be instantiated
	r := resources[0]()
	if r == nil {
		t.Error("Expected resource to be instantiated")
	}
}

func TestJellyfinProvider_Resources_exposesExpectedTerraformNames(t *testing.T) {
	p := &JellyfinProvider{}

	// When
	resources := p.Resources(context.Background())

	// Then
	if len(resources) != 1 {
		t.Fatalf("Expected 1 resource, got %d", len(resources))
	}

	resp := &resource.MetadataResponse{}
	resources[0]().Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: typeNamePrefix}, resp)
	if resp.TypeName != "jellyfin_api_key" {
		t.Fatalf("Expected resource type jellyfin_api_key, got %q", resp.TypeName)
	}
}

func TestJellyfinProvider_DataSources(t *testing.T) {
	p := &JellyfinProvider{}
	dataSources := p.DataSources(context.Background())

	if len(dataSources) != 1 {
		t.Errorf("Expected 1 data source, got %d", len(dataSources))
	}

	// Verify the data source can be instantiated
	ds := dataSources[0]()
	if ds == nil {
		t.Error("Expected data source to be instantiated")
	}
}

func TestJellyfinProvider_DataSources_exposesExpectedTerraformNames(t *testing.T) {
	p := &JellyfinProvider{}

	// When
	dataSources := p.DataSources(context.Background())

	// Then
	if len(dataSources) != 1 {
		t.Fatalf("Expected 1 data source, got %d", len(dataSources))
	}

	resp := &datasource.MetadataResponse{}
	dataSources[0]().Metadata(context.Background(), datasource.MetadataRequest{ProviderTypeName: typeNamePrefix}, resp)
	if resp.TypeName != "jellyfin_api_key" {
		t.Fatalf("Expected data source type jellyfin_api_key, got %q", resp.TypeName)
	}
}

func TestJellyfinProvider_doesNotExposeFunctionsSurface(t *testing.T) {
	// Given
	p := &JellyfinProvider{}

	// When
	_, exposesFunctions := any(p).(interface {
		Functions(context.Context) []func() function.Function
	})

	// Then
	if exposesFunctions {
		t.Fatal("Expected provider not to expose a functions surface")
	}
}

func TestProviderConfigFrom_prefersConfigOverEnvironment(t *testing.T) {
	// Given
	data := JellyfinProviderModel{
		Endpoint: types.StringValue("http://config.example"),
		Username: types.StringValue("config-user"),
		Password: types.StringValue("config-password"),
	}

	// When
	config, diags := providerConfigFrom(data, func(name string) string {
		return map[string]string{
			jellyfinEndpointEnv: "http://env.example",
			jellyfinUsernameEnv: "env-user",
			jellyfinPasswordEnv: "env-password",
		}[name]
	})

	// Then
	if diags.HasError() {
		t.Fatalf("Expected no diagnostics, got %v", diags)
	}
	if config.endpoint != "http://config.example" {
		t.Fatalf("Expected configured endpoint, got %q", config.endpoint)
	}
	if config.username != "config-user" {
		t.Fatalf("Expected configured username, got %q", config.username)
	}
	if config.password != "config-password" {
		t.Fatalf("Expected configured password, got %q", config.password)
	}
}

func TestProviderConfigFrom_usesEnvironmentWhenConfigMissing(t *testing.T) {
	// Given
	data := JellyfinProviderModel{
		Endpoint: types.StringNull(),
		Username: types.StringNull(),
		Password: types.StringNull(),
	}

	// When
	config, diags := providerConfigFrom(data, func(name string) string {
		return map[string]string{
			jellyfinEndpointEnv: "http://env.example",
			jellyfinUsernameEnv: "env-user",
			jellyfinPasswordEnv: "env-password",
		}[name]
	})

	// Then
	if diags.HasError() {
		t.Fatalf("Expected no diagnostics, got %v", diags)
	}
	if config.endpoint != "http://env.example" {
		t.Fatalf("Expected environment endpoint, got %q", config.endpoint)
	}
	if config.username != "env-user" {
		t.Fatalf("Expected environment username, got %q", config.username)
	}
	if config.password != "env-password" {
		t.Fatalf("Expected environment password, got %q", config.password)
	}
}

func TestProviderConfigFrom_reportsAttributeDiagnosticsWhenConfigEmpty(t *testing.T) {
	// Given
	data := JellyfinProviderModel{
		Endpoint: types.StringValue(""),
		Username: types.StringValue(""),
		Password: types.StringValue(""),
	}

	// When
	_, diags := providerConfigFrom(data, func(name string) string {
		return map[string]string{
			jellyfinEndpointEnv: "http://env.example",
			jellyfinUsernameEnv: "env-user",
			jellyfinPasswordEnv: "env-password",
		}[name]
	})

	// Then
	if !diags.HasError() {
		t.Fatal("Expected missing provider config diagnostics")
	}
	assertDiagnosticPath(t, diags, path.Root("endpoint"))
	assertDiagnosticPath(t, diags, path.Root("username"))
	assertDiagnosticPath(t, diags, path.Root("password"))
}

func TestProviderConfigFrom_reportsAttributeDiagnosticsWhenConfigUnknown(t *testing.T) {
	data := JellyfinProviderModel{
		Endpoint: types.StringUnknown(),
		Username: types.StringUnknown(),
		Password: types.StringUnknown(),
	}

	_, diags := providerConfigFrom(data, func(name string) string {
		return "environment-value"
	})

	if !diags.HasError() {
		t.Fatal("Expected unknown provider config diagnostics")
	}
	assertDiagnosticPath(t, diags, path.Root("endpoint"))
	assertDiagnosticPath(t, diags, path.Root("username"))
	assertDiagnosticPath(t, diags, path.Root("password"))
}

func TestAddMissingProviderConfigDiagnostic_usesAttributePath(t *testing.T) {
	// Given
	diagnostics := diag.Diagnostics{}

	// When
	addMissingProviderConfigDiagnostic(providerStringConfigSource{
		attribute:   "password",
		envVar:      jellyfinPasswordEnv,
		displayName: "Jellyfin Password",
	}, &diagnostics)

	// Then
	if !diagnostics.HasError() {
		t.Fatal("Expected missing provider config diagnostic")
	}

	if len(diagnostics.Errors()) != 1 {
		t.Fatalf("Expected 1 diagnostic, got %d", len(diagnostics.Errors()))
	}

	diagnosticPath, ok := diagnostics.Errors()[0].(interface{ Path() path.Path })
	if !ok {
		t.Fatal("Expected diagnostic to expose an attribute path")
	}

	if diagnosticPath.Path().String() != "password" {
		t.Fatalf("Expected diagnostic path password, got %q", diagnosticPath.Path().String())
	}
}

type markdownDescriber interface {
	GetMarkdownDescription() string
}

func containsMarkdownDescription(attribute markdownDescriber, substring string) bool {
	return strings.Contains(attribute.GetMarkdownDescription(), substring)
}

func assertDiagnosticPath(t *testing.T, diagnostics diag.Diagnostics, expected path.Path) {
	t.Helper()

	for _, diagnostic := range diagnostics {
		withPath, ok := diagnostic.(diag.DiagnosticWithPath)
		if ok && withPath.Path().Equal(expected) {
			return
		}
	}

	t.Fatalf("Expected diagnostic path %s, got %v", expected, diagnostics)
}

func TestNew(t *testing.T) {
	factory := New("1.0.0")
	if factory == nil {
		t.Fatal("Expected factory function to be returned")
	}

	p := factory()
	if p == nil {
		t.Fatal("Expected provider to be instantiated")
	}

	// Verify the version is set correctly
	jp, ok := p.(*JellyfinProvider)
	if !ok {
		t.Fatal("Expected provider to be *JellyfinProvider")
	}

	if jp.version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got %s", jp.version)
	}
}

func TestNew_differentVersions(t *testing.T) {
	testCases := []struct {
		version string
	}{
		{"dev"},
		{"test"},
		{"0.1.0"},
		{"1.2.3"},
	}

	for _, tc := range testCases {
		t.Run(tc.version, func(t *testing.T) {
			factory := New(tc.version)
			p, ok := factory().(*JellyfinProvider)
			if !ok {
				t.Fatal("Expected provider to be *JellyfinProvider")
			}
			if p.version != tc.version {
				t.Errorf("Expected version %q, got %q", tc.version, p.version)
			}
		})
	}
}

// SPDX-License-Identifier: Apache-2.0

// Package provider holds the OpenTofu provider for Alert Board: its settings, the resources and the
// data sources for sources, Heartbeats and channels.
package provider

import (
	"context"
	"net/http"
	"net/url"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

const typeName = "alertboard"

// alertboard is the provider.
type alertboard struct {
	version string
}

// New returns the constructor that the plugin server calls.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &alertboard{version: version} }
}

type settings struct {
	Endpoint       types.String `tfsdk:"endpoint"`
	Token          types.String `tfsdk:"token"`
	OrganizationID types.String `tfsdk:"organization_id"`
}

// Metadata implements provider.Provider.
func (p *alertboard) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName, resp.Version = typeName, p.version
}

// Schema implements provider.Provider.
func (p *alertboard) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the sources, Heartbeats and Telegram channels of one Alert Board organization.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "Address of the Alert Board API, with http or https. Falls back to ALERTBOARD_ENDPOINT.",
			},
			"token": schema.StringAttribute{
				Optional: true, Sensitive: true,
				Description: "API token with the scope manage. Falls back to ALERTBOARD_TOKEN.",
			},
			"organization_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the organization, a UUID. Falls back to ALERTBOARD_ORGANIZATION_ID.",
			},
		},
	}
}

// setting returns the configured value, or the one of the environment variable.
func setting(diags *diag.Diagnostics, name, variable string, value types.String) string {
	at := path.Root(name)
	switch {
	case value.IsUnknown():
		diags.AddAttributeError(at, "Unknown "+name,
			"The value of "+name+" is not known yet, because it depends on something that is not created. Use a value that is known before the plan, or set "+variable+".")
		return ""
	case !value.IsNull():
		if value.ValueString() == "" {
			diags.AddAttributeError(at, "Empty "+name, "Set "+name+" to a value, or remove it and set "+variable+".")
		}
		return value.ValueString()
	}
	found := os.Getenv(variable)
	if found == "" {
		diags.AddAttributeError(at, "Missing "+name, "Set "+name+" in the provider block, or the environment variable "+variable+".")
	}
	return found
}

func validEndpoint(value string) bool {
	u, err := url.Parse(value)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" &&
		u.User == nil && u.RawQuery == "" && u.Fragment == ""
}

// Configure implements provider.Provider.
func (p *alertboard) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var s settings
	resp.Diagnostics.Append(req.Config.Get(ctx, &s)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := setting(&resp.Diagnostics, "endpoint", "ALERTBOARD_ENDPOINT", s.Endpoint)
	token := setting(&resp.Diagnostics, "token", "ALERTBOARD_TOKEN", s.Token)
	organization := setting(&resp.Diagnostics, "organization_id", "ALERTBOARD_ORGANIZATION_ID", s.OrganizationID)
	if endpoint != "" && !validEndpoint(endpoint) {
		resp.Diagnostics.AddAttributeError(path.Root("endpoint"), "Invalid endpoint",
			"The endpoint is an address such as https://api.example.com, without a user, a query or a fragment.")
	}
	organizationID, err := client.ParseID(organization)
	if organization != "" && err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("organization_id"), "Invalid organization_id", "The ID of an organization is a UUID.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	api, err := client.New(client.Options{
		Endpoint: endpoint, Token: token, OrganizationID: organizationID,
		UserAgent: "terraform-provider-alertboard/" + p.version,
	})
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("endpoint"), "Invalid endpoint", err.Error())
		return
	}
	// With a wrong organization every read answers 404, and all resources would drop out of the
	// state. So the settings have to work before the first read.
	if err := api.Check(ctx); err != nil {
		refused(&resp.Diagnostics, err)
		return
	}
	resp.ResourceData, resp.DataSourceData = api, api
}

// refused explains why the first request failed, on the setting that causes it.
func refused(diags *diag.Diagnostics, err error) {
	switch client.StatusOf(err) {
	case http.StatusUnauthorized:
		diags.AddAttributeError(path.Root("token"), "Alert Board does not accept the token",
			"The token is wrong or revoked. Create one with the scope manage on the page API tokens.\n\n"+err.Error())
	case http.StatusForbidden:
		diags.AddAttributeError(path.Root("token"), "The token may not manage the setup",
			"The provider needs an API token with the scope manage. A token with the scope read or judge is not enough.\n\n"+err.Error())
	case http.StatusNotFound:
		diags.AddAttributeError(path.Root("organization_id"), "Alert Board does not find the organization",
			"The token belongs to another organization, organization_id is wrong, or the endpoint is not the API of Alert Board.\n\n"+err.Error())
	default:
		diags.AddAttributeError(path.Root("endpoint"), "Alert Board does not answer as expected", err.Error())
	}
}

// Resources implements provider.Provider.
func (p *alertboard) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		func() resource.Resource { return &sourceResource{} },
		func() resource.Resource { return &heartbeatResource{} },
		func() resource.Resource { return &channelResource{} },
	}
}

// DataSources implements provider.Provider.
func (p *alertboard) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		func() datasource.DataSource { return &sourceData{} },
		func() datasource.DataSource { return &heartbeatData{} },
		func() datasource.DataSource { return &channelData{} },
	}
}

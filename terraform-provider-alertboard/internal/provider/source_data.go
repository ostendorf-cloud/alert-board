// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

type sourceData struct{ lookup }

type sourceDataModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Kind            types.String `tfsdk:"kind"`
	Notify          types.Bool   `tfsdk:"notify"`
	StaleAfterHours types.Int64  `tfsdk:"stale_after_hours"`
	IntakeURL       types.String `tfsdk:"intake_url"`
	LastDeliveryAt  types.String `tfsdk:"last_delivery_at"`
	SecretSet       types.Bool   `tfsdk:"secret_set"`
	SecretRenewedAt types.String `tfsdk:"secret_renewed_at"`
	CreatedAt       types.String `tfsdk:"created_at"`
}

// Metadata implements datasource.DataSource.
func (d *sourceData) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = typeName + "_source"
}

// Schema implements datasource.DataSource.
func (d *sourceData) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a source by its ID or its name.",
		Attributes: withLookup("source", map[string]schema.Attribute{
			"kind":              text("Program that delivers, alertmanager or uptime_kuma."),
			"notify":            flag("Whether alerts of the source send messages."),
			"stale_after_hours": number("Hours after which an alert that is not repeated ends as stale."),
			"intake_url":        text("Address that the source delivers to."),
			"last_delivery_at":  text("Time of the last delivery. Null while the source never delivered."),
			"secret_set":        flag("Whether a token is stored."),
			"secret_renewed_at": text("Time when the token was last replaced. Null when no replacement is known."),
			"created_at":        text("Time of the creation."),
		}),
	}
}

// Read implements datasource.DataSource.
func (d *sourceData) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m sourceDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f := finder[client.Source]{
		kind: "source", get: d.api.GetSource, list: d.api.ListSources,
		key: func(s client.Source) (client.ID, string) { return s.Id, s.Name },
	}
	s, ok := f.find(ctx, &resp.Diagnostics, m.ID, m.Name)
	if !ok {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, sourceDataModel{
		ID: types.StringValue(s.Id.String()), Name: types.StringValue(s.Name), Kind: types.StringValue(string(s.Kind)),
		Notify: types.BoolValue(s.Notify), StaleAfterHours: types.Int64Value(int64(s.StaleAfterHours)),
		IntakeURL: types.StringValue(s.IntakeUrl), LastDeliveryAt: optionalTimestamp(s.LastDeliveryAt),
		SecretSet: types.BoolValue(s.SecretSet), SecretRenewedAt: optionalTimestamp(s.SecretRenewedAt),
		CreatedAt: timestamp(s.CreatedAt),
	})...)
}

// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

type heartbeatData struct{ lookup }

type heartbeatDataModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	IntervalSeconds types.Int64  `tfsdk:"interval_seconds"`
	GraceSeconds    types.Int64  `tfsdk:"grace_seconds"`
	State           types.String `tfsdk:"state"`
	LastPingAt      types.String `tfsdk:"last_ping_at"`
	DeadlineAt      types.String `tfsdk:"deadline_at"`
	SecretSet       types.Bool   `tfsdk:"secret_set"`
	SecretRenewedAt types.String `tfsdk:"secret_renewed_at"`
	CreatedAt       types.String `tfsdk:"created_at"`
}

// Metadata implements datasource.DataSource.
func (d *heartbeatData) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = typeName + "_heartbeat"
}

// Schema implements datasource.DataSource.
func (d *heartbeatData) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a Heartbeat by its ID or its name.",
		Attributes: withLookup("Heartbeat", map[string]schema.Attribute{
			"interval_seconds":  number("Seconds between two pings."),
			"grace_seconds":     number("Seconds that a ping may be late."),
			"state":             text("State: waiting, up, down or paused."),
			"last_ping_at":      text("Time of the last ping. Null before the first one."),
			"deadline_at":       text("Time after which the next ping counts as missed. Null while none is expected."),
			"secret_set":        flag("Whether a ping address is stored."),
			"secret_renewed_at": text("Time when the ping address was last replaced. Null when no replacement is known."),
			"created_at":        text("Time of the creation."),
		}),
	}
}

// Read implements datasource.DataSource.
func (d *heartbeatData) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m heartbeatDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f := finder[client.Heartbeat]{
		kind: "Heartbeat", get: d.api.GetHeartbeat, list: d.api.ListHeartbeats,
		key: func(h client.Heartbeat) (client.ID, string) { return h.Id, h.Name },
	}
	h, ok := f.find(ctx, &resp.Diagnostics, m.ID, m.Name)
	if !ok {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, heartbeatDataModel{
		ID: types.StringValue(h.Id.String()), Name: types.StringValue(h.Name),
		IntervalSeconds: types.Int64Value(int64(h.IntervalSeconds)), GraceSeconds: types.Int64Value(int64(h.GraceSeconds)),
		State: types.StringValue(string(h.State)), LastPingAt: optionalTimestamp(h.LastPingAt), DeadlineAt: optionalTimestamp(h.DeadlineAt),
		SecretSet: types.BoolValue(h.SecretSet), SecretRenewedAt: optionalTimestamp(h.SecretRenewedAt),
		CreatedAt: timestamp(h.CreatedAt),
	})...)
}

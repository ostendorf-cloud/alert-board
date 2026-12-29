// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

type channelData struct{ lookup }

type channelDataModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Kind            types.String `tfsdk:"kind"`
	ChatID          types.String `tfsdk:"chat_id"`
	Language        types.String `tfsdk:"language"`
	LastError       types.String `tfsdk:"last_error"`
	LastErrorAt     types.String `tfsdk:"last_error_at"`
	SecretSet       types.Bool   `tfsdk:"secret_set"`
	SecretRenewedAt types.String `tfsdk:"secret_renewed_at"`
	CreatedAt       types.String `tfsdk:"created_at"`
}

// Metadata implements datasource.DataSource.
func (d *channelData) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = typeName + "_channel"
}

// Schema implements datasource.DataSource.
func (d *channelData) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a channel by its ID or its name.",
		Attributes: withLookup("channel", map[string]schema.Attribute{
			"kind":              text("Kind of the channel, always telegram."),
			"chat_id":           text("ID of the Telegram chat."),
			"language":          text("Language of the messages, en-US or de-DE."),
			"last_error":        text("Why the newest message that failed did not arrive. Null without a failure."),
			"last_error_at":     text("Time of that failure."),
			"secret_set":        flag("Whether a bot token is stored."),
			"secret_renewed_at": text("Time when a request last sent a new bot token. Null when no replacement is known."),
			"created_at":        text("Time of the creation."),
		}),
	}
}

// Read implements datasource.DataSource.
func (d *channelData) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m channelDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f := finder[client.Channel]{
		kind: "channel", get: d.api.GetChannel, list: d.api.ListChannels,
		key: func(c client.Channel) (client.ID, string) { return c.Id, c.Name },
	}
	c, ok := f.find(ctx, &resp.Diagnostics, m.ID, m.Name)
	if !ok {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, channelDataModel{
		ID: types.StringValue(c.Id.String()), Name: types.StringValue(c.Name), Kind: types.StringValue(string(c.Kind)),
		ChatID: types.StringValue(c.ChatId), Language: types.StringValue(string(c.Language)),
		LastError: types.StringPointerValue(c.LastError), LastErrorAt: optionalTimestamp(c.LastErrorAt),
		SecretSet: types.BoolValue(c.SecretSet), SecretRenewedAt: optionalTimestamp(c.SecretRenewedAt),
		CreatedAt: timestamp(c.CreatedAt),
	})...)
}

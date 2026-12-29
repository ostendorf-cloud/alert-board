// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

type channelResource struct{ managed }

type channelModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	ChatID          types.String `tfsdk:"chat_id"`
	Language        types.String `tfsdk:"language"`
	BotToken        types.String `tfsdk:"bot_token_wo"`
	BotTokenVersion types.Int64  `tfsdk:"bot_token_wo_version"`
	CreatedAt       types.String `tfsdk:"created_at"`
}

// take copies the entry of the server. The version of the secret exists only in OpenTofu.
func (m *channelModel) take(c client.Channel) {
	m.ID = types.StringValue(c.Id.String())
	m.Name = types.StringValue(c.Name)
	m.ChatID = types.StringValue(c.ChatId)
	m.Language = types.StringValue(string(c.Language))
	m.CreatedAt = timestamp(c.CreatedAt)
}

// Metadata implements resource.Resource.
func (r *channelResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = typeName + "_channel"
}

// Schema implements resource.Resource.
func (r *channelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A Telegram chat that gets the messages of Alert Board.",
		Attributes: map[string]schema.Attribute{
			"id":      computed("ID of the channel."),
			"name":    schema.StringAttribute{Required: true, Validators: nameRules(), Description: "Name of the channel, 1 to 80 characters."},
			"chat_id": schema.StringAttribute{Required: true, Validators: chatIDRules(), Description: "ID of the Telegram chat, 1 to 64 characters."},
			"language": schema.StringAttribute{
				Required:    true,
				Validators:  []validator.String{stringvalidator.OneOf(string(client.EnUS), string(client.DeDE))},
				Description: "Language of the messages, en-US or de-DE.",
			},
			"bot_token_wo":         secretValue("Token of the Telegram bot."),
			"bot_token_wo_version": secretVersion("bot_token_wo"),
			"created_at":           computed("Time of the creation."),
		},
	}
}

// Create implements resource.Resource.
func (r *channelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config channelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	made, err := r.api.CreateChannel(ctx, client.ChannelCreate{
		Name: plan.Name.ValueString(), ChatId: plan.ChatID.ValueString(),
		Language: client.Language(plan.Language.ValueString()), BotToken: config.BotToken.ValueStringPointer(),
	})
	if err != nil {
		createFailed(&resp.Diagnostics, "channel", plan.Name.ValueString(), "bot_token_wo", err)
		return
	}
	plan.take(made)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read implements resource.Resource.
func (r *channelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state channelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	id := idOf(&resp.Diagnostics, state.ID)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.api.GetChannel(ctx, id)
	if missing(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Cannot read the channel", err.Error())
		return
	}
	state.take(found)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Update implements resource.Resource.
func (r *channelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config channelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	id := idOf(&resp.Diagnostics, state.ID)
	if resp.Diagnostics.HasError() {
		return
	}
	// One request holds the fields and the secret, so either all of it is stored or nothing.
	found, err := r.api.UpdateChannel(ctx, id, client.ChannelUpdate{
		Name:     changed(!plan.Name.Equal(state.Name), plan.Name.ValueString()),
		ChatId:   changed(!plan.ChatID.Equal(state.ChatID), plan.ChatID.ValueString()),
		Language: changed(!plan.Language.Equal(state.Language), client.Language(plan.Language.ValueString())),
		BotToken: changed(!plan.BotTokenVersion.Equal(state.BotTokenVersion), config.BotToken.ValueString()),
	})
	if err != nil {
		updateFailed(&resp.Diagnostics, "channel", err)
		return
	}
	plan.take(found)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Delete implements resource.Resource.
func (r *channelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state channelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	id := idOf(&resp.Diagnostics, state.ID)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteChannel(ctx, id); err != nil && !missing(err) {
		resp.Diagnostics.AddError("Cannot delete the channel", err.Error())
	}
}

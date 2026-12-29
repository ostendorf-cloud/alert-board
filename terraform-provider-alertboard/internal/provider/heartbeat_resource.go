// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

type heartbeatResource struct{ managed }

type heartbeatModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	IntervalSeconds types.Int64  `tfsdk:"interval_seconds"`
	GraceSeconds    types.Int64  `tfsdk:"grace_seconds"`
	Token           types.String `tfsdk:"token_wo"`
	TokenVersion    types.Int64  `tfsdk:"token_wo_version"`
	CreatedAt       types.String `tfsdk:"created_at"`
}

// take copies the entry of the server. The version of the secret exists only in OpenTofu.
func (m *heartbeatModel) take(h client.Heartbeat) {
	m.ID = types.StringValue(h.Id.String())
	m.Name = types.StringValue(h.Name)
	m.IntervalSeconds = types.Int64Value(int64(h.IntervalSeconds))
	m.GraceSeconds = types.Int64Value(int64(h.GraceSeconds))
	m.CreatedAt = timestamp(h.CreatedAt)
}

// Metadata implements resource.Resource.
func (r *heartbeatResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = typeName + "_heartbeat"
}

// Schema implements resource.Resource.
func (r *heartbeatResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A dead man's switch: an alert opens when the pings stop.",
		Attributes: map[string]schema.Attribute{
			"id":   computed("ID of the Heartbeat."),
			"name": schema.StringAttribute{Required: true, Validators: nameRules(), Description: "Name on the board, 1 to 80 characters."},
			"interval_seconds": schema.Int64Attribute{
				Required: true, Validators: []validator.Int64{int64validator.Between(30, 2678400)},
				Description: "Seconds between two pings, 30 to 2678400.",
			},
			"grace_seconds": schema.Int64Attribute{
				Required: true, Validators: []validator.Int64{int64validator.Between(0, 604800)},
				Description: "Seconds that a ping may be late, 0 to 604800.",
			},
			"token_wo":         secretValue("Secret at the end of the ping address: abp_ and 43 to 128 characters of A-Z, a-z, 0-9, - and _."),
			"token_wo_version": secretVersion("token_wo"),
			"created_at":       computed("Time of the creation."),
		},
	}
}

// Create implements resource.Resource.
func (r *heartbeatResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config heartbeatModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	made, err := r.api.CreateHeartbeat(ctx, client.HeartbeatCreate{
		Name: plan.Name.ValueString(), IntervalSeconds: int(plan.IntervalSeconds.ValueInt64()),
		GraceSeconds: int(plan.GraceSeconds.ValueInt64()), Token: config.Token.ValueStringPointer(),
	})
	if err != nil {
		createFailed(&resp.Diagnostics, "heartbeat", plan.Name.ValueString(), "token_wo", err)
		return
	}
	plan.take(made)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read implements resource.Resource.
func (r *heartbeatResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state heartbeatModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	id := idOf(&resp.Diagnostics, state.ID)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.api.GetHeartbeat(ctx, id)
	if missing(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Cannot read the Heartbeat", err.Error())
		return
	}
	state.take(found)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Update implements resource.Resource.
func (r *heartbeatResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config heartbeatModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	id := idOf(&resp.Diagnostics, state.ID)
	if resp.Diagnostics.HasError() {
		return
	}
	change := client.HeartbeatUpdate{
		Name:            changed(!plan.Name.Equal(state.Name), plan.Name.ValueString()),
		IntervalSeconds: changed(!plan.IntervalSeconds.Equal(state.IntervalSeconds), int(plan.IntervalSeconds.ValueInt64())),
		GraceSeconds:    changed(!plan.GraceSeconds.Equal(state.GraceSeconds), int(plan.GraceSeconds.ValueInt64())),
	}
	if change != (client.HeartbeatUpdate{}) {
		found, err := r.api.UpdateHeartbeat(ctx, id, change)
		if err != nil {
			updateFailed(&resp.Diagnostics, "heartbeat", err)
			return
		}
		// The state keeps the old version until the server has the new secret.
		state.take(found)
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	}
	if !plan.TokenVersion.Equal(state.TokenVersion) {
		if err := r.api.ReplaceHeartbeatToken(ctx, id, config.Token.ValueString()); err != nil {
			replaceFailed(&resp.Diagnostics, "heartbeat", "token_wo", err)
			return
		}
		state.TokenVersion = plan.TokenVersion
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete implements resource.Resource.
func (r *heartbeatResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state heartbeatModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	id := idOf(&resp.Diagnostics, state.ID)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteHeartbeat(ctx, id); err != nil && !missing(err) {
		resp.Diagnostics.AddError("Cannot delete the Heartbeat", err.Error())
	}
}

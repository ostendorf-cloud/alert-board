// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

type sourceResource struct{ managed }

type sourceModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Kind            types.String `tfsdk:"kind"`
	Notify          types.Bool   `tfsdk:"notify"`
	StaleAfterHours types.Int64  `tfsdk:"stale_after_hours"`
	Token           types.String `tfsdk:"token_wo"`
	TokenVersion    types.Int64  `tfsdk:"token_wo_version"`
	IntakeURL       types.String `tfsdk:"intake_url"`
	CreatedAt       types.String `tfsdk:"created_at"`
}

// take copies the entry of the server. The version of the secret exists only in OpenTofu.
func (m *sourceModel) take(s client.Source) {
	m.ID = types.StringValue(s.Id.String())
	m.Name = types.StringValue(s.Name)
	m.Kind = types.StringValue(string(s.Kind))
	m.Notify = types.BoolValue(s.Notify)
	m.StaleAfterHours = types.Int64Value(int64(s.StaleAfterHours))
	m.IntakeURL = types.StringValue(s.IntakeUrl)
	m.CreatedAt = timestamp(s.CreatedAt)
}

// Metadata implements resource.Resource.
func (r *sourceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = typeName + "_source"
}

// Schema implements resource.Resource.
func (r *sourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A system that pushes its alerts to Alert Board.",
		Attributes: map[string]schema.Attribute{
			"id":   computed("ID of the source."),
			"name": schema.StringAttribute{Required: true, Validators: nameRules(), Description: "Name on the board, 1 to 80 characters."},
			"kind": schema.StringAttribute{
				Required:      true,
				Validators:    []validator.String{stringvalidator.OneOf(string(client.Alertmanager), string(client.UptimeKuma))},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Program that delivers, alertmanager or uptime_kuma. A change replaces the source.",
			},
			"notify": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Whether alerts of the source send messages. Default false.",
			},
			"stale_after_hours": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(24),
				Validators:  []validator.Int64{int64validator.Between(1, 720)},
				Description: "Hours after which an alert that is not repeated ends as stale, 1 to 720. Default 24.",
			},
			"token_wo":         secretValue("Token that the source delivers with: abs_ and 43 to 128 characters of A-Z, a-z, 0-9, - and _."),
			"token_wo_version": secretVersion("token_wo"),
			"intake_url":       computed("Address that the source delivers to."),
			"created_at":       computed("Time of the creation."),
		},
	}
}

// Create implements resource.Resource.
func (r *sourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config sourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	stale := int(plan.StaleAfterHours.ValueInt64())
	made, err := r.api.CreateSource(ctx, client.SourceCreate{
		Name: plan.Name.ValueString(), Kind: client.SourceKind(plan.Kind.ValueString()),
		Notify: plan.Notify.ValueBoolPointer(), StaleAfterHours: &stale, Token: config.Token.ValueStringPointer(),
	})
	if err != nil {
		createFailed(&resp.Diagnostics, "source", plan.Name.ValueString(), "token_wo", err)
		return
	}
	plan.take(made)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read implements resource.Resource.
func (r *sourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state sourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	id := idOf(&resp.Diagnostics, state.ID)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.api.GetSource(ctx, id)
	if missing(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Cannot read the source", err.Error())
		return
	}
	state.take(found)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Update implements resource.Resource.
func (r *sourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config sourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	id := idOf(&resp.Diagnostics, state.ID)
	if resp.Diagnostics.HasError() {
		return
	}
	change := client.SourceUpdate{
		Name:            changed(!plan.Name.Equal(state.Name), plan.Name.ValueString()),
		Notify:          changed(!plan.Notify.Equal(state.Notify), plan.Notify.ValueBool()),
		StaleAfterHours: changed(!plan.StaleAfterHours.Equal(state.StaleAfterHours), int(plan.StaleAfterHours.ValueInt64())),
	}
	if change != (client.SourceUpdate{}) {
		found, err := r.api.UpdateSource(ctx, id, change)
		if err != nil {
			updateFailed(&resp.Diagnostics, "source", err)
			return
		}
		// The state keeps the old version until the server has the new secret.
		state.take(found)
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	}
	if !plan.TokenVersion.Equal(state.TokenVersion) {
		if err := r.api.ReplaceSourceToken(ctx, id, config.Token.ValueString()); err != nil {
			replaceFailed(&resp.Diagnostics, "source", "token_wo", err)
			return
		}
		state.TokenVersion = plan.TokenVersion
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete implements resource.Resource.
func (r *sourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state sourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	id := idOf(&resp.Diagnostics, state.ID)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteSource(ctx, id); err != nil && !missing(err) {
		resp.Diagnostics.AddError("Cannot delete the source", err.Error())
	}
}

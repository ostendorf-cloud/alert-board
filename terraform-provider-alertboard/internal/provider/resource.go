// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

// managed is what the three resources share: the client and the import by ID.
type managed struct {
	api *client.API
}

// Configure implements resource.ResourceWithConfigure.
func (m *managed) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	// It is nil while OpenTofu only validates.
	if api, ok := req.ProviderData.(*client.API); ok {
		m.api = api
	}
}

// ImportState implements resource.ResourceWithImportState.
func (m *managed) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := client.ParseID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "The import needs the ID of the entry in Alert Board, a UUID.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id.String())...)
}

// computed is an attribute that the server sets once.
func computed(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Computed: true, Description: description,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

// secretValue is a write-only argument. It has no validator, because the standard ones print the
// refused value. The server checks it.
func secretValue(description string) schema.StringAttribute {
	return schema.StringAttribute{Required: true, Sensitive: true, WriteOnly: true, Description: description}
}

func secretVersion(argument string) schema.Int64Attribute {
	return schema.Int64Attribute{
		Required:    true,
		Description: "Version of the secret, a whole number. OpenTofu does not see a change of " + argument + ", so change this number to send the secret again.",
	}
}

// idOf reads an ID of the state.
func idOf(diags *diag.Diagnostics, value types.String) client.ID {
	id, err := client.ParseID(value.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("id"), "Invalid ID in the state", "The ID is not a UUID.")
	}
	return id
}

func missing(err error) bool { return client.StatusOf(err) == http.StatusNotFound }

// createFailed explains why a create did not work. Nothing is adopted: an equal name does not prove
// that it is the same entry.
func createFailed(diags *diag.Diagnostics, kind, name, secret string, err error) {
	var e *client.Error
	if errors.As(err, &e) && e.Status == http.StatusConflict {
		if e.ExistingID != nil {
			diags.AddAttributeError(path.Root("name"), "The name is taken", fmt.Sprintf(
				"An entry named %q exists with the ID %s. If it is the one that you want to manage, import it:\n\n"+
					"  tofu import %s_%s.<name> %s\n\nOtherwise choose another name.\n\n%s",
				name, e.ExistingID, typeName, kind, e.ExistingID, err))
			return
		}
		secretUsed(diags, secret, "Another entry of Alert Board uses this value. Supply a newly generated secret.", err)
		return
	}
	diags.AddError("Cannot create the "+kind, err.Error())
}

// replaceFailed explains why a new secret was not taken.
func replaceFailed(diags *diag.Diagnostics, kind, secret string, err error) {
	if client.StatusOf(err) == http.StatusConflict {
		secretUsed(diags, secret, "Alert Board refuses the current secret of an entry and one that another entry uses. "+
			"Supply a newly generated secret, or look for another resource that uses this value. "+
			"The first apply after an import always replaces the secret, so it needs a new one.", err)
		return
	}
	diags.AddError("Cannot replace the secret of the "+kind, err.Error())
}

func secretUsed(diags *diag.Diagnostics, secret, text string, err error) {
	diags.AddAttributeError(path.Root(secret), "The secret is in use", text+"\n\n"+err.Error())
}

func updateFailed(diags *diag.Diagnostics, kind string, err error) {
	if missing(err) {
		diags.AddError("The "+kind+" does not exist anymore", "It was deleted since the plan. Plan again to create it.\n\n"+err.Error())
		return
	}
	diags.AddError("Cannot change the "+kind, err.Error())
}

// changed returns the planned value when it differs from the state, and nil otherwise.
func changed[T any](differs bool, value T) *T {
	if differs {
		return &value
	}
	return nil
}

func timestamp(t time.Time) types.String { return types.StringValue(t.UTC().Format(time.RFC3339Nano)) }

func optionalTimestamp(t *time.Time) types.String {
	if t == nil {
		return types.StringNull()
	}
	return timestamp(*t)
}

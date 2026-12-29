// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

// lookup is what the three data sources share: the client and the choice between ID and name.
type lookup struct {
	api *client.API
}

// Configure implements datasource.DataSourceWithConfigure.
func (l *lookup) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	// It is nil while OpenTofu only validates.
	if api, ok := req.ProviderData.(*client.API); ok {
		l.api = api
	}
}

// ConfigValidators implements datasource.DataSourceWithConfigValidators.
func (l *lookup) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("name"))}
}

// withLookup adds the two arguments that find an entry to the fields of a data source.
func withLookup(kind string, fields map[string]schema.Attribute) map[string]schema.Attribute {
	fields["id"] = schema.StringAttribute{Optional: true, Computed: true, Description: "ID of the " + kind + ". Set either id or name."}
	fields["name"] = schema.StringAttribute{Optional: true, Computed: true, Description: "Name of the " + kind + ", in the same case. Set either id or name."}
	return fields
}

func text(description string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, Description: description}
}

func number(description string) schema.Int64Attribute {
	return schema.Int64Attribute{Computed: true, Description: description}
}

func flag(description string) schema.BoolAttribute {
	return schema.BoolAttribute{Computed: true, Description: description}
}

// finder reads the entries of one kind.
type finder[T any] struct {
	kind string
	get  func(context.Context, client.ID) (T, error)
	list func(context.Context) ([]T, error)
	// key returns the ID and the name of an entry.
	key func(T) (client.ID, string)
}

// find returns the one entry with the ID or the name. Without exactly one it adds an error.
func (f finder[T]) find(ctx context.Context, diags *diag.Diagnostics, id, name types.String) (T, bool) {
	var none T
	if !id.IsNull() {
		parsed, err := client.ParseID(id.ValueString())
		if err != nil {
			diags.AddAttributeError(path.Root("id"), "Invalid ID", "The ID is a UUID.")
			return none, false
		}
		found, err := f.get(ctx, parsed)
		if missing(err) {
			diags.AddAttributeError(path.Root("id"), "No "+f.kind+" with this ID", err.Error())
			return none, false
		}
		if err != nil {
			diags.AddError("Cannot read the "+f.kind, err.Error())
			return none, false
		}
		return found, true
	}

	all, err := f.list(ctx)
	if err != nil {
		diags.AddError("Cannot read every "+f.kind, err.Error())
		return none, false
	}
	var matches []T
	var ids []string
	for _, entry := range all {
		if entryID, entryName := f.key(entry); entryName == name.ValueString() {
			matches, ids = append(matches, entry), append(ids, entryID.String())
		}
	}
	switch len(matches) {
	case 0:
		diags.AddAttributeError(path.Root("name"), "No "+f.kind+" with this name",
			fmt.Sprintf("None of the %d entries has the name %q. Upper and lower case count.", len(all), name.ValueString()))
		return none, false
	case 1:
		return matches[0], true
	default:
		diags.AddAttributeError(path.Root("name"), "More than one "+f.kind+" with this name",
			fmt.Sprintf("Set id to one of these instead of name: %s.", strings.Join(ids, ", ")))
		return none, false
	}
}

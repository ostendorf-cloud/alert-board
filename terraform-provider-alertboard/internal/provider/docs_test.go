// SPDX-License-Identifier: Apache-2.0

package provider_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	alertboard "github.com/ostendorf-cloud/terraform-provider-alertboard/internal/provider"
)

const root = "../.."

// field is what the attributes of the three kinds of schemas have in common.
type field interface {
	IsRequired() bool
	IsOptional() bool
	IsSensitive() bool
	IsWriteOnly() bool
	GetDescription() string
}

// describe returns the section of a page and the text in parentheses for an attribute.
func describe(t *testing.T, f field, kind any) string {
	t.Helper()
	section := "Read-Only"
	if f.IsRequired() {
		section = "Required"
	} else if f.IsOptional() {
		section = "Optional"
	}
	name, ok := map[any]string{types.StringType: "String", types.Int64Type: "Number", types.BoolType: "Boolean"}[kind]
	if !ok {
		t.Fatalf("no name for the type %v", kind)
	}
	if f.IsSensitive() {
		name += ", Sensitive"
	}
	if f.IsWriteOnly() {
		name += ", Write-only"
	}
	if f.GetDescription() == "" {
		t.Error("an attribute has no description")
	}
	return section + ": " + name
}

var bullet = regexp.MustCompile("^- `([a-z_]+)` \\(([^)]+)\\) \\S")

// documented reads the attributes from the section Schema of a page.
func documented(t *testing.T, page string) map[string]string {
	t.Helper()
	found := map[string]string{}
	heading, section := "", ""
	for line := range strings.Lines(page) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "## "):
			heading, section = line[3:], ""
		case strings.HasPrefix(line, "### "):
			section = line[4:]
		case heading == "Schema" && strings.HasPrefix(line, "- "):
			match := bullet.FindStringSubmatch(line)
			if match == nil {
				t.Errorf("cannot read %q", line)
				continue
			}
			if _, twice := found[match[1]]; twice {
				t.Errorf("%s is there twice", match[1])
			}
			found[match[1]] = section + ": " + match[2]
		}
	}
	return found
}

func read(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, name)) //nolint:gosec // A path of this repository.
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// check compares a page with its schema and its examples.
func check(t *testing.T, page string, want map[string]string, examples ...string) {
	t.Helper()
	t.Run(page, func(t *testing.T) {
		t.Parallel()
		text := read(t, page)
		if diff := cmp.Diff(want, documented(t, text)); diff != "" {
			t.Errorf("the page differs from the schema (-schema +page):\n%s", diff)
		}
		for _, example := range examples {
			if !strings.Contains(text, "```terraform\n"+read(t, example)+"```") {
				t.Errorf("the page does not show %s", example)
			}
		}
	})
}

func TestDocs(t *testing.T) {
	t.Parallel()
	p := alertboard.New("dev")()
	var s provider.SchemaResponse
	p.Schema(t.Context(), provider.SchemaRequest{}, &s)
	want := map[string]string{}
	for name, a := range s.Schema.Attributes {
		want[name] = describe(t, a, a.GetType())
	}
	check(t, "docs/index.md", want, "examples/provider/provider.tf")

	for _, build := range p.Resources(t.Context()) {
		r := build()
		var m resource.MetadataResponse
		r.Metadata(t.Context(), resource.MetadataRequest{}, &m)
		var s resource.SchemaResponse
		r.Schema(t.Context(), resource.SchemaRequest{}, &s)
		want := map[string]string{}
		for name, a := range s.Schema.Attributes {
			want[name] = describe(t, a, a.GetType())
		}
		check(t, "docs/resources/"+strings.TrimPrefix(m.TypeName, "alertboard_")+".md", want,
			"examples/resources/"+m.TypeName+"/resource.tf", "examples/resources/"+m.TypeName+"/import.tf")
	}
	for _, build := range p.DataSources(t.Context()) {
		d := build()
		var m datasource.MetadataResponse
		d.Metadata(t.Context(), datasource.MetadataRequest{}, &m)
		var s datasource.SchemaResponse
		d.Schema(t.Context(), datasource.SchemaRequest{}, &s)
		want := map[string]string{}
		for name, a := range s.Schema.Attributes {
			want[name] = describe(t, a, a.GetType())
		}
		check(t, "docs/data-sources/"+strings.TrimPrefix(m.TypeName, "alertboard_")+".md", want,
			"examples/data-sources/"+m.TypeName+"/data-source.tf")
	}
}

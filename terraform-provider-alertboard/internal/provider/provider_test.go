// SPDX-License-Identifier: Apache-2.0

package provider_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	alertboard "github.com/ostendorf-cloud/terraform-provider-alertboard/internal/provider"
)

const (
	organization = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e"
	goodToken    = "abr_token-of-the-test"
)

// variables are the environment of the settings.
var variables = map[string]string{
	"endpoint": "ALERTBOARD_ENDPOINT", "token": "ALERTBOARD_TOKEN", "organization_id": "ALERTBOARD_ORGANIZATION_ID",
}

func value(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }

// configure runs Configure with the given settings. A setting that is left out is null.
func configure(t *testing.T, set map[string]tftypes.Value) *provider.ConfigureResponse {
	t.Helper()
	p := alertboard.New("1.2.3")()
	var schema provider.SchemaResponse
	p.Schema(t.Context(), provider.SchemaRequest{}, &schema)
	object := map[string]tftypes.Value{}
	for name := range variables {
		object[name] = tftypes.NewValue(tftypes.String, nil)
		if v, ok := set[name]; ok {
			object[name] = v
		}
	}
	resp := &provider.ConfigureResponse{}
	p.Configure(t.Context(), provider.ConfigureRequest{Config: tfsdk.Config{
		Schema: schema.Schema, Raw: tftypes.NewValue(schema.Schema.Type().TerraformType(t.Context()), object),
	}}, resp)
	return resp
}

// board answers the first request of the provider with a status.
func board(t *testing.T, status int, body string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.RequestURI() != "/v1/organizations/"+organization+"/sources?limit=1" ||
			r.Header.Get("Authorization") != "Bearer "+goodToken || r.Header.Get("User-Agent") != "terraform-provider-alertboard/1.2.3" {
			t.Errorf("unexpected call: %s %s", r.Method, r.URL)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// environment sets the variables, or empties them. It keeps a developer's own ones out of the test.
func environment(t *testing.T, set map[string]string) {
	t.Helper()
	for name, variable := range variables {
		t.Setenv(variable, set[name])
	}
}

func good(endpoint string) map[string]tftypes.Value {
	return map[string]tftypes.Value{"endpoint": value(endpoint), "token": value(goodToken), "organization_id": value(organization)}
}

func TestSettingsWinOverTheEnvironment(t *testing.T) {
	environment(t, map[string]string{"endpoint": "http://127.0.0.1:1", "token": "wrong", "organization_id": "wrong"})
	resp := configure(t, good(board(t, http.StatusOK, `{"items":[]}`)))
	if resp.Diagnostics.HasError() || resp.ResourceData == nil || resp.DataSourceData == nil {
		t.Errorf("configure = %v", resp.Diagnostics)
	}
}

func TestSettingsFromTheEnvironment(t *testing.T) {
	environment(t, map[string]string{
		"endpoint": board(t, http.StatusOK, `{"items":[]}`), "token": goodToken, "organization_id": organization,
	})
	if resp := configure(t, nil); resp.Diagnostics.HasError() {
		t.Errorf("configure = %v", resp.Diagnostics)
	}
}

// onlyError checks that there is one error and that it is on the setting.
func onlyError(t *testing.T, resp *provider.ConfigureResponse, setting string, words ...string) {
	t.Helper()
	errs := resp.Diagnostics.Errors()
	if len(errs) != 1 {
		t.Fatalf("errors = %v, want one", errs)
	}
	at, ok := errs[0].(interface{ Path() path.Path })
	if !ok || !at.Path().Equal(path.Root(setting)) {
		t.Errorf("the error %v is not on %s", errs[0], setting)
	}
	text := errs[0].Summary() + "\n" + errs[0].Detail()
	for _, word := range words {
		if !strings.Contains(text, word) {
			t.Errorf("the error %q lacks %q", text, word)
		}
	}
	if strings.Contains(text, goodToken) {
		t.Errorf("the error %q holds the token", text)
	}
	if resp.ResourceData != nil || resp.DataSourceData != nil {
		t.Error("the resources got a client")
	}
}

func TestBadSettings(t *testing.T) {
	environment(t, nil)
	unknown := tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	for name, variable := range variables {
		for state, v := range map[string]tftypes.Value{
			"Missing": tftypes.NewValue(tftypes.String, nil), "Unknown": unknown, "Empty": value(""),
		} {
			t.Run(state+" "+name, func(t *testing.T) {
				set := good("http://127.0.0.1:1")
				set[name] = v
				onlyError(t, configure(t, set), name, state+" "+name, variable)
			})
		}
	}
	for _, endpoint := range []string{"api.example.com", "ftp://api.example.com", "https://", "https://a:b@api.example.com", "https://api.example.com?x=1", "https://api.example.com#x"} {
		t.Run(endpoint, func(t *testing.T) { onlyError(t, configure(t, good(endpoint)), "endpoint", "Invalid endpoint") })
	}
	t.Run("organization", func(t *testing.T) {
		set := good("http://127.0.0.1:1")
		set["organization_id"] = value("mine")
		onlyError(t, configure(t, set), "organization_id", "UUID")
	})
}

func TestARefusedFirstRequest(t *testing.T) {
	environment(t, nil)
	cases := []struct {
		status        int
		body, setting string
		words         []string
	}{
		{401, `{"code":"unauthenticated","status":401,"title":"Sign in first"}`, "token", []string{"wrong or revoked", "401 Sign in first"}},
		{403, `{"code":"forbidden","status":403,"title":"Not allowed"}`, "token", []string{"scope manage", "403"}},
		{404, `{"code":"not_found","status":404,"title":"Not found"}`, "organization_id", []string{"another organization", "404"}},
		{500, ``, "endpoint", []string{"500"}},
		{200, `<html>`, "endpoint", []string{"not the JSON of Alert Board"}},
	}
	for _, c := range cases {
		t.Run(http.StatusText(c.status), func(t *testing.T) {
			onlyError(t, configure(t, good(board(t, c.status, c.body))), c.setting, c.words...)
		})
	}
}

func TestSchemasAreValid(t *testing.T) {
	t.Parallel()
	p := alertboard.New("dev")()
	var schema provider.SchemaResponse
	p.Schema(t.Context(), provider.SchemaRequest{}, &schema)
	if d := schema.Schema.ValidateImplementation(t.Context()); d.HasError() {
		t.Errorf("provider: %v", d)
	}
	resources, sources := p.Resources(t.Context()), p.DataSources(t.Context())
	if len(resources) != 3 || len(sources) != 3 {
		t.Fatalf("%d resources and %d data sources, want 3 and 3", len(resources), len(sources))
	}
	for _, build := range resources {
		var r resource.SchemaResponse
		build().Schema(t.Context(), resource.SchemaRequest{}, &r)
		if d := r.Schema.ValidateImplementation(t.Context()); d.HasError() {
			t.Errorf("resource: %v", d)
		}
	}
	for _, build := range sources {
		var r datasource.SchemaResponse
		build().Schema(t.Context(), datasource.SchemaRequest{}, &r)
		if d := r.Schema.ValidateImplementation(t.Context()); d.HasError() {
			t.Errorf("data source: %v", d)
		}
	}
}

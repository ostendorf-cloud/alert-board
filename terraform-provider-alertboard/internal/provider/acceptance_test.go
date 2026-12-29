// SPDX-License-Identifier: Apache-2.0

package provider_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
	alertboard "github.com/ostendorf-cloud/terraform-provider-alertboard/internal/provider"
)

// The acceptance tests need TF_ACC, the three settings of the provider in the environment, and in
// duplicateVariable a name that two sources, two Heartbeats and two channels have. Only a
// signed-in person can create these, because a token gets a conflict.
const duplicateVariable = "ALERTBOARD_TEST_DUPLICATE_NAME"

var factories = map[string]func() (tfprotov6.ProviderServer, error){
	"alertboard": providerserver.NewProtocol6WithError(alertboard.New("test")()),
}

// kind is what the tests need to know about one resource.
type kind struct {
	name string
	// secret is the write-only argument.
	secret string
	// newSecret makes a value that the server takes.
	newSecret func() string
	// first is a valid configuration without the name and the secret, changes are later ones. Each
	// differs from the one before in a single argument.
	first   string
	changes []string
	create  func(t *testing.T, api *client.API, name, secret string) client.ID
	remove  func(context.Context, *client.API, client.ID) error
	get     func(context.Context, *client.API, client.ID) error
}

func random(prefix string) func() string {
	return func() string {
		raw := make([]byte, 32)
		_, _ = rand.Read(raw)
		return prefix + base64.RawURLEncoding.EncodeToString(raw)
	}
}

var kinds = []kind{
	{
		name: "source", secret: "token_wo", newSecret: random("abs_"), first: `kind = "alertmanager"`,
		changes: []string{
			"kind = \"alertmanager\"\nnotify = true",
			"kind = \"alertmanager\"\nnotify = true\nstale_after_hours = 48",
			"kind = \"alertmanager\"\nstale_after_hours = 48",
		},
		create: func(t *testing.T, api *client.API, name, secret string) client.ID {
			t.Helper()
			made, err := api.CreateSource(t.Context(), client.SourceCreate{Name: name, Kind: client.Alertmanager, Token: &secret})
			return entry(t, made.Id, err)
		},
		remove: func(ctx context.Context, api *client.API, id client.ID) error { return api.DeleteSource(ctx, id) },
		get: func(ctx context.Context, api *client.API, id client.ID) error {
			_, err := api.GetSource(ctx, id)
			return err
		},
	},
	{
		name: "heartbeat", secret: "token_wo", newSecret: random("abp_"), first: "interval_seconds = 60\ngrace_seconds = 0",
		changes: []string{"interval_seconds = 300\ngrace_seconds = 0", "interval_seconds = 300\ngrace_seconds = 60"},
		create: func(t *testing.T, api *client.API, name, secret string) client.ID {
			t.Helper()
			made, err := api.CreateHeartbeat(t.Context(), client.HeartbeatCreate{Name: name, IntervalSeconds: 60, Token: &secret})
			return entry(t, made.Id, err)
		},
		remove: func(ctx context.Context, api *client.API, id client.ID) error { return api.DeleteHeartbeat(ctx, id) },
		get: func(ctx context.Context, api *client.API, id client.ID) error {
			_, err := api.GetHeartbeat(ctx, id)
			return err
		},
	},
	{ //nolint:gosec // The name of an argument and a random value.
		name: "channel", secret: "bot_token_wo", newSecret: random("123456:"), first: "chat_id = \"-100\"\nlanguage = \"en-US\"",
		changes: []string{"chat_id = \"-200\"\nlanguage = \"en-US\"", "chat_id = \"-200\"\nlanguage = \"de-DE\""},
		create: func(t *testing.T, api *client.API, name, secret string) client.ID {
			t.Helper()
			made, err := api.CreateChannel(t.Context(), client.ChannelCreate{Name: name, ChatId: "-100", Language: client.EnUS, BotToken: &secret})
			return entry(t, made.Id, err)
		},
		remove: func(ctx context.Context, api *client.API, id client.ID) error { return api.DeleteChannel(ctx, id) },
		get: func(ctx context.Context, api *client.API, id client.ID) error {
			_, err := api.GetChannel(ctx, id)
			return err
		},
	},
}

func entry(t *testing.T, id client.ID, err error) client.ID {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (k kind) address() string { return "alertboard_" + k.name + ".test" }

// config is one resource named test.
func (k kind) config(name, fields, secret string, version int) string {
	return fmt.Sprintf("resource \"alertboard_%s\" \"test\" {\nname = %q\n%s\n%s = %q\n%s_version = %d\n}\n",
		k.name, name, fields, k.secret, secret, k.secret, version)
}

// acceptance skips a test without TF_ACC, as terraform-plugin-testing does, and returns a client
// with the settings of the provider.
func acceptance(t *testing.T) *client.API {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests run with TF_ACC and a running Alert Board")
	}
	organization, err := client.ParseID(os.Getenv("ALERTBOARD_ORGANIZATION_ID"))
	if err != nil {
		t.Fatalf("ALERTBOARD_ORGANIZATION_ID: %v", err)
	}
	api, err := client.New(client.Options{
		Endpoint: os.Getenv("ALERTBOARD_ENDPOINT"), Token: os.Getenv("ALERTBOARD_TOKEN"),
		OrganizationID: organization, UserAgent: "acceptance-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	return api
}

// each runs a test for every resource.
func each(t *testing.T, run func(t *testing.T, api *client.API, k kind)) {
	t.Helper()
	api := acceptance(t)
	for _, k := range kinds {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			run(t, api, k)
		})
	}
}

func idIn(s *terraform.State, address string) (client.ID, error) {
	r, ok := s.RootModule().Resources[address]
	if !ok {
		return client.ID{}, fmt.Errorf("%s is not in the state", address)
	}
	return client.ParseID(r.Primary.ID)
}

// destroyed checks that the server has none of the resources anymore.
func destroyed(ctx context.Context, api *client.API) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, k := range kinds {
			id, err := idIn(s, k.address())
			if err != nil {
				continue
			}
			if err := k.get(ctx, api, id); client.StatusOf(err) != http.StatusNotFound {
				return fmt.Errorf("the %s is still there: %w", k.name, err)
			}
		}
		return nil
	}
}

func planned(address string, action plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, action)}}
}

func nothingPlanned() resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
}

// Create, change of each field, import, deletion outside of OpenTofu and destroy. After every step
// the framework plans again and fails when that plan is not empty.
func TestAccLifecycle(t *testing.T) {
	t.Parallel()
	each(t, func(t *testing.T, api *client.API, k kind) {
		secret, name, address := k.newSecret(), "Lifecycle", k.address()
		var id client.ID
		same := func(s *terraform.State) error {
			got, err := idIn(s, address)
			if err == nil && got != id {
				err = fmt.Errorf("the ID changed from %s to %s", id, got)
			}
			return err
		}
		steps := []resource.TestStep{
			{
				Config: k.config(name, k.first, secret, 1), ConfigPlanChecks: planned(address, plancheck.ResourceActionCreate),
				Check: func(s *terraform.State) (err error) { id, err = idIn(s, address); return err },
			},
			{Config: k.config(name, k.first, secret, 1), ConfigPlanChecks: nothingPlanned()},
			{Config: k.config("Renamed", k.first, secret, 1), ConfigPlanChecks: planned(address, plancheck.ResourceActionUpdate), Check: resource.ComposeAggregateTestCheckFunc(same, resource.TestCheckResourceAttr(address, "name", "Renamed"))},
		}
		last := k.first
		for _, fields := range k.changes {
			last = fields
			steps = append(steps, resource.TestStep{Config: k.config("Renamed", fields, secret, 1), ConfigPlanChecks: planned(address, plancheck.ResourceActionUpdate), Check: same})
		}
		steps = append(steps,
			resource.TestStep{ResourceName: address, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{k.secret + "_version"}},
			resource.TestStep{ResourceName: address, ImportState: true, ImportStateId: "Renamed", ExpectError: regexp.MustCompile("Invalid import ID")},
			resource.TestStep{
				PreConfig: func() {
					if err := k.remove(t.Context(), api, id); err != nil {
						t.Fatal(err)
					}
				},
				Config: k.config("Renamed", last, secret, 1), ConfigPlanChecks: planned(address, plancheck.ResourceActionCreate),
				Check: func(s *terraform.State) error {
					if same(s) == nil {
						return errors.New("the deleted entry is still in the state")
					}
					return nil
				},
			},
		)
		resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: factories, CheckDestroy: destroyed(context.WithoutCancel(t.Context()), api), Steps: steps})
	})
}

func TestAccKindReplacesTheSource(t *testing.T) {
	t.Parallel()
	api, k := acceptance(t), kinds[0]
	secret := k.newSecret()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories, CheckDestroy: destroyed(context.WithoutCancel(t.Context()), api),
		Steps: []resource.TestStep{
			{Config: k.config("Kind", k.first, secret, 1), Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(k.address(), "notify", "false"),
				resource.TestCheckResourceAttr(k.address(), "stale_after_hours", "24"),
				resource.TestMatchResourceAttr(k.address(), "intake_url", regexp.MustCompile(`/v1/intake/alertmanager$`)),
			)},
			{
				Config: k.config("Kind", `kind = "uptime_kuma"`, secret, 1), ConfigPlanChecks: planned(k.address(), plancheck.ResourceActionReplace),
				Check: resource.TestMatchResourceAttr(k.address(), "intake_url", regexp.MustCompile(`/v1/intake/uptime-kuma$`)),
			},
		},
	})
}

func TestAccInvalidValues(t *testing.T) {
	t.Parallel()
	acceptance(t)
	source, heartbeat, channel := kinds[0], kinds[1], kinds[2]
	long := strings.Repeat("ä", 81)
	steps := []resource.TestStep{}
	for config, want := range map[string]string{
		source.config(" Cluster", source.first, "x", 1):                                                         "White space",
		source.config(long, source.first, "x", 1):                                                               "between 1 and 80, got: 81",
		source.config("", source.first, "x", 1):                                                                 "between 1 and 80, got: 0",
		source.config("A", `kind = "grafana"`, "x", 1):                                                          "must be one of",
		source.config("A", source.first+"\nstale_after_hours = 721", "x", 1):                                    "between 1 and 720",
		heartbeat.config("A", "interval_seconds = 29\ngrace_seconds = 0", "x", 1):                               "between 30 and 2678400",
		heartbeat.config("A", "interval_seconds = 30\ngrace_seconds = 604801", "x", 1):                          "between 0 and 604800",
		channel.config("A", "chat_id = \"-1 \"\nlanguage = \"en-US\"", "x", 1):                                  "White space",
		channel.config("A", "chat_id = \"-1\"\nlanguage = \"fr-FR\"", "x", 1):                                   "must be one of",
		"data \"alertboard_source\" \"test\" {}":                                                                "Exactly one of",
		"data \"alertboard_source\" \"test\" {\nname = \"A\"\nid = \"0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e\"\n}": "Exactly one of",
	} {
		steps = append(steps, resource.TestStep{Config: config, PlanOnly: true, ExpectError: regexp.MustCompile(want)})
	}
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps})
}

// delivery is a webhook of Alertmanager with an alert that is over, so nothing opens on the board.
const delivery = `{"version":"4","status":"resolved","alerts":[{"status":"resolved","fingerprint":"f1",
	"labels":{"alertname":"Test"},"annotations":{},"startsAt":"2026-01-01T10:00:00Z","endsAt":"2026-01-01T10:05:00Z"}]}`

// accepts sends a delivery or a ping with the secret and returns the status.
func accepts(ctx context.Context, k kind, secret string) (int, error) {
	endpoint, body := os.Getenv("ALERTBOARD_ENDPOINT")+"/v1/pings/"+secret, ""
	if k.name == "source" {
		endpoint, body = os.Getenv("ALERTBOARD_ENDPOINT")+"/v1/intake/alertmanager", delivery
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(body)) //nolint:gosec // The address is the endpoint of the test server.
	if err != nil {
		return 0, err
	}
	if k.name == "source" {
		req.Header.Set("Authorization", "Bearer "+secret)
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // The address is the endpoint of the test server.
	if err != nil {
		return 0, err
	}
	return resp.StatusCode, resp.Body.Close()
}

// valid checks that the server takes one secret and refuses the other. A channel has no address
// that would tell.
func valid(ctx context.Context, k kind, current, other string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if k.name == "channel" {
			return nil
		}
		for secret, want := range map[string]bool{current: true, other: false} {
			status, err := accepts(ctx, k, secret)
			if err != nil {
				return err
			}
			if got := status == http.StatusNoContent; got != want || (!got && status != http.StatusUnauthorized && status != http.StatusNotFound) {
				return fmt.Errorf("the %s answered %d, accepted should be %t", k.name, status, want)
			}
		}
		return nil
	}
}

func TestAccRotation(t *testing.T) {
	t.Parallel()
	each(t, func(t *testing.T, api *client.API, k kind) {
		first, second := k.newSecret(), k.newSecret()
		address := k.address()
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: factories, CheckDestroy: destroyed(context.WithoutCancel(t.Context()), api),
			Steps: []resource.TestStep{
				{Config: k.config("Rotation", k.first, first, 1), Check: valid(t.Context(), k, first, second)},
				{Config: k.config("Rotation", k.first, second, 1), ConfigPlanChecks: nothingPlanned(), Check: valid(t.Context(), k, first, second)},
				{
					Config: k.config("Rotation", k.first, second, 2), ConfigPlanChecks: planned(address, plancheck.ResourceActionUpdate),
					Check: valid(t.Context(), k, second, first),
				},
			},
		})
	})
}

// A new secret that the server refuses leaves the changed fields and the old version in the state,
// so the next apply only sends the secret. A channel sends both in one request, so nothing changes.
func TestAccRefusedRotation(t *testing.T) {
	t.Parallel()
	each(t, func(t *testing.T, api *client.API, k kind) {
		first, second := k.newSecret(), k.newSecret()
		address, stored := k.address(), "Refused B"
		if k.name == "channel" {
			stored = "Refused A"
		}
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: factories, CheckDestroy: destroyed(context.WithoutCancel(t.Context()), api),
			Steps: []resource.TestStep{
				{Config: k.config("Refused A", k.first, first, 1)},
				{Config: k.config("Refused B", k.first, "short", 2), ExpectError: regexp.MustCompile(`400`)},
				{
					RefreshState: true, ExpectNonEmptyPlan: true,
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(address, "name", stored),
						resource.TestCheckResourceAttr(address, k.secret+"_version", "1"),
						valid(t.Context(), k, first, second),
					),
				},
				{
					Config: k.config("Refused B", k.first, second, 2),
					Check:  resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(address, "name", "Refused B"), valid(t.Context(), k, second, first)),
				},
			},
		})
	})
}

// This test sets a variable, so it does not run in parallel.
func TestAccStateHoldsNoSecret(t *testing.T) {
	api := acceptance(t)
	dir := t.TempDir()
	t.Setenv("TF_ACC_TEMP_DIR", dir)
	var secrets []string
	config := func(version int) string {
		var out strings.Builder
		for _, k := range kinds {
			secret := k.newSecret()
			secrets = append(secrets, secret)
			out.WriteString(k.config("State", k.first, secret, version))
		}
		return out.String()
	}
	clean := func(*terraform.State) error {
		read := 0
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasPrefix(d.Name(), "terraform.tfstate") {
				return err
			}
			raw, err := os.ReadFile(path) //nolint:gosec // A file of this test.
			if err != nil {
				return err
			}
			// The name proves that this is the state and that it is readable.
			if bytes.Contains(raw, []byte(`"State"`)) {
				read++
			}
			for _, secret := range append(secrets, os.Getenv("ALERTBOARD_TOKEN")) {
				if bytes.Contains(raw, []byte(secret)) {
					return fmt.Errorf("%s holds a secret", d.Name())
				}
			}
			return nil
		})
		if err == nil && read == 0 {
			err = errors.New("no state file found")
		}
		return err
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories, CheckDestroy: destroyed(context.WithoutCancel(t.Context()), api),
		Steps: []resource.TestStep{{Config: config(1), Check: clean}, {Config: config(2), Check: clean}},
	})
}

func TestAccConflicts(t *testing.T) {
	t.Parallel()
	each(t, func(t *testing.T, api *client.API, k kind) {
		current := k.newSecret()
		id := k.create(t, api, "Conflict", current)
		imported := fmt.Sprintf("import {\nto = %s\nid = %q\n}\n", k.address(), id)
		taken := regexp.MustCompile(`(?s)The name is taken.*tofu\s+import\s+alertboard_` + k.name + `\.<name>\s+` + id.String())
		steps := []resource.TestStep{{Config: k.config("Conflict", k.first, k.newSecret(), 1), ExpectError: taken}}
		if k.name != "channel" {
			// The server refuses the current token of an entry, also for another one.
			used := regexp.MustCompile(`(?s)The secret is in use.*newly\s+generated\s+secret`)
			steps = append(
				steps,
				resource.TestStep{Config: k.config("Another name", k.first, current, 1), ExpectError: used},
				resource.TestStep{Config: imported + k.config("Conflict", k.first, current, 1), ExpectError: used},
			)
		}
		next := k.newSecret()
		steps = append(steps, resource.TestStep{
			Config: imported + k.config("Conflict", k.first, next, 1),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(k.address(), "id", id.String()),
				resource.TestCheckResourceAttr(k.address(), k.secret+"_version", "1"),
				valid(t.Context(), k, next, current),
			),
		})
		resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: factories, CheckDestroy: destroyed(context.WithoutCancel(t.Context()), api), Steps: steps})
	})
}

func TestAccDataSources(t *testing.T) {
	t.Parallel()
	each(t, func(t *testing.T, api *client.API, k kind) {
		duplicate := os.Getenv(duplicateVariable)
		if duplicate == "" {
			t.Skipf("%s names no duplicates", duplicateVariable)
		}
		own := k.config("Data source", k.first, k.newSecret(), 1)
		data := func(argument string) string {
			return fmt.Sprintf("data \"alertboard_%s\" \"test\" {\n%s\n}\n", k.name, argument)
		}
		address := "data." + k.address()
		found := resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttrPair(address, "id", k.address(), "id"),
			resource.TestCheckResourceAttr(address, "name", "Data source"),
			resource.TestCheckResourceAttr(address, "secret_set", "true"),
			resource.TestCheckResourceAttrPair(address, "created_at", k.address(), "created_at"),
			resource.TestCheckNoResourceAttr(address, k.secret),
		)
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: factories, CheckDestroy: destroyed(context.WithoutCancel(t.Context()), api),
			Steps: []resource.TestStep{
				{Config: own + data("id = "+k.address()+".id"), Check: found},
				{Config: own + data("name = "+k.address()+".name"), Check: found},
				{Config: own + data(`name = "data source"`), ExpectError: regexp.MustCompile(`with this name`)},
				{Config: own + data(`id = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e"`), ExpectError: regexp.MustCompile(`with this ID`)},
				{Config: own + data(fmt.Sprintf("name = %q", duplicate)), ExpectError: regexp.MustCompile(`(?s)More than one.*[0-9a-f-]{36},\s+[0-9a-f-]{36}`)},
			},
		})
	})
}

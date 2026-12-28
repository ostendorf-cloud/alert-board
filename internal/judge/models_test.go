// SPDX-License-Identifier: Elastic-2.0

package judge_test

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/google/uuid"
	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/config"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
)

func TestAuthorizedModelSurvivesEdit(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	url := dbtest.New(t)
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := ai.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	locks, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(locks.Close)
	org := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	id := org.String()
	original := ai.Model{Provider: ai.OpenAI, Endpoint: "https://first.example/v1", Name: "first"}
	next := ai.Model{Provider: ai.OpenAI, Endpoint: "https://second.example/v1", Name: "second"}
	models := judge.Models{Locks: locks, Store: ai.Postgres{Pool: pool}, Config: ai.Config{AllowOwn: true, Operator: &ai.Credentials{Model: next}}, Key: ai.NewSecret(strings.Repeat("x", 32))}
	editor, err := ai.New(models.Config, models.Store, models.Key)
	if err != nil {
		t.Fatal(err)
	}
	save := func(model ai.Model) {
		t.Helper()
		if err := models.WithLock(ctx, org, func(judge.LockedModel) error {
			return editor.Save(ctx, id, ai.Credentials{Model: model, Key: ai.NewSecret("example")})
		}); err != nil {
			t.Fatal(err)
		}
	}
	capture := func(eligible bool) *ai.Service {
		t.Helper()
		var svc *ai.Service
		if err := models.WithLock(ctx, org, func(l judge.LockedModel) error {
			var e error
			svc, e = l.Snapshot(ctx, eligible)
			return e
		}); err != nil {
			t.Fatal(err)
		}
		return svc
	}
	denied := capture(false)
	shared := capture(true)
	save(original)
	own := capture(false)
	save(next)
	if _, err := denied.Resolve(ctx, id); !errors.Is(err, ai.ErrNoModel) {
		t.Fatalf("denied shared model: %v", err)
	}
	for _, tc := range []struct {
		svc    *ai.Service
		source ai.Source
		model  ai.Model
	}{
		{shared, ai.Operator, next}, {own, ai.Own, original}, {capture(true), ai.Own, next},
	} {
		choice, err := tc.svc.Resolve(ctx, id)
		if err != nil || choice.Source != tc.source || choice.Model != tc.model {
			t.Fatalf("unexpected selection %v, %v", choice, err)
		}
	}
	if err := own.Remove(ctx, id); !errors.Is(err, ai.ErrStorage) {
		t.Fatalf("snapshot mutation: %v", err)
	}
	if _, err := own.Resolve(ctx, "another"); !errors.Is(err, ai.ErrStorage) {
		t.Fatalf("another subject: %v", err)
	}
}

func TestModelLockAcrossReplicas(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	url := dbtest.New(t)
	first, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(first.Close)
	other, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(other.Close)
	a, b := judge.Models{Locks: first}, judge.Models{Locks: other}
	org := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	another := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	if _, err := other.Exec(ctx, "SET lock_timeout = '500ms'"); err != nil {
		t.Fatal(err)
	}
	noop := func(judge.LockedModel) error { return nil }
	err = a.WithLock(ctx, org, func(judge.LockedModel) error {
		if err := b.WithLock(ctx, another, noop); err != nil {
			return err
		}
		err := b.WithLock(ctx, org, noop)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
			return fmt.Errorf("expected lock timeout, got %w", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.WithLock(ctx, org, noop); err != nil {
		t.Fatal(err)
	}
}

func TestOwnModelEdits(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	url := dbtest.New(t)
	if err := db.Migrate(ctx, url, slog.Default()); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	locks, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(locks.Close)
	if err := ai.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	q := sqlcgen.New(pool)
	org := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	if err := q.InsertOrganization(ctx, sqlcgen.InsertOrganizationParams{ID: org, Name: "Example"}); err != nil {
		t.Fatal(err)
	}
	m := judge.Models{Locks: locks, Pool: pool, Store: ai.Postgres{Pool: pool}, Config: ai.Config{AllowOwn: true}, Key: ai.NewSecret(strings.Repeat("x", 32))}
	draft := ai.Credentials{Model: ai.Model{Provider: ai.OpenAI, Endpoint: "https://first.example/v1", Name: "first"}, Key: ai.NewSecret("example")}
	if err := m.SaveOwn(ctx, org, draft, "DE"); err != nil {
		t.Fatal(err)
	}
	user, err := q.InsertUser(ctx, sqlcgen.InsertUserParams{ID: org, Issuer: "example", Subject: "person", Email: "owner@example.com", Name: "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	if err := q.InsertMembership(ctx, sqlcgen.InsertMembershipParams{OrganizationID: org, UserID: user, Role: "owner"}); err != nil {
		t.Fatal(err)
	}
	m.Policy = config.ModelPolicy{ProviderName: "Shared", ProviderCountry: "DE"}
	m.Config.Operator = &ai.Credentials{Model: ai.Model{Provider: ai.OpenAI, Endpoint: "http://localhost/v1", Name: "shared"}}
	m.Config.AllowLocalOperator = true
	selection := func() judge.Selection {
		t.Helper()
		v, err := m.Selection(ctx, org)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	initial := selection()
	if initial.ID == "" || initial.Recipient != "first.example" || initial.Activation != uuid.Nil || !initial.SharedEligible {
		t.Fatal("expected inactive own selection")
	}
	enable := func() {
		t.Helper()
		v := selection()
		if v.ID == "" {
			t.Fatal("no recipient")
		}
		if err := m.Activate(ctx, org, v.ID); err != nil {
			t.Fatal(err)
		}
	}
	check := func(enabled bool, country string) {
		t.Helper()
		row, err := q.ModelSettings(ctx, org)
		if err != nil {
			t.Fatal(err)
		}
		if row.Enabled != enabled || (row.ActivationID != nil) != enabled || (row.ConfirmedRecipient != nil) != enabled || (row.OwnCountry == nil) != (country == "") || row.OwnCountry != nil && *row.OwnCountry != country {
			t.Fatal("unexpected consent or country")
		}
	}
	enable()
	first := selection().Activation
	if first == uuid.Nil {
		t.Fatal("missing activation")
	}
	if err := m.Activate(ctx, org, ""); err != nil {
		t.Fatal(err)
	}
	check(false, "DE")
	enable()
	if second := selection().Activation; second == first || second == uuid.Nil {
		t.Fatal("reused consent")
	}
	draft.Key = ai.Secret{}
	changed := draft
	changed.Model.Endpoint = "https://second.example/v1"
	if err := m.SaveOwn(ctx, org, changed, "US"); !errors.Is(err, ai.ErrInvalid) {
		t.Fatalf("reuse at another endpoint: %v", err)
	}
	check(true, "DE")
	draft.Model.Name = "second"
	if err := m.SaveOwn(ctx, org, draft, "FR"); err != nil {
		t.Fatal(err)
	}
	check(false, "FR")
	if err := m.Activate(ctx, org, initial.ID); !errors.Is(err, judge.ErrSelection) {
		t.Fatalf("stale confirmation: %v", err)
	}
	svc, err := ai.New(m.Config, m.Store, m.Key)
	if err != nil {
		t.Fatal(err)
	}
	if choice, err := svc.Resolve(ctx, org.String()); err != nil || choice.Model != draft.Model {
		t.Fatalf("retained key: %v", err)
	}
	enable()
	m.Config.AllowOwn = false
	m.Key = ai.Secret{}
	if v := selection(); v.Activation != uuid.Nil || v.Choice.Source != ai.Operator {
		t.Fatal("shared model inherited own consent")
	}
	if err := m.RemoveOwn(ctx, org); err != nil {
		t.Fatal(err)
	}
	check(false, "")
	enable()
	shared := selection()
	if shared.Activation == uuid.Nil || shared.OwnSaved {
		t.Fatal("shared activation failed")
	}
	m.Policy.ProviderCountry = "US"
	if v := selection(); v.ID != "" || v.Activation != uuid.Nil || v.SharedEligible {
		t.Fatal("ineligible shared model")
	}
	if err := m.Activate(ctx, org, shared.ID); !errors.Is(err, judge.ErrSelection) {
		t.Fatalf("location change: %v", err)
	}
	if err := m.Activate(ctx, org, ""); err != nil {
		t.Fatal(err)
	}
	if record, err := m.Store.Read(ctx, org.String()); err != nil || record != nil {
		t.Fatalf("record remains after removal: %v", err)
	}
}

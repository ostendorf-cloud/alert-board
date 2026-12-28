// SPDX-License-Identifier: Elastic-2.0

package judge_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/google/uuid"
	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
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

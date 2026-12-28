// SPDX-License-Identifier: Elastic-2.0

package judge

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/config"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// Models coordinates settings writes and dispatch across replicas. Locks
// must use a separate pool because ai-go opens its own transactions.
type Models struct {
	Locks     *pgxpool.Pool
	Pool      *pgxpool.Pool
	Policy    config.ModelPolicy
	Store     ai.Store
	Config    ai.Config
	Key       ai.Secret
	Admission ai.Admission
}

// LockedModel is valid only inside WithLock.
type LockedModel struct {
	models  Models
	subject string
}

// WithLock serializes changes even before the first settings row exists.
// Authorize inside fn and make network calls only after WithLock succeeds.
func (m Models) WithLock(ctx context.Context, org uuid.UUID, fn func(LockedModel) error) error {
	return db.InTx(ctx, m.Locks, func(q *sqlcgen.Queries) error {
		if err := q.LockModelSettings(ctx, org); err != nil {
			return fmt.Errorf("lock organization model: %w", err)
		}
		return fn(LockedModel{models: m, subject: org.String()})
	})
}

// Snapshot binds Resolve, Complete and synthetic tests to one credential
// record. Admission still uses the live accounting store.
func (l LockedModel) Snapshot(ctx context.Context, eligible bool) (*ai.Service, error) {
	m := l.models
	frozen := snapshot{subject: l.subject}
	if m.Config.AllowOwn {
		record, err := m.Store.Read(ctx, l.subject)
		if err != nil {
			return nil, fmt.Errorf("read organization model: %w", err)
		}
		frozen.record = record
	}
	m.Admission.OperatorSubjects = []string{}
	if eligible {
		m.Admission.OperatorSubjects = []string{l.subject}
	} else {
		m.Config.Operator = nil
		m.Config.OperatorReasoningEffort = ""
	}
	svc, err := ai.NewWithAdmission(m.Config, frozen, m.Key, m.Admission)
	if err != nil {
		return nil, fmt.Errorf("prepare organization model: %w", err)
	}
	return svc, nil
}

type snapshot struct {
	subject string
	record  *ai.Record
}

func (s snapshot) Read(_ context.Context, id string) (*ai.Record, error) {
	if id != s.subject {
		return nil, ai.ErrForbidden
	}
	return s.record, nil
}

func (snapshot) Edit(context.Context, string, func(*ai.Record) (*ai.Record, error)) error {
	return ai.ErrForbidden
}

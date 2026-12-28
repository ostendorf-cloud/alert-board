// SPDX-License-Identifier: Elastic-2.0

package judge

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// SaveOwn replaces the saved model. An omitted key asks ai-go to retain
// the key for the same provider and endpoint.
func (m Models) SaveOwn(ctx context.Context, org uuid.UUID, draft ai.Credentials, country string) error {
	if !m.Config.AllowOwn {
		return ai.ErrForbidden
	}
	if strings.TrimSpace(country) == "" {
		return ai.ErrInvalid
	}
	return m.edit(ctx, org, &country, func(s *ai.Service) error {
		return s.Save(ctx, org.String(), draft)
	})
}

// RemoveOwn clears both the configuration and its key, even after the
// operator has disabled own models or withdrawn the sealing key.
func (m Models) RemoveOwn(ctx context.Context, org uuid.UUID) error {
	return m.edit(ctx, org, nil, func(s *ai.Service) error {
		return s.Remove(ctx, org.String())
	})
}

// Stage validation and encryption before ending consent. ai-go commits
// independently, so clear the old declaration durably before writing the
// new record. An interrupted save then has no confirmed processing country.
func (m Models) edit(ctx context.Context, org uuid.UUID, country *string, change func(*ai.Service) error) error {
	return m.WithLock(ctx, org, func(l LockedModel) error {
		pending := pendingEdit{snapshot: snapshot{subject: l.subject}}
		if country != nil {
			old, err := m.Store.Read(ctx, l.subject)
			if err != nil {
				return fmt.Errorf("read saved model: %w", err)
			}
			pending.record = old
		}
		editor, err := ai.New(ai.Config{AllowOwn: m.Config.AllowOwn}, &pending, m.Key)
		if err != nil {
			return fmt.Errorf("prepare model edit: %w", err)
		}
		if err := change(editor); err != nil {
			return fmt.Errorf("validate model edit: %w", err)
		}
		q := sqlcgen.New(m.Pool)
		if err := q.SetModelCountry(ctx, sqlcgen.SetModelCountryParams{OrganizationID: org}); err != nil {
			return fmt.Errorf("end model consent: %w", err)
		}
		if err := m.Store.Edit(ctx, l.subject, func(*ai.Record) (*ai.Record, error) { return pending.record, nil }); err != nil {
			return fmt.Errorf("write saved model: %w", err)
		}
		if country != nil {
			if err := q.SetModelCountry(ctx, sqlcgen.SetModelCountryParams{OrganizationID: org, OwnCountry: country}); err != nil {
				return fmt.Errorf("save model country: %w", err)
			}
		}
		return nil
	})
}

type pendingEdit struct{ snapshot }

func (p *pendingEdit) Edit(ctx context.Context, id string, change func(*ai.Record) (*ai.Record, error)) error {
	old, err := p.Read(ctx, id)
	if err != nil {
		return err
	}
	next, err := change(old)
	if err != nil {
		return err
	}
	p.record = next
	return nil
}

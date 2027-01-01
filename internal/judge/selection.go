// SPDX-License-Identifier: Elastic-2.0

package judge

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"github.com/google/uuid"
	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// ErrSelection means the owner must review the current recipient again.
var ErrSelection = errors.New("model selection unavailable or changed")

// Selection contains the disclosed recipient and a service bound to it.
// Only a matching, nonzero Activation authorizes sending alert data.
type Selection struct {
	Language               string
	Choice                 ai.Choice
	Recipient, Country, ID string
	SharedEligible         bool
	OwnSaved               bool
	Activation             uuid.UUID
	Service                *ai.Service
	sortingErr             error
}

// Selection checks the owner separately from ai-go resolution. A test can
// use the service without consent only for the synthetic capability request.
func (m Models) Selection(ctx context.Context, org uuid.UUID) (Selection, error) {
	var result Selection
	err := m.WithLock(ctx, org, func(l LockedModel) error {
		var err error
		result, err = l.selection(ctx, org)
		return err
	})
	if err != nil {
		return Selection{}, err
	}
	return result, nil
}

// SortingSelection also reports failures that leave settings editable.
func (m Models) SortingSelection(ctx context.Context, org uuid.UUID) (Selection, error) {
	return forSorting(m.Selection(ctx, org))
}

func forSorting(v Selection, err error) (Selection, error) {
	if err != nil {
		return Selection{}, err
	}
	return v, v.sortingErr
}

func (l LockedModel) selection(ctx context.Context, org uuid.UUID) (Selection, error) {
	m := l.models
	q := sqlcgen.New(m.Pool)
	row, err := q.ModelSettings(ctx, org)
	if err != nil && !db.IsNoRows(err) {
		return Selection{}, fmt.Errorf("read consent: %w", err)
	}
	email, err := q.ModelOwnerEmail(ctx, org)
	if err != nil && !db.IsNoRows(err) {
		return Selection{}, fmt.Errorf("read model owner: %w", err)
	}
	eligible := err == nil && m.Config.Operator != nil && m.Policy.AllowsShared(email)
	svc, err := l.Snapshot(ctx, eligible)
	if err != nil {
		return Selection{}, err
	}
	if row.JudgmentLanguage == "" {
		row.JudgmentLanguage = "en-US"
	}
	result := Selection{Language: row.JudgmentLanguage, Service: svc, SharedEligible: eligible, OwnSaved: row.OwnCountry != nil}
	choice, err := svc.Resolve(ctx, l.subject)
	if errors.Is(err, ai.ErrKey) {
		// Keep removal and replacement available after loss of a sealing key.
		// Do not expose a selection that can be activated or tested.
		result.OwnSaved = true
		if row.Enabled {
			result.sortingErr = ai.ErrKey
		}
		return result, nil
	}
	if errors.Is(err, ai.ErrNoModel) {
		return result, nil
	}
	if err != nil {
		return Selection{}, fmt.Errorf("resolve model: %w", err)
	}
	result.Choice = choice
	if choice.Source == ai.Own {
		result.OwnSaved = true
		if row.OwnCountry == nil {
			return result, nil
		}
		endpoint, err := url.Parse(choice.Model.Endpoint)
		if err != nil {
			return Selection{}, ai.ErrInvalid
		}
		result.Recipient, result.Country = endpoint.Host, *row.OwnCountry
	} else {
		result.Recipient, result.Country = m.Policy.ProviderName, m.Policy.ProviderCountry
	}
	// Bind even a private operator path without publishing it to the browser.
	identity, err := json.Marshal([]string{org.String(), string(choice.Source), string(choice.Model.Provider), choice.Model.Endpoint, choice.Model.Name, result.Recipient, result.Country})
	if err != nil {
		return Selection{}, fmt.Errorf("encode model selection: %w", err)
	}
	result.ID = fmt.Sprintf("%x", sha256.Sum256(identity))
	if row.Enabled && row.ConfirmedRecipient != nil && *row.ConfirmedRecipient == result.ID && row.ActivationID != nil {
		result.Activation = *row.ActivationID
	}
	return result, nil
}

// Activate starts a new consent period for the disclosed selection. An
// empty ID disables sorting without needing to read any stored credential.
func (m Models) Activate(ctx context.Context, org uuid.UUID, id string) error {
	return m.WithLock(ctx, org, func(l LockedModel) error {
		args := sqlcgen.SetModelActivationParams{OrganizationID: org}
		if id != "" {
			selected, err := l.selection(ctx, org)
			if err != nil {
				return err
			}
			if selected.ID != id {
				return ErrSelection
			}
			args.Enabled = true
			args.ConfirmedRecipient = &id
		}
		if err := sqlcgen.New(m.Pool).SetModelActivation(ctx, args); err != nil {
			return fmt.Errorf("change model consent: %w", err)
		}
		return nil
	})
}

func sameActivation(a, b *uuid.UUID) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// Active lists organizations still eligible for model sorting at summary time.
func (s *Service) Active(ctx context.Context) ([]uuid.UUID, error) {
	active := []uuid.UUID{}
	if s == nil {
		return active, nil
	}
	q := sqlcgen.New(s.o.Pool)
	var after uuid.UUID
	for {
		rows, err := q.EnabledOrganizations(ctx, sqlcgen.EnabledOrganizationsParams{After: after, MaxRows: 100})
		if err != nil {
			return nil, fmt.Errorf("list enabled organizations: %w", err)
		}
		for _, org := range rows {
			v, err := s.o.Models.SortingSelection(ctx, org)
			if err != nil {
				Warn(ctx, s.o.Logger, org, "select model for summary", err)
			} else if v.Activation != uuid.Nil {
				active = append(active, org)
			}
			after = org
		}
		if len(rows) < 100 {
			return active, nil
		}
	}
}

// SetLanguage leaves the recipient and activation unchanged.
func (m Models) SetLanguage(ctx context.Context, org uuid.UUID, language string) error {
	return m.WithLock(ctx, org, func(_ LockedModel) error {
		if err := sqlcgen.New(m.Pool).SetJudgmentLanguage(ctx, sqlcgen.SetJudgmentLanguageParams{OrganizationID: org, JudgmentLanguage: language}); err != nil {
			return fmt.Errorf("save judgment language: %w", err)
		}
		return nil
	})
}

// TaskActivation checks the current recipient and accounting without making another model call.
func (l LockedModel) TaskActivation(ctx context.Context, org uuid.UUID) (uuid.UUID, error) {
	v, err := forSorting(l.selection(ctx, org))
	if err != nil || v.Activation == uuid.Nil {
		return uuid.Nil, err
	}
	usage, err := sqlcgen.New(l.models.Pool).CurrentBudget(ctx, sqlcgen.CurrentBudgetParams{SubjectID: l.subject, Source: string(v.Choice.Source)})
	if err != nil {
		return uuid.Nil, err
	}
	a := l.models.Admission
	limit := a.OwnLimit
	if v.Choice.Source != ai.Own {
		limit = a.OperatorLimit
		if a.InstallationLimit != nil && usage.Total >= *a.InstallationLimit {
			return uuid.Nil, nil
		}
	}
	if limit != nil && usage.Used >= *limit {
		return uuid.Nil, nil
	}
	return v.Activation, nil
}

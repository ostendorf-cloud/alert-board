// SPDX-License-Identifier: Elastic-2.0

package ticket

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
	"github.com/ostendorf-cloud/alert-board/internal/windkraft"
)

// KindWindkraft identifies a windkraft project.
const KindWindkraft = "windkraft"

// ErrInvalid indicates an invalid address, token or ticket draft.
var ErrInvalid = errors.New("invalid ticket request")

var reasons = map[string]string{
	"access":      "Make a Windkraft token with Create tasks access.",
	"old":         "Check the API address and the Windkraft version.",
	"invalid":     "The Windkraft token is invalid or expired.",
	"forbidden":   "The Windkraft token lacks permission.",
	"limited":     "Windkraft limits requests. Try again later.",
	"refused":     "Windkraft refused the request. Check whether the project is archived.",
	"unreachable": "Cannot reach Windkraft. Use a public HTTPS address.",
	"unclear":     "The task may exist. Check Windkraft before trying again.",
	"renew":       "Enter the Windkraft token again.",
	"project":     "Choose a project from the list.",
}

func windkraftFailure(err error) *FailedError {
	reason := "unreachable"
	if f, ok := errors.AsType[*windkraft.Failure](err); ok {
		reason = f.Reason
	}
	return &FailedError{"windkraft_" + reason, reasons[reason]}
}

func sealContext(org uuid.UUID, server string, project uuid.UUID) string {
	return "windkraft:" + org.String() + ":" + server + ":" + project.String()
}

// Projects verifies the credentials without keeping them.
func (s *Service) Projects(ctx context.Context, raw string, token secret.String) (string, []windkraft.Project, error) {
	server, ok := windkraft.Server(raw, token)
	if !ok {
		return "", nil, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()
	projects, err := s.o.Windkraft.Projects(ctx, server, token)
	if err != nil {
		return "", nil, windkraftFailure(err)
	}
	return server, projects, nil
}

// AddProject checks membership again before replacing the sealed token.
func (s *Service) AddProject(ctx context.Context, org uuid.UUID, raw string, token secret.String, id uuid.UUID) (Target, error) {
	server, projects, err := s.Projects(ctx, raw, token)
	if err != nil {
		return Target{}, err
	}
	for _, p := range projects {
		if p.ID != id {
			continue
		}
		sealed, key, err := s.o.Cipher.Seal(token, sealContext(org, server, id))
		if err != nil {
			return Target{}, err
		}
		row, err := sqlcgen.New(s.o.Pool).UpsertWindkraftTarget(ctx, sqlcgen.UpsertWindkraftTargetParams{
			ID: uuid.Must(uuid.NewV7()), OrganizationID: org, ServerUrl: &server, ProjectID: &id, ProjectName: &p.Name, Token: sealed, KeyID: &key,
		})
		if err != nil {
			return Target{}, fmt.Errorf("save windkraft project: %w", err)
		}
		return Target{ID: row.ID, Kind: KindWindkraft, ServerURL: &server, ProjectID: &id, ProjectName: &p.Name, CreatedAt: row.CreatedAt}, nil
	}
	return Target{}, &FailedError{"windkraft_project", reasons["project"]}
}

func (s *Service) sendTask(ctx context.Context, t sqlcgen.Target, d Draft) (confirmation, error) {
	token, err := s.o.Cipher.Open(t.Token, *t.KeyID, sealContext(t.OrganizationID, *t.ServerUrl, *t.ProjectID))
	if err != nil {
		return confirmation{}, &windkraft.Failure{Reason: "renew"}
	}
	task, err := s.o.Windkraft.Create(ctx, *t.ServerUrl, token, windkraft.Draft{Project: *t.ProjectID, Title: d.Title, Description: d.Body, State: *d.State})
	if err != nil {
		return confirmation{}, err
	}
	result := confirmation{number: task.Number}
	if task.URL != "" {
		result.url = &task.URL
	}
	return result, nil
}

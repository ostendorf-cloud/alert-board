// SPDX-License-Identifier: Elastic-2.0

// Package ticket manages the targets of an organization and creates tickets from alerts. A ticket
// links one episode to a GitHub issue or windkraft task.
package ticket

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ostendorf-cloud/alert-board/internal/windkraft"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/events"
	"github.com/ostendorf-cloud/alert-board/internal/github"
	"github.com/ostendorf-cloud/alert-board/internal/page"
	"github.com/ostendorf-cloud/alert-board/internal/seal"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// CallbackPath is the path of the return address at GitHub.
const CallbackPath = "/v1/github/callback"

// KindGitHub is the kind of a GitHub repository.
const KindGitHub = "github"

const (
	// stateTTL is how long adding a repository may take at GitHub.
	stateTTL = 10 * time.Minute
	// retryAfter is how long an unconfirmed ticket is not claimed again.
	retryAfter = time.Minute
	// finishTimeout bounds all calls to GitHub of one return. It ends well before the server stops
	// writing, so that the browser still gets its redirect.
	finishTimeout = 20 * time.Second
	// createTimeout bounds the calls for one ticket or project lookup.
	createTimeout = 20 * time.Second
	// storeTimeout bounds the writes that record the result of a ticket request.
	storeTimeout = 5 * time.Second
	// maxTickets is how many tickets one alert returns.
	maxTickets = 50
	// stateContext binds the sealed state to its use.
	stateContext = "github-target"
)

// The results of adding a repository, as the web app reads them.
const (
	Added        = ""
	Denied       = "denied"
	NotAvailable = "not_available"
	Failed       = "failed"
)

var (
	// ErrNotConfigured says that the server has no GitHub App.
	ErrNotConfigured = errors.New("no GitHub App is set up")
	// ErrNotFound says that the organization has no such target or alert.
	ErrNotFound = errors.New("not found")
	// ErrRepository says that the text is not a repository as owner/name.
	ErrRepository = errors.New("not a repository")
	// ErrExists says that the ticket exists or is being created.
	ErrExists = errors.New("the ticket exists")
	// ErrLimited says that the organization asked too often.
	ErrLimited = errors.New("too many requests")
)

// FailedError reports a refused or unconfirmed request. Both fields are fixed
// values that hold nothing of the answer: Code for a program, Reason in English for a person.
type FailedError struct{ Code, Reason string }

func (e *FailedError) Error() string { return e.Reason }

var (
	failedUnclear     = FailedError{"unclear", "GitHub did not answer clearly, so the issue may exist. Look in the repository before you create it again."}
	failedOff         = FailedError{"issues_off", "Issues are switched off in this repository."}
	failedForbidden   = FailedError{"not_permitted", "The GitHub App may not create issues in this repository."}
	failedUnavailable = FailedError{"repository_unavailable", "The repository is not available to the GitHub App."}
	failedRefused     = FailedError{"refused", "GitHub did not accept the title or the text."}
	failedLimited     = FailedError{"limited", "GitHub limits the requests. Try again later."}
	failedUnreachable = FailedError{"unreachable", "GitHub did not answer. No issue was created."}
)

var repositoryName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,38}/[A-Za-z0-9._-]{1,100}$`)

// ValidRepository reports whether value has the form owner/name.
func ValidRepository(value string) bool {
	_, name, _ := strings.Cut(value, "/")
	return repositoryName.MatchString(value) && name != "." && name != ".."
}

// Options are the inputs of a Service.
type Options struct {
	Pool *pgxpool.Pool
	// Cipher seals GitHub state and windkraft tokens.
	Cipher *seal.Cipher
	// GitHub is nil when no App is set up.
	GitHub    *github.Client
	Windkraft *windkraft.Client
	// AppURL is the address of the web app. GitHub returns there, because only it has the session.
	AppURL string
	Logger *slog.Logger
	Now    func() time.Time
	// FinishTimeout bounds all calls to GitHub of one return. Zero means 20 seconds.
	FinishTimeout time.Duration
}

// Service manages targets and tickets.
type Service struct{ o Options }

// New builds a Service.
func New(o Options) *Service {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.FinishTimeout == 0 {
		o.FinishTimeout = finishTimeout
	}
	return &Service{o: o}
}

// Target is a repository or project of an organization.
type Target struct {
	ID          uuid.UUID
	Kind        string
	Repository  *string
	ServerURL   *string
	ProjectID   *uuid.UUID
	ProjectName *string
	CreatedAt   time.Time
}

// Ticket links an episode to a destination. Number marks confirmation.
type Ticket struct {
	Automatic, Shared, Refused bool
	ID                         uuid.UUID
	EpisodeID                  uuid.UUID
	TargetID                   uuid.UUID
	Kind                       string
	Repository                 *string
	ProjectName                *string
	Number                     *int64
	URL                        *string
	RequestedAt                time.Time
}

// InstallURL is where to install the App, or empty when none is set up.
func (s *Service) InstallURL() string {
	if s.o.GitHub == nil {
		return ""
	}
	return s.o.GitHub.InstallURL()
}

// Configured reports whether a GitHub App is set up.
func (s *Service) Configured() bool { return s.o.GitHub != nil }

// Targets returns one page of the targets.
func (s *Service) Targets(ctx context.Context, organizationID uuid.UUID, p page.Request) ([]Target, string, error) {
	rows, err := sqlcgen.New(s.o.Pool).ListTargets(ctx, sqlcgen.ListTargetsParams{OrganizationID: organizationID, After: p.Cursor, MaxRows: p.Rows()})
	if err != nil {
		return nil, "", fmt.Errorf("list the targets: %w", err)
	}
	out := make([]Target, len(rows))
	for i, r := range rows {
		out[i] = Target{ID: r.ID, Kind: r.Kind, Repository: r.Repository, ServerURL: r.ServerUrl, ProjectID: r.ProjectID, ProjectName: r.ProjectName, CreatedAt: r.CreatedAt}
	}
	out, next := page.Cut(p, out, func(t Target) uuid.UUID { return t.ID })
	return out, next, nil
}

// DeleteTarget removes a target. Its tickets stay.
func (s *Service) DeleteTarget(ctx context.Context, organizationID, id uuid.UUID) error {
	now := s.o.Now()
	return db.InTx(ctx, s.o.Pool, func(q *sqlcgen.Queries) error {
		if _, err := q.LockAutomation(ctx, organizationID); err != nil {
			return err
		}
		if err := q.RemoveDefault(ctx, sqlcgen.RemoveDefaultParams{ID: organizationID, DefaultTargetID: &id}); err != nil {
			return err
		}
		if err := q.BlockRoute(ctx, sqlcgen.BlockRouteParams{OrganizationID: organizationID, OverrideTargetID: &id}); err != nil {
			return err
		}
		n, err := q.DeleteTarget(ctx, sqlcgen.DeleteTargetParams{OrganizationID: organizationID, ID: id, Now: &now})
		if err != nil {
			return fmt.Errorf("delete the target: %w", err)
		}
		if n == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// Reservations counts automatic sends across all destinations today.
func (s *Service) Reservations(ctx context.Context, q *sqlcgen.Queries, org uuid.UUID) (int64, error) {
	day := s.o.Now().UTC().Truncate(24 * time.Hour)
	return q.CountReservations(ctx, sqlcgen.CountReservationsParams{OrganizationID: org, DayStart: day, DayEnd: day.Add(24 * time.Hour)})
}

// state goes to GitHub and back, sealed, so that no table is needed.
type state struct {
	Organization uuid.UUID `json:"o"`
	User         uuid.UUID `json:"u"`
	Session      uuid.UUID `json:"s"`
	Repository   string    `json:"r"`
	Locale       string    `json:"l"`
	Verifier     string    `json:"v"`
	Expires      time.Time `json:"e"`
}

// Caller is the signed-in person of a request.
type Caller struct {
	User    uuid.UUID
	Session uuid.UUID
}

func (s *Service) seal(v state) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("encode the state: %w", err)
	}
	sealed, keyID, err := s.o.Cipher.Seal(secret.String(raw), stateContext)
	if err != nil {
		return "", err
	}
	return keyID + "." + base64.RawURLEncoding.EncodeToString(sealed), nil
}

func (s *Service) open(value string) (state, bool) {
	var v state
	keyID, encoded, _ := strings.Cut(value, ".")
	sealed, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil {
		return v, false
	}
	raw, err := s.o.Cipher.Open(sealed, keyID, stateContext)
	if err != nil {
		return v, false
	}
	return v, json.Unmarshal([]byte(raw.Reveal()), &v) == nil
}

// Start begins to add a repository and returns the page of GitHub to send the person to.
func (s *Service) Start(_ context.Context, organizationID uuid.UUID, c Caller, repository, locale string) (string, error) {
	if s.o.GitHub == nil {
		return "", ErrNotConfigured
	}
	if !ValidRepository(repository) {
		return "", ErrRepository
	}
	verifier := oauth2.GenerateVerifier()
	sealed, err := s.seal(state{
		Organization: organizationID, User: c.User, Session: c.Session, Repository: repository, Locale: locale,
		Verifier: verifier, Expires: s.o.Now().Add(stateTTL),
	})
	if err != nil {
		return "", err
	}
	return s.o.GitHub.AuthorizeURL(sealed, verifier, s.o.AppURL+CallbackPath), nil
}

// Return is what GitHub sends back with the browser.
type Return struct {
	State string
	Code  string
	// Refused is set when the person did not confirm.
	Refused bool
}

// Finished is how adding a repository ended.
type Finished struct {
	// Locale is the language it started in, as far as the state could be read.
	Locale string
	// Result is Added or the code of what went wrong.
	Result string
}

// Finish saves the repository of a state when the person may add it. allow counts the call for the
// organization of the state. The error is for the log.
func (s *Service) Finish(ctx context.Context, c Caller, r Return, allow func(organizationID uuid.UUID) bool) (Finished, error) {
	out := Finished{Locale: "en-US", Result: Failed}
	if s.o.GitHub == nil {
		return out, ErrNotConfigured
	}
	v, ok := s.open(r.State)
	if !ok || v.User != c.User || v.Session != c.Session || !s.o.Now().Before(v.Expires) {
		return out, errors.New("the state does not belong to this session or is too old")
	}
	out.Locale = v.Locale
	q := sqlcgen.New(s.o.Pool)
	// The person may have lost the organization since the start.
	if _, err := q.GetMembershipRole(ctx, sqlcgen.GetMembershipRoleParams{OrganizationID: v.Organization, UserID: c.User}); err != nil {
		return out, fmt.Errorf("check the membership: %w", err)
	}
	if !allow(v.Organization) {
		return out, ErrLimited
	}
	if r.Refused {
		out.Result = Denied
		return out, nil
	}
	repo, err := s.verify(ctx, v, r.Code)
	if errors.Is(err, github.ErrNotAvailable) {
		out.Result = NotAvailable
		return out, nil
	}
	if err != nil {
		return out, err
	}
	err = q.UpsertTarget(ctx, sqlcgen.UpsertTargetParams{
		ID: uuid.Must(uuid.NewV7()), OrganizationID: v.Organization, Repository: &repo.Name,
		RepositoryID: &repo.ID, InstallationID: &repo.InstallationID,
	})
	if err != nil {
		return out, fmt.Errorf("save the target: %w", err)
	}
	out.Result = Added
	return out, nil
}

// verify signs the person in at GitHub and checks that they may add the repository of the state.
func (s *Service) verify(ctx context.Context, v state, code string) (github.Repository, error) {
	ctx, cancel := context.WithTimeout(ctx, s.o.FinishTimeout)
	defer cancel()
	login, err := s.o.GitHub.Login(ctx, code, v.Verifier, s.o.AppURL+CallbackPath)
	if err != nil {
		return github.Repository{}, err
	}
	return s.o.GitHub.Access(ctx, v.Repository, login)
}

// Draft is what a person sends to create a ticket.
type Draft struct {
	TargetID uuid.UUID
	Title    string
	Body     string
	State    *string
}

// Create creates a ticket for the latest episode of an alert. The work goes on when ctx ends, so
// that a closed page does not lose the link.
func (s *Service) Create(ctx context.Context, organizationID, alertID uuid.UUID, d Draft) (Ticket, error) {
	var target sqlcgen.Target
	var claim sqlcgen.Ticket
	now := s.o.Now()
	err := db.InTx(ctx, s.o.Pool, func(q *sqlcgen.Queries) error {
		if _, err := q.LockAutomation(ctx, organizationID); err != nil {
			return err
		}
		var err error
		target, err = q.GetTarget(ctx, sqlcgen.GetTargetParams{OrganizationID: organizationID, ID: d.TargetID})
		if db.IsNoRows(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("find the target: %w", err)
		}
		switch {
		case target.Kind == KindWindkraft:
			if d.State == nil || (*d.State != "new" && *d.State != "backlog") || utf8.RuneCountInString(d.Title) > 200 {
				return ErrInvalid
			}
		case d.State != nil:
			return ErrInvalid
		case s.o.GitHub == nil:
			return ErrNotFound
		}
		episode, err := q.LatestEpisode(ctx, sqlcgen.LatestEpisodeParams{OrganizationID: organizationID, AlertID: alertID})
		if db.IsNoRows(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("find the episode: %w", err)
		}

		claim, err = q.ClaimTicket(ctx, sqlcgen.ClaimTicketParams{
			ID: uuid.Must(uuid.NewV7()), OrganizationID: organizationID, AlertID: alertID, EpisodeID: episode.ID,
			TargetID: target.ID, Repository: target.Repository, ProjectName: target.ProjectName, RequestedAt: now, RetryBefore: now.Add(-retryAfter),
		})
		if db.IsNoRows(err) {
			return ErrExists
		}
		if err != nil {
			return fmt.Errorf("claim the ticket: %w", err)
		}

		return nil
	})
	if err != nil {
		return Ticket{}, err
	}
	ctx = context.WithoutCancel(ctx)
	result, err := s.send(ctx, target, d)

	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	q := sqlcgen.New(s.o.Pool)
	if err != nil {
		s.log(ctx, target.ID, err)
		failed := failure(err)
		if failed.Code == "unclear" || failed.Code == "windkraft_unclear" {
			s.publish(ctx, organizationID)
			return Ticket{}, &failed
		}
		if claim.AutomaticReservedAt != nil {
			if err := q.RefuseTask(ctx, sqlcgen.RefuseTaskParams{OrganizationID: organizationID, ID: claim.ID}); err != nil {
				return Ticket{}, err
			}
			s.publish(ctx, organizationID)
			return Ticket{}, &failed
		}
		release := sqlcgen.ReleaseTicketParams{OrganizationID: organizationID, ID: claim.ID, RequestedAt: claim.RequestedAt}
		if rerr := q.ReleaseTicket(ctx, release); rerr != nil {
			return Ticket{}, fmt.Errorf("release the ticket: %w", rerr)
		}
		// A retry removes the unconfirmed entry that open pages still show.
		s.publish(ctx, organizationID)
		return Ticket{}, &failed
	}
	row, err := q.ConfirmTicket(ctx, sqlcgen.ConfirmTicketParams{
		OrganizationID: organizationID, ID: claim.ID, Repository: result.repository, Number: result.number, Url: result.url,
	})
	if err != nil {
		return Ticket{}, fmt.Errorf("save the ticket: %w", err)
	}
	s.publish(ctx, organizationID)
	if target.Kind == KindWindkraft {
		if err := q.QueueTaskReferences(ctx, sqlcgen.QueueTaskReferencesParams{OrganizationID: organizationID, Sender: &row.ID, Now: s.o.Now()}); err != nil {
			return Ticket{}, err
		}
	}
	return ticketOf(row, target.Kind), nil
}

type confirmation struct {
	repository, url *string
	number          int64
}

func (s *Service) send(ctx context.Context, target sqlcgen.Target, d Draft) (confirmation, error) {
	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()
	if target.Kind == KindWindkraft {
		return s.sendTask(ctx, target, d)
	}
	repo, token, err := s.o.GitHub.Open(ctx, *target.InstallationID, *target.RepositoryID)
	if err != nil {
		return confirmation{}, err
	}
	// The list shows the current name. A failed write leaves the old one and stops nothing.
	err = sqlcgen.New(s.o.Pool).RenameTarget(ctx, sqlcgen.RenameTargetParams{OrganizationID: target.OrganizationID, ID: target.ID, Repository: &repo.Name})
	if err != nil {
		s.o.Logger.WarnContext(ctx, "renaming a target failed", "target_id", target.ID, "error", err)
	}
	issue, err := s.o.GitHub.CreateIssue(ctx, token, repo.Name, d.Title, d.Body)
	return confirmation{&repo.Name, &issue.URL, issue.Number}, err
}

// failure maps remote errors to fixed messages.
func failure(err error) FailedError {
	if _, ok := errors.AsType[*windkraft.Failure](err); ok {
		return *windkraftFailure(err)
	}
	if errors.Is(err, github.ErrUnclear) {
		return failedUnclear
	}
	if errors.Is(err, github.ErrNotAvailable) {
		return failedUnavailable
	}
	var status *github.StatusError
	if !errors.As(err, &status) {
		return failedUnreachable
	}
	switch {
	case status.Limited:
		return failedLimited
	case status.Status == http.StatusGone:
		return failedOff
	case status.Status == http.StatusForbidden:
		return failedForbidden
	case status.Status == http.StatusUnauthorized, status.Status == http.StatusNotFound:
		return failedUnavailable
	case status.Status == http.StatusUnprocessableEntity:
		return failedRefused
	default:
		return failedUnreachable
	}
}

// log writes the target and the status only: the title, the text and the answer stay out.
func (s *Service) log(ctx context.Context, targetID uuid.UUID, err error) {
	if f, ok := errors.AsType[*windkraft.Failure](err); ok {
		s.o.Logger.WarnContext(ctx, "creating a task failed", "target_id", targetID, "status", f.Status)
		return
	}
	code := 0
	var status *github.StatusError
	if errors.As(err, &status) {
		code = status.Status
	}
	s.o.Logger.WarnContext(ctx, "creating an issue failed", "target_id", targetID, "status", code,
		"unclear", errors.Is(err, github.ErrUnclear))
}

// publish tells the open pages. A failure only delays what they show.
func (s *Service) publish(ctx context.Context, organizationID uuid.UUID) {
	if err := events.Publish(ctx, sqlcgen.New(s.o.Pool), organizationID, events.Alerts); err != nil {
		s.o.Logger.WarnContext(ctx, "announcing a ticket failed", "error", err)
	}
}

func ticketOf(t sqlcgen.Ticket, kind string) Ticket {
	return Ticket{
		Automatic: t.AutomaticReservedAt != nil, Shared: t.SharedTicketID != nil, Refused: t.Refused, ID: t.ID, EpisodeID: t.EpisodeID, TargetID: t.TargetID, Kind: kind, Repository: t.Repository, ProjectName: t.ProjectName,
		Number: t.Number, URL: t.Url, RequestedAt: t.RequestedAt,
	}
}

// ForAlert returns the tickets of an alert, the newest first.
func (s *Service) ForAlert(ctx context.Context, organizationID, alertID uuid.UUID) ([]Ticket, error) {
	rows, err := sqlcgen.New(s.o.Pool).ListTickets(ctx, sqlcgen.ListTicketsParams{OrganizationID: organizationID, AlertID: alertID, MaxRows: maxTickets})
	if err != nil {
		return nil, fmt.Errorf("list the tickets: %w", err)
	}
	out := make([]Ticket, len(rows))
	for i, r := range rows {
		r.Ticket.Number, r.Ticket.Url, r.Ticket.Refused, r.Ticket.AutomaticReservedAt = r.Confirmed, r.Link, r.Rejected, r.Reserved
		out[i] = ticketOf(r.Ticket, r.Kind)
	}
	return out, nil
}

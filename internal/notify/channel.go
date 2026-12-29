// SPDX-License-Identifier: Elastic-2.0

// Package notify manages the channels of an organization and sends the queued messages.
package notify

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/page"
	"github.com/ostendorf-cloud/alert-board/internal/seal"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
	"github.com/ostendorf-cloud/alert-board/internal/setup"
)

// ErrNotFound says that the organization has no such channel.
var ErrNotFound = errors.New("no such channel")

// Channel is a Telegram chat that gets messages, with the last failure.
type Channel struct {
	ID          uuid.UUID
	Name        string
	ChatID      string
	Language    string
	CreatedAt   time.Time
	LastError   string
	LastErrorAt *time.Time
	// SecretSet says whether a bot token is stored.
	SecretSet bool
	// SecretRenewedAt is when an update last brought a bot token, nil when that is not known.
	SecretRenewedAt *time.Time
}

// Options are the inputs of a Service.
type Options struct {
	Pool   *pgxpool.Pool
	Cipher *seal.Cipher
	// AppURL is the address of the web app, which the messages link to.
	AppURL string
	// Client calls Telegram. The default has a timeout of 10 seconds and follows no redirect.
	Client *http.Client
	// TelegramURL replaces the address of the Bot API. Only tests set it.
	TelegramURL string
	Now         func() time.Time
}

// Service manages the channels and sends the messages.
type Service struct {
	pool     *pgxpool.Pool
	cipher   *seal.Cipher
	appURL   string
	telegram telegram
	now      func() time.Time
}

// New builds a Service.
func New(o Options) *Service {
	if o.Client == nil {
		o.Client = &http.Client{
			Timeout: 10 * time.Second,
			// A redirect would carry the message to another host.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
	}
	if o.TelegramURL == "" {
		o.TelegramURL = TelegramAPI
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return &Service{pool: o.Pool, cipher: o.Cipher, appURL: o.AppURL, telegram: telegram{client: o.Client, baseURL: o.TelegramURL}, now: o.Now}
}

func channelOf(c sqlcgen.Channel) Channel {
	return Channel{ID: c.ID, Name: c.Name, ChatID: c.ChatID, Language: c.Language, CreatedAt: c.CreatedAt, SecretSet: len(c.BotToken) > 0, SecretRenewedAt: c.SecretRenewedAt}
}

func listed(r sqlcgen.ListChannelsRow) Channel {
	c := channelOf(r.Channel)
	// A failed message always says why, so an empty text means that none failed.
	if r.LastError != "" {
		c.LastError, c.LastErrorAt = r.LastError, &r.LastErrorAt
	}
	return c
}

// Input is a new channel.
type Input struct {
	Name     string
	ChatID   string
	Language string
	// Token is the bot token, which is stored encrypted.
	Token secret.String
	// FreeName refuses a name that a live channel has.
	FreeName bool
}

// Create adds a channel.
func (s *Service) Create(ctx context.Context, organizationID uuid.UUID, in Input) (Channel, error) {
	id := uuid.Must(uuid.NewV7())
	sealed, keyID, err := s.cipher.Seal(in.Token, id.String())
	if err != nil {
		return Channel{}, err
	}
	var row sqlcgen.Channel
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		if in.FreeName {
			if err := setup.RequireFreeName(ctx, q, organizationID, func() (uuid.UUID, error) {
				return q.FindChannelByName(ctx, sqlcgen.FindChannelByNameParams{OrganizationID: organizationID, Name: in.Name})
			}); err != nil {
				return err
			}
		}
		var err error
		row, err = q.InsertChannel(ctx, sqlcgen.InsertChannelParams{
			ID: id, OrganizationID: organizationID, Name: in.Name, ChatID: in.ChatID, Language: in.Language, BotToken: sealed, KeyID: keyID,
		})
		if err != nil {
			return fmt.Errorf("insert the channel: %w", err)
		}
		return nil
	})
	return channelOf(row), err
}

// Get returns one channel with its last failure.
func (s *Service) Get(ctx context.Context, organizationID, id uuid.UUID) (Channel, error) {
	return get(ctx, sqlcgen.New(s.pool), organizationID, id)
}

func get(ctx context.Context, q *sqlcgen.Queries, organizationID, id uuid.UUID) (Channel, error) {
	rows, err := q.ListChannels(ctx, sqlcgen.ListChannelsParams{OrganizationID: organizationID, ID: &id, MaxRows: 1})
	if err != nil {
		return Channel{}, fmt.Errorf("find the channel: %w", err)
	}
	if len(rows) == 0 {
		return Channel{}, ErrNotFound
	}
	return listed(rows[0]), nil
}

// List returns one page of the channels.
func (s *Service) List(ctx context.Context, organizationID uuid.UUID, p page.Request) ([]Channel, string, error) {
	rows, err := sqlcgen.New(s.pool).ListChannels(ctx, sqlcgen.ListChannelsParams{OrganizationID: organizationID, After: p.Cursor, MaxRows: p.Rows()})
	if err != nil {
		return nil, "", fmt.Errorf("list the channels: %w", err)
	}
	out := make([]Channel, len(rows))
	for i, r := range rows {
		out[i] = listed(r)
	}
	out, next := page.Cut(p, out, func(c Channel) uuid.UUID { return c.ID })
	return out, next, nil
}

// Change holds the fields of an update. A nil field stays.
type Change struct {
	Name     *string
	ChatID   *string
	Language *string
	Token    *secret.String
}

// Update changes a channel.
func (s *Service) Update(ctx context.Context, organizationID, id uuid.UUID, c Change) (Channel, error) {
	params := sqlcgen.UpdateChannelParams{Now: s.now(), OrganizationID: organizationID, ID: id, Name: c.Name, ChatID: c.ChatID, Language: c.Language}
	if c.Token != nil {
		sealed, keyID, err := s.cipher.Seal(*c.Token, id.String())
		if err != nil {
			return Channel{}, err
		}
		params.BotToken, params.KeyID = sealed, &keyID
	}
	var out Channel
	err := db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		_, err := q.UpdateChannel(ctx, params)
		if db.IsNoRows(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("update the channel: %w", err)
		}
		out, err = get(ctx, q, organizationID, id)
		return err
	})
	return out, err
}

// Delete switches a channel off for good and erases its bot token.
func (s *Service) Delete(ctx context.Context, organizationID, id uuid.UUID) error {
	now := s.now()
	n, err := sqlcgen.New(s.pool).DeleteChannel(ctx, sqlcgen.DeleteChannelParams{OrganizationID: organizationID, ID: id, Now: &now})
	if err != nil {
		return fmt.Errorf("delete the channel: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) channel(ctx context.Context, organizationID, id uuid.UUID) (sqlcgen.Channel, secret.String, error) {
	row, err := sqlcgen.New(s.pool).GetChannel(ctx, sqlcgen.GetChannelParams{OrganizationID: organizationID, ID: id})
	if db.IsNoRows(err) {
		return row, "", ErrNotFound
	}
	if err != nil {
		return row, "", fmt.Errorf("find the channel: %w", err)
	}
	token, err := s.cipher.Open(row.BotToken, row.KeyID, row.ID.String())
	if err != nil {
		return row, "", &SendError{msg: "the bot token cannot be decrypted: enter it again", Permanent: true}
	}
	return row, token, nil
}

// Test sends one message through a channel at once, without retries.
func (s *Service) Test(ctx context.Context, organizationID, id uuid.UUID) error {
	row, token, err := s.channel(ctx, organizationID, id)
	if err != nil {
		return err
	}
	return s.telegram.send(ctx, token, row.ChatID, html.EscapeString(wordsFor(row.Language).test))
}

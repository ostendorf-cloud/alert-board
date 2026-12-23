// SPDX-License-Identifier: Elastic-2.0

package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"

	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// TelegramAPI is the address of the Telegram Bot API.
const TelegramAPI = "https://api.telegram.org"

// botToken is the form of a token of Telegram. Nothing else may become part of an address.
var botToken = regexp.MustCompile(`^[0-9]{1,20}:[A-Za-z0-9_-]{1,100}$`)

// ValidBotToken reports whether value has the form of a bot token.
func ValidBotToken(value string) bool { return botToken.MatchString(value) }

// SendError is a failed delivery. Its text never holds the bot token.
type SendError struct {
	msg string
	// Permanent says that another try cannot succeed.
	Permanent bool
}

func (e *SendError) Error() string { return e.msg }

// telegram sends messages with the Bot API.
type telegram struct {
	client  *http.Client
	baseURL string
}

// send posts one HTML message. An error of the request holds the address, which holds the token,
// so it is never wrapped or logged.
func (t telegram) send(ctx context.Context, token secret.String, chatID, html string) error {
	body, err := json.Marshal(map[string]any{
		"chat_id": chatID, "text": html, "parse_mode": "HTML",
		"link_preview_options": map[string]any{"is_disabled": true},
	})
	if err != nil {
		return fmt.Errorf("encode the message: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.baseURL+"/bot"+token.Reveal()+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return &SendError{msg: "the request to Telegram could not be built", Permanent: true}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "alert-board")
	resp, err := t.client.Do(req)
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return &SendError{msg: "Telegram did not answer in time"}
		}
		return &SendError{msg: "Telegram could not be reached"}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return nil
	}
	var answer struct {
		Description string `json:"description"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&answer)
	description := strings.ReplaceAll(answer.Description, token.Reveal(), "")
	if r := []rune(description); len(r) > 200 {
		description = string(r[:200])
	}
	// A wrong request, a refused token and a chat that is not there stay wrong.
	permanent := resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests
	return &SendError{msg: fmt.Sprintf("Telegram answered %d: %s", resp.StatusCode, description), Permanent: permanent}
}

package microsoft

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/date"

	"app/services"
)

// ErrNotFound means Graph has no such object, such as a subscription that already expired.
var ErrNotFound = errors.New("microsoft: not found")

// ErrReconnect means Microsoft no longer accepts the mailbox's refresh token, so the rep has to connect again.
var ErrReconnect = errors.New("microsoft: the mailbox needs to be connected again")

// Fresh returns token as is while it has a few minutes left, or a refreshed token.
func Fresh(ctx context.Context, token social.Token) (social.Token, bool, error) {
	now := date.Now(ctx)
	if token.ExpiresAt.Sub(now) > 5*time.Minute {
		return token, false, nil
	}
	if token.Refresh == "" {
		return token, false, ErrReconnect
	}

	cfg := config.From(ctx).Social
	if cfg.Microsoft == nil {
		return token, false, ErrReconnect
	}
	svc := services.From(ctx)
	form := url.Values{
		"client_id":     {cfg.Microsoft.ClientID},
		"client_secret": {cfg.Microsoft.ClientSecret},
		"grant_type":    {"refresh_token"},
		"refresh_token": {token.Refresh},
		"scope":         {strings.Join(append([]string{"openid", "profile", "email"}, MailScopes...), " ")},
	}
	endpoint := svc.MicrosoftLoginURL + "/" + url.PathEscape(cfg.MicrosoftTenant) + "/oauth2/v2.0/token"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return token, false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := svc.HTTP.Do(req)
	if err != nil {
		return token, false, err
	}
	defer res.Body.Close()

	var body struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		Scope        string `json:"scope"`
		Error        string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return token, false, err
	}
	if body.Error == "invalid_grant" || body.Error == "interaction_required" {
		return token, false, ErrReconnect
	}
	if res.StatusCode != http.StatusOK {
		return token, false, fmt.Errorf("microsoft: token refresh returned %d: %s", res.StatusCode, body.Error)
	}

	refreshed := social.Token{
		Access:    body.AccessToken,
		Refresh:   body.RefreshToken,
		ExpiresAt: now.Add(time.Duration(body.ExpiresIn) * time.Second),
		Scopes:    strings.Fields(body.Scope),
	}
	if refreshed.Refresh == "" {
		refreshed.Refresh = token.Refresh
	}

	return refreshed, true, nil
}

type Recipient struct {
	Name    string
	Address string
}

type Sent struct {
	ID                string `json:"id"`
	ConversationID    string `json:"conversationId"`
	InternetMessageID string `json:"internetMessageId"`
	Subject           string `json:"subject"`
}

func recipients(to Recipient) []map[string]any {
	return []map[string]any{{"emailAddress": map[string]string{"name": to.Name, "address": to.Address}}}
}

// Draft creates a message that starts a new thread. Send sends it.
func Draft(ctx context.Context, token social.Token, to Recipient, subject, html string) (Sent, error) {
	var draft Sent
	err := call(ctx, token, http.MethodPost, "/me/messages", map[string]any{
		"subject":      subject,
		"body":         map[string]string{"contentType": "HTML", "content": html},
		"toRecipients": recipients(to),
	}, &draft)

	return draft, err
}

// DraftReply creates an answer to messageID in the same thread, quoting it the way Outlook does.
func DraftReply(ctx context.Context, token social.Token, messageID string, to Recipient, html string) (Sent, error) {
	var draft Sent
	err := call(ctx, token, http.MethodPost, "/me/messages/"+url.PathEscape(messageID)+"/createReply", map[string]any{
		"message": map[string]any{"toRecipients": recipients(to)},
		"comment": html,
	}, &draft)

	return draft, err
}

func Send(ctx context.Context, token social.Token, draftID string) error {
	return call(ctx, token, http.MethodPost, "/me/messages/"+url.PathEscape(draftID)+"/send", nil, nil)
}

// FindDraft reads a message that was drafted earlier. unsent is false once Microsoft sent it.
func FindDraft(ctx context.Context, token social.Token, id string) (message Sent, unsent bool, err error) {
	var found struct {
		Sent
		IsDraft bool `json:"isDraft"`
	}
	err = get(ctx, token, "/me/messages/"+url.PathEscape(id)+"?$select=id,conversationId,internetMessageId,subject,isDraft", &found)

	return found.Sent, found.IsDraft, err
}

func DeleteDraft(ctx context.Context, token social.Token, id string) error {
	return call(ctx, token, http.MethodDelete, "/me/messages/"+url.PathEscape(id), nil, nil)
}

func call(ctx context.Context, token social.Token, method, path string, body any, out any, prefer ...string) error {
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(encoded)
	}

	svc := services.From(ctx)
	req, err := http.NewRequestWithContext(ctx, method, svc.GraphURL+path, payload)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token.Access)
	req.Header.Set("Content-Type", "application/json")
	// Immutable IDs keep a message's ID the same after it moves from Drafts to Sent Items.
	req.Header.Set("Prefer", strings.Join(append([]string{`IdType="ImmutableId"`}, prefer...), ", "))

	res, err := svc.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusUnauthorized {
		return ErrReconnect
	}
	if res.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if res.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("microsoft: graph %s %s returned %d: %s", method, path, res.StatusCode, detail)
	}
	if out == nil {
		return nil
	}

	return json.NewDecoder(res.Body).Decode(out)
}

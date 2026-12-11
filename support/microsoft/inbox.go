package microsoft

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/auth/social"

	"app/services"
)

type Inbound struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	Subject        string    `json:"subject"`
	BodyPreview    string    `json:"bodyPreview"`
	ReceivedAt     time.Time `json:"receivedDateTime"`
	From           struct {
		EmailAddress struct {
			Address string `json:"address"`
		} `json:"emailAddress"`
	} `json:"from"`
	Headers []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"internetMessageHeaders"`
}

func (m Inbound) Sender() string {
	return strings.ToLower(strings.TrimSpace(m.From.EmailAddress.Address))
}

// AutoReply reports whether the message is an out-of-office or other automatic reply, going by the headers RFC 3834 and Exchange set.
func (m Inbound) AutoReply() bool {
	for _, header := range m.Headers {
		switch strings.ToLower(header.Name) {
		case "auto-submitted":
			if !strings.EqualFold(strings.TrimSpace(header.Value), "no") {
				return true
			}
		case "x-auto-response-suppress", "x-autoreply", "x-autorespond":
			return true
		case "precedence":
			value := strings.ToLower(strings.TrimSpace(header.Value))
			if value == "auto_reply" || value == "bulk" || value == "junk" {
				return true
			}
		}
	}

	return false
}

// Received lists the messages that reached the mailbox since the given time, in any folder, oldest first.
func Received(ctx context.Context, token social.Token, since time.Time) ([]Inbound, error) {
	query := url.Values{
		"$filter":  {"receivedDateTime ge " + since.UTC().Format(time.RFC3339)},
		"$orderby": {"receivedDateTime"},
		"$select":  {"id,conversationId,subject,bodyPreview,receivedDateTime,from,internetMessageHeaders"},
		"$top":     {"50"},
	}
	path := "/me/messages?" + query.Encode()
	graphURL := services.From(ctx).GraphURL

	var messages []Inbound
	for path != "" {
		var page struct {
			Value    []Inbound `json:"value"`
			NextLink string    `json:"@odata.nextLink"`
		}
		if err := call(ctx, token, http.MethodGet, path, nil, &page); err != nil {
			return nil, err
		}
		messages = append(messages, page.Value...)
		path = strings.TrimPrefix(page.NextLink, graphURL)
	}

	return messages, nil
}

type Subscription struct {
	ID        string    `json:"id"`
	ExpiresAt time.Time `json:"expirationDateTime"`
}

// Subscribe asks Graph to post to notifyURL whenever a message arrives in the mailbox.
func Subscribe(ctx context.Context, token social.Token, notifyURL, secret string, expires time.Time) (Subscription, error) {
	var subscription Subscription
	err := call(ctx, token, http.MethodPost, "/subscriptions", map[string]string{
		"changeType":         "created",
		"notificationUrl":    notifyURL,
		"resource":           "me/mailFolders('Inbox')/messages",
		"expirationDateTime": expires.UTC().Format(time.RFC3339),
		"clientState":        secret,
	}, &subscription)

	return subscription, err
}

func Renew(ctx context.Context, token social.Token, id string, expires time.Time) (Subscription, error) {
	var subscription Subscription
	err := call(ctx, token, http.MethodPatch, "/subscriptions/"+url.PathEscape(id), map[string]string{
		"expirationDateTime": expires.UTC().Format(time.RFC3339),
	}, &subscription)

	return subscription, err
}

package microsoft

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/auth/social"
)

var (
	reportSenders = regexp.MustCompile(`^(postmaster|mailer-daemon|microsoftexchange[0-9a-f]+)@`)
	statusCode    = regexp.MustCompile(`(?:^|[^\d.])([45]\.\d{1,3}\.\d{1,3})(?:[^\d.]|\.?$|\.\s)`)
	emailAddress  = regexp.MustCompile(`[a-zA-Z0-9.!#$%&'*+/=?^_{|}~-]+@[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)+`)
)

// badAddress lists the enhanced status codes that say the address itself can't get mail. Other codes in the 5 class
// are about the message, a policy or a full mailbox, so a later email may still arrive.
var badAddress = []string{"5.1.0", "5.1.1", "5.1.2", "5.1.3", "5.1.6", "5.1.10", "5.2.1", "5.4.1", "5.4.310"}

// DeliveryReport says whether a mail server sent the message to report on one that wasn't delivered.
func (m Inbound) DeliveryReport() bool {
	if reportSenders.MatchString(m.Sender()) {
		return true
	}
	for _, header := range m.Headers {
		switch strings.ToLower(header.Name) {
		case "content-type":
			if strings.Contains(strings.ToLower(header.Value), "delivery-status") {
				return true
			}
		case "x-failed-recipients", "x-ms-exchange-message-is-ndr":
			return true
		}
	}

	return false
}

// Bounce is what a delivery report says about one address.
type Bounce struct {
	// Recipient is the address that didn't get the email, in lowercase.
	Recipient string
	// Permanent means the address doesn't exist or can't get mail at all.
	Permanent bool
	Detail    string
}

// ReadBounce reads a delivery report's text. own is the mailbox the report arrived in. ok is false when the report
// names no address.
func (m Inbound) ReadBounce(text, own string) (Bounce, bool) {
	var bounce Bounce
	for _, header := range m.Headers {
		if strings.EqualFold(header.Name, "x-failed-recipients") {
			bounce.Recipient = failedRecipient(header.Value, own)
		}
	}
	if bounce.Recipient == "" {
		bounce.Recipient = failedRecipient(text, own)
	}
	if bounce.Recipient == "" {
		return Bounce{}, false
	}

	bounce.Detail = m.Subject
	if code := statusCode.FindStringSubmatchIndex(text); code != nil {
		bounce.Permanent = slices.Contains(badAddress, text[code[2]:code[3]])
		start := strings.LastIndexByte(text[:code[2]], '\n') + 1
		line, _, _ := strings.Cut(text[start:], "\n")
		bounce.Detail = strings.Join(strings.Fields(line), " ")
	}
	if detail := []rune(bounce.Detail); len(detail) > 500 {
		bounce.Detail = string(detail[:500])
	}

	return bounce, true
}

// failedRecipient is the first address in the text that isn't the sender's own or a mail server's.
func failedRecipient(text, own string) string {
	for _, address := range emailAddress.FindAllString(text, -1) {
		address = strings.ToLower(strings.Trim(address, "'."))
		if address != strings.ToLower(own) && !reportSenders.MatchString(address) {
			return address
		}
	}

	return ""
}

// References lists the message IDs this message answers.
func (m Inbound) References() []string {
	var ids []string
	for _, header := range m.Headers {
		switch strings.ToLower(header.Name) {
		case "in-reply-to", "references":
			ids = append(ids, strings.Fields(header.Value)...)
		}
	}

	return ids
}

// ReadText is the message's whole body as plain text.
func ReadText(ctx context.Context, token social.Token, id string) (string, error) {
	var message struct {
		Body struct {
			Content string `json:"content"`
		} `json:"body"`
	}
	err := call(ctx, token, http.MethodGet, "/me/messages/"+url.PathEscape(id)+"?$select=body", nil, &message, `outlook.body-content-type="text"`)

	return strings.ReplaceAll(message.Body.Content, "\r\n", "\n"), err
}

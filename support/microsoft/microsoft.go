// Package microsoft holds the Microsoft 365 pieces shared by sign-in, mailbox connection and admin consent.
package microsoft

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services"
)

// MailScopes are the delegated Graph permissions sequences need, on top of sign-in's openid, profile and email.
var MailScopes = []string{
	"offline_access",
	"https://graph.microsoft.com/User.Read",
	"https://graph.microsoft.com/Mail.Read",
	"https://graph.microsoft.com/Mail.ReadWrite",
	"https://graph.microsoft.com/Mail.Send",
}

// The callback is shared, so each redirect records what the user set out to do.
const intentKey = "microsoft_intent"

const (
	SignIn  = ""
	Mailbox = "mailbox"
	Consent = "consent"
	Invite  = "invite:"
)

func Enabled(ctx context.Context) bool {
	return config.From(ctx).Social.Microsoft != nil
}

func SetIntent(r *web.Request, intent string) {
	r.Session().Put(intentKey, intent)
}

func PullIntent(r *web.Request) string {
	intent, _ := r.Session().Pull[string](intentKey)

	return intent
}

type Me struct {
	Mail              string `json:"mail"`
	UserPrincipalName string `json:"userPrincipalName"`
}

func GetMe(ctx context.Context, token social.Token) (Me, error) {
	var me Me
	err := get(ctx, token, "/me?$select=mail,userPrincipalName", &me)

	return me, err
}

type Organization struct {
	DisplayName     string `json:"displayName"`
	VerifiedDomains []struct {
		Name      string `json:"name"`
		IsDefault bool   `json:"isDefault"`
	} `json:"verifiedDomains"`
}

func GetOrganization(ctx context.Context, token social.Token) (Organization, error) {
	var page struct {
		Value []Organization `json:"value"`
	}
	if err := get(ctx, token, "/organization?$select=displayName,verifiedDomains", &page); err != nil {
		return Organization{}, err
	}
	if len(page.Value) != 1 {
		return Organization{}, fmt.Errorf("microsoft: graph returned %d organizations", len(page.Value))
	}

	return page.Value[0], nil
}

func get(ctx context.Context, token social.Token, path string, out any) error {
	svc := services.From(ctx)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, svc.GraphURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token.Access)

	res, err := svc.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("microsoft: graph %s returned %d: %s", path, res.StatusCode, body)
	}

	return json.NewDecoder(res.Body).Decode(out)
}

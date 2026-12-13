package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/console"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/microsoft"
)

// EmulateMailbox connects a user's mailbox to the local Microsoft emulator, which the real connect flow can't reach.
type EmulateMailbox struct{}

func (*EmulateMailbox) Name() string { return "mailbox:emulate" }
func (*EmulateMailbox) Description() string {
	return "Connect a user's mailbox to the local Microsoft emulator"
}

func (*EmulateMailbox) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "EMAIL", Description: "The Waystation user, also seeded as a user in emulate.config.yaml", Required: true},
	}
}

const emulatorRedirect = "http://localhost/emulator-callback"

func (*EmulateMailbox) Run(ctx context.Context, c *console.Console) error {
	svc := services.From(ctx)
	if !strings.HasPrefix(svc.MicrosoftLoginURL, "http://localhost") {
		return fmt.Errorf("MICROSOFT_LOGIN_URL is %s. Point it at the local emulator first", svc.MicrosoftLoginURL)
	}

	email := strings.ToLower(c.Args[0])
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		return fmt.Errorf("finding user %s: %w", email, err)
	}

	token, err := emulatorToken(ctx, email)
	if err != nil {
		return err
	}
	me, err := microsoft.GetMe(ctx, token)
	if err != nil {
		return err
	}
	address := strings.ToLower(me.Mail)

	now := date.Now(ctx)
	mailbox, err := model.Query[models.Mailbox]().WhereEq("user_id", user.ID).First(ctx)
	switch {
	case err == nil:
		err = model.Update(ctx, &mailbox, db.Values{
			"address":      address,
			"token":        token,
			"status":       models.MailboxConnected,
			"connected_at": now,
		})
	case db.IsNotFound(err):
		err = model.Create(ctx, &models.Mailbox{
			UserID:      user.ID,
			Address:     address,
			Token:       crypt.Encrypted[social.Token]{Value: token},
			Status:      models.MailboxConnected,
			ConnectedAt: now,
		})
	}
	if err != nil {
		return err
	}

	c.Successf("Connected %s for %s. The token expires at %s.", address, user.Name, token.ExpiresAt.Format(time.Kitchen))

	return nil
}

// emulatorToken signs in as email the way the emulator's account picker does, then trades the code for a token.
func emulatorToken(ctx context.Context, email string) (social.Token, error) {
	svc := services.From(ctx)
	scope := strings.Join(append([]string{"openid", "profile", "email"}, microsoft.MailScopes...), " ")
	noRedirect := *svc.HTTP
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	res, err := noRedirect.PostForm(svc.MicrosoftLoginURL+"/oauth2/v2.0/authorize/callback", url.Values{
		"email":        {email},
		"client_id":    {"waystation-dev"},
		"redirect_uri": {emulatorRedirect},
		"scope":        {scope},
	})
	if err != nil {
		return social.Token{}, err
	}
	res.Body.Close()
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		return social.Token{}, err
	}
	code := location.Query().Get("code")
	if code == "" {
		return social.Token{}, fmt.Errorf("the emulator answered %d without a code", res.StatusCode)
	}

	res, err = svc.HTTP.PostForm(svc.MicrosoftLoginURL+"/oauth2/v2.0/token", url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"client_id":    {"waystation-dev"},
		"redirect_uri": {emulatorRedirect},
	})
	if err != nil {
		return social.Token{}, err
	}
	defer res.Body.Close()

	var body struct {
		AccessToken      string `json:"access_token"`
		RefreshToken     string `json:"refresh_token"`
		ExpiresIn        int    `json:"expires_in"`
		Scope            string `json:"scope"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return social.Token{}, err
	}
	if body.AccessToken == "" {
		return social.Token{}, errors.New("the emulator refused the sign-in: " + body.ErrorDescription)
	}

	return social.Token{
		Access:    body.AccessToken,
		Refresh:   body.RefreshToken,
		ExpiresAt: date.Now(ctx).Add(time.Duration(body.ExpiresIn) * time.Second),
		Scopes:    strings.Fields(body.Scope),
	}, nil
}

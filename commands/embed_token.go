package commands

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// EmbedToken signs an embed token the way a host app's server would, for trying embedded views locally.
type EmbedToken struct{}

func (*EmbedToken) Name() string        { return "embed:token" }
func (*EmbedToken) Description() string { return "Sign a 10 minute embed token for a host app" }

func (*EmbedToken) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "APP_ID", Description: "The host app's ID, such as emb_1a2b3c4d5e6f7a8b", Required: true},
		{Name: "EMAIL", Description: "The Waystation user to act as. Leave it out for a read-only token"},
	}
}

func (*EmbedToken) Run(ctx context.Context, c *console.Console) error {
	app, err := model.Query[models.EmbedApp]().WhereEq("app_id", c.Args[0]).First(ctx)
	if err != nil {
		return fmt.Errorf("finding host app %s: %w", c.Args[0], err)
	}

	now := date.Now(ctx).Unix()
	claims := map[string]any{"iss": app.AppID, "sub": nil, "iat": now, "exp": now + 600}
	if len(c.Args) > 1 {
		claims["sub"] = c.Args[1]
	}
	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return err
	}
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, []byte(app.Secret.Value))
	mac.Write([]byte(unsigned))

	c.Line(unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)))

	return nil
}

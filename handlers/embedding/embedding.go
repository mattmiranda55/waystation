// Package embedding is the settings page for host apps that embed Waystation views.
package embedding

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

type hostApp struct {
	ID              int64              `json:"id"`
	Name            string             `json:"name"`
	AppID           string             `json:"app_id"`
	SecretHint      string             `json:"secret_hint"`
	Origins         []string           `json:"origins"`
	Access          models.EmbedAccess `json:"access"`
	CreatedAt       time.Time          `json:"created_at"`
	CreatedBy       *string            `json:"created_by"`
	SecretRotatedAt *time.Time         `json:"secret_rotated_at"`
	LastUsedAt      *time.Time         `json:"last_used_at"`
}

type view struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Name     string   `json:"name"`
	Icon     string   `json:"icon"`
	Patterns []string `json:"patterns"`
	Example  string   `json:"example"`
	Height   int      `json:"height"`
}

var views = []view{
	{
		Key: "contact", Label: "Contact", Name: "Contact card and timeline", Icon: "i-lucide-id-card",
		Patterns: []string{"/embed/contacts/{id}", "/embed/contacts?email={email}"},
		Example:  "/embed/contacts?email=jane%40example.com", Height: 640,
	},
	{
		Key: "company", Label: "Company", Name: "Company, contacts and org chart", Icon: "i-lucide-building-2",
		Patterns: []string{"/embed/companies/{id}", "/embed/companies?domain={domain}"},
		Example:  "/embed/companies?domain=example.com", Height: 720,
	},
	{
		Key: "dashboard", Label: "Dashboard", Name: "Shared dashboard", Icon: "i-lucide-layout-dashboard",
		Patterns: []string{"/embed/dashboards/{id}"},
		Example:  "/embed/dashboards/1", Height: 800,
	},
	{
		Key: "widget", Label: "Widget", Name: "Single dashboard widget", Icon: "i-lucide-chart-column",
		Patterns: []string{"/embed/dashboards/{id}/widgets/{widget}"},
		Example:  "/embed/dashboards/1/widgets/1", Height: 360,
	},
}

func Show(r *web.Request) *web.Response {
	apps, err := model.Query[models.EmbedApp]().With("created_by").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	shown := make([]hostApp, len(apps))
	for i, app := range apps {
		shown[i] = hostApp{
			ID: app.ID, Name: app.Name, AppID: app.AppID, SecretHint: app.SecretHint, Origins: app.Origins.V, Access: app.Access,
			CreatedAt: app.CreatedAt, SecretRotatedAt: app.SecretRotatedAt, LastUsedAt: app.LastUsedAt,
		}
		if app.CreatedBy != nil {
			shown[i].CreatedBy = &app.CreatedBy.Name
		}
	}

	return inertia.Render("Settings/Embedding", inertia.Props{
		"baseUrl": urls.To(r, ""),
		"apps":    shown,
		"views":   views,
	})
}

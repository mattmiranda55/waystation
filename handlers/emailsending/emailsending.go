package emailsending

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	domains, err := model.Query[models.SendingDomain]().OrderBy("domain").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, len(domains))
	for i, domain := range domains {
		rows[i] = map[string]any{
			"id":             domain.ID,
			"domain":         domain.Domain,
			"status":         domain.Status,
			"checked_at":     domain.CheckedAt,
			"verified_at":    domain.VerifiedAt,
			"campaigns_sent": 0,
			"records":        domain.Records.V,
		}
	}

	return inertia.Render("Settings/EmailSending", inertia.Props{"domains": rows, "microsoft": nil})
}

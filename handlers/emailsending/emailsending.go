package emailsending

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/microsoft"
)

func Show(r *web.Request) *web.Response {
	domains, err := model.Query[models.SendingDomain]().OrderBy("domain").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, len(domains))
	for i, domain := range domains {
		sent, err := actions.BroadcastsSentFrom(r, domain.Domain)
		if err != nil {
			return web.Fail(err)
		}
		rows[i] = map[string]any{
			"id":              domain.ID,
			"domain":          domain.Domain,
			"status":          domain.Status,
			"checked_at":      domain.CheckedAt,
			"verified_at":     domain.VerifiedAt,
			"broadcasts_sent": sent,
			"records":         domain.Records.V,
		}
	}

	var tenant any
	if microsoft.Enabled(r) {
		tenant, err = microsoftTenant(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Settings/EmailSending", inertia.Props{"domains": rows, "microsoft": tenant})
}

func microsoftTenant(r *web.Request) (map[string]any, error) {
	settings, err := model.Query[models.Settings]().With("microsoft_consent_by").First(r)
	if err != nil {
		return nil, err
	}
	users, err := model.Query[models.User]().With("mailbox").WhereEq("status", models.Active).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	consent := map[string]any{"granted": settings.MicrosoftConsentAt != nil, "granted_at": settings.MicrosoftConsentAt, "granted_by": nil}
	if settings.MicrosoftConsentBy != nil {
		consent["granted_by"] = settings.MicrosoftConsentBy.Name
	}
	tenantID := config.From(r).Social.MicrosoftTenant
	if settings.MicrosoftTenantID != nil {
		tenantID = *settings.MicrosoftTenantID
	}
	tenantName := ""
	if settings.MicrosoftTenantName != nil {
		tenantName = *settings.MicrosoftTenantName
	}
	domains := []models.MicrosoftDomain{}
	if settings.MicrosoftDomains != nil {
		domains = settings.MicrosoftDomains.V
	}

	mailboxes := make([]map[string]any, len(users))
	for i, user := range users {
		row := map[string]any{"id": user.ID, "name": user.Name, "email": user.Email, "status": "not_connected", "daily_limit": 0, "sent_today": 0}
		if user.Mailbox != nil {
			row["email"] = user.Mailbox.Address
			row["daily_limit"] = user.Mailbox.DailyLimit
			if row["sent_today"], err = actions.SentToday(r, &user, user.Mailbox); err != nil {
				return nil, err
			}
			row["status"] = "connected"
			if user.Mailbox.Status == models.MailboxDisconnected {
				row["status"] = "needs_reconnect"
			}
		}
		mailboxes[i] = row
	}

	return map[string]any{
		"tenant_name": tenantName,
		"tenant_id":   tenantID,
		"consent":     consent,
		"domains":     domains,
		"mailboxes":   mailboxes,
	}, nil
}

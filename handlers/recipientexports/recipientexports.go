// Package recipientexports downloads a campaign's recipients as CSV.
package recipientexports

import (
	"strconv"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/campaigns"
	"app/models"
	"app/support/exports"
)

func Show(r *web.Request) *web.Response {
	campaign, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}

	var filters campaigns.RecipientFilters
	var selection exports.Selection
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if err := r.QueryInto(&selection); err != nil {
		return web.Fail(err)
	}
	columns, err := exports.Columns(campaigns.RecipientExportColumns, selection.Columns)
	if err != nil {
		return web.Fail(err)
	}
	loc, err := exports.Location(r)
	if err != nil {
		return web.Fail(err)
	}

	query := campaigns.Recipients(r, campaign.ID, filters)
	name := exports.Slug(campaign.Name) + "-recipients"

	return exports.Download(r, name, columns, query.ChunkByID(r, 500), func(chunk []models.CampaignRecipient) ([][]string, error) {
		lines := make([][]string, len(chunk))
		for i, recipient := range chunk {
			for _, column := range columns {
				lines[i] = append(lines[i], cell(&recipient, column.Key, loc))
			}
		}
		return lines, nil
	})
}

func cell(recipient *models.CampaignRecipient, key string, loc *time.Location) string {
	switch key {
	case "email":
		return recipient.Email
	case "name":
		if recipient.Contact == nil {
			return ""
		}
		return exports.Text(recipient.Contact.Name)
	case "status":
		return exports.Label(campaigns.RecipientStatus(recipient))
	case "opened_at":
		return exports.Time(recipient.OpenedAt, loc)
	case "clicks":
		return strconv.Itoa(recipient.Clicks)
	case "detail":
		return exports.Text(recipient.Detail)
	}

	return ""
}

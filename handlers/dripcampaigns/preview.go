package dripcampaigns

import (
	"context"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type previewQuery struct {
	ContactSearch  string `json:"contact_search"`
	PreviewContact int64  `json:"preview_contact"`
}

// previewProps load only when the page asks for them: contacts matching the search, and one contact's path.
func previewProps(r *web.Request, drip *models.DripCampaign) (inertia.Props, error) {
	var query previewQuery
	if err := r.QueryInto(&query); err != nil {
		return nil, err
	}

	return inertia.Props{
		"contactOptions": inertia.Optional(func(ctx context.Context) ([]map[string]any, error) {
			q := model.Query[models.Contact]().WhereNull("hidden_at").OrderBy("sort_name").Limit(20)
			if search := strings.TrimSpace(query.ContactSearch); search != "" {
				pattern := "%" + search + "%"
				q = q.WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
					return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
				})
			}
			contacts, err := q.Get(ctx)
			if err != nil {
				return nil, err
			}
			options := make([]map[string]any, len(contacts))
			for i, contact := range contacts {
				options[i] = map[string]any{"id": contact.ID, "name": contact.DisplayName(), "email": contact.Email}
			}
			return options, nil
		}),
		"path": inertia.Optional(func(ctx context.Context) (*actions.DripPath, error) {
			if query.PreviewContact == 0 {
				return nil, nil
			}
			contact, err := model.Query[models.Contact]().With("company").Find(ctx, query.PreviewContact)
			if err != nil {
				return nil, err
			}
			path, err := actions.PreviewDripPath(ctx, drip, &contact)
			return &path, err
		}),
	}, nil
}

package suppressions

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/support/order"
)

// triggerRef is the broadcast, drip campaign or sequence that caused a suppression.
type triggerRef struct {
	Type string `json:"type" db:"-"`
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

var triggerColumns = []struct{ kind, table, column string }{
	{"broadcast", "broadcasts", "broadcast_id"},
	{"drip", "drip_campaigns", "drip_campaign_id"},
	{"sequence", "sequences", "sequence_id"},
}

const triggerPattern = `^(broadcast|drip|sequence):\d{1,18}$`

// Trigger is the name of what caused the suppression, for exports.
func Trigger(suppression *models.Suppression) string {
	if ref := trigger(suppression.Broadcast, suppression.DripCampaign, suppression.Sequence); ref != nil {
		return ref.Name
	}

	return ""
}

func trigger(broadcast *models.Broadcast, drip *models.DripCampaign, sequence *models.Sequence) *triggerRef {
	switch {
	case broadcast != nil:
		return &triggerRef{Type: "broadcast", ID: broadcast.ID, Name: broadcast.Name}
	case drip != nil:
		return &triggerRef{Type: "drip", ID: drip.ID, Name: drip.Name}
	case sequence != nil:
		return &triggerRef{Type: "sequence", ID: sequence.ID, Name: sequence.Name}
	}

	return nil
}

func parseTrigger(value string) (kind string, id int64) {
	kind, number, _ := strings.Cut(value, ":")
	id, _ = strconv.ParseInt(number, 10, 64)

	return kind, id
}

// triggers lists everything that can have caused a suppression: drafts haven't sent anything, so they're left out.
func triggers(ctx context.Context) ([]triggerRef, error) {
	refs := []triggerRef{}
	for _, source := range triggerColumns {
		query := db.Table(source.table).Select("id", "name")
		switch source.kind {
		case "broadcast":
			query = query.WhereNotNull("started_at").OrderByDesc("started_at")
		case "drip":
			query = query.WhereNe("status", models.DripDraft).OrderBy("name")
		default:
			query = query.OrderBy("name")
		}
		rows, err := query.Get[triggerRef](ctx)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			row.Type = source.kind
			refs = append(refs, row)
		}
	}

	return refs, nil
}

// setTrigger records what the suppression came from, or fails when it no longer exists.
func setTrigger(ctx context.Context, suppression *actions.NewSuppression, value string) error {
	kind, id := parseTrigger(value)
	var err error
	switch kind {
	case "broadcast":
		_, err = model.Find[models.Broadcast](ctx, id)
		suppression.BroadcastID = &id
	case "drip":
		_, err = model.Find[models.DripCampaign](ctx, id)
		suppression.DripCampaignID = &id
	default:
		_, err = model.Find[models.Sequence](ctx, id)
		suppression.SequenceID = &id
	}

	return err
}

func triggeredBy(query *model.Builder[models.Suppression], values []string) *model.Builder[models.Suppression] {
	return query.WhereGroup(func(q *model.Builder[models.Suppression]) *model.Builder[models.Suppression] {
		for _, source := range triggerColumns {
			ids := []int64{}
			for _, value := range values {
				if kind, id := parseTrigger(value); kind == source.kind {
					ids = append(ids, id)
				}
			}
			q = q.OrWhereGroup(func(q *model.Builder[models.Suppression]) *model.Builder[models.Suppression] {
				return q.WhereIn(source.column, ids)
			})
		}
		return q
	})
}

func sortByTrigger(query *model.Builder[models.Suppression], descending bool) *model.Builder[models.Suppression] {
	for _, source := range triggerColumns {
		name := db.Table(source.table).Select("name").WhereColumn(source.table+".id", "=", "suppressions."+source.column)
		query = order.EmptyLast(query, source.column)
		if descending {
			query = query.OrderBySubDesc(name)
		} else {
			query = query.OrderBySub(name)
		}
	}

	return query
}

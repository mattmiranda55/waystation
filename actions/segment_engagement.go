package actions

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const emailActivity = "Email activity"

// SegmentRuleFields is every field a segment can use: the contact fields plus what the contact did with past emails.
func SegmentRuleFields(ctx context.Context) ([]SegmentField, error) {
	fields, err := SegmentFields(ctx)
	if err != nil {
		return nil, err
	}

	broadcasts, err := model.Query[models.Broadcast]().
		WhereNotNull("started_at").
		OrderByDesc("started_at").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	sent := make([]Option, len(broadcasts))
	for i, broadcast := range broadcasts {
		sent[i] = Option{Value: strconv.FormatInt(broadcast.ID, 10), Label: broadcast.Name}
	}

	campaigns, err := model.Query[models.DripCampaign]().With("emails").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	drips := []Option{}
	for _, campaign := range campaigns {
		slices.SortFunc(campaign.Emails, func(a, b models.DripEmail) int {
			return cmp.Or(cmp.Compare(a.DelayMinutes, b.DelayMinutes), cmp.Compare(a.ID, b.ID))
		})
		for i, email := range campaign.Emails {
			drips = append(drips, Option{
				Value: strconv.FormatInt(email.ID, 10),
				Label: fmt.Sprintf("%s, email %d: %s", campaign.Name, i+1, email.Subject),
			})
		}
	}

	return append(fields,
		SegmentField{Value: "broadcast", Label: "Broadcast", Group: emailActivity, Type: EmailType, Options: sent, engaged: engagedWith("broadcast_recipients", "broadcast_id")},
		SegmentField{Value: "drip_email", Label: "Drip email", Group: emailActivity, Type: EmailType, Options: drips, engaged: engagedWith("drip_deliveries", "drip_email_id")},
		SegmentField{Value: "last_opened_at", Label: "Last opened an email", Group: emailActivity, Type: DaysType, Options: []Option{}, engaged: engagedSince(opened, "opened_at")},
		SegmentField{Value: "last_clicked_at", Label: "Last clicked an email", Group: emailActivity, Type: DaysType, Options: []Option{}, engaged: engagedSince(clicked, "clicked_at")},
		SegmentField{Value: "never_opened", Label: "Never opened an email", Group: emailActivity, Type: FlagType, Options: []Option{}, engaged: neverOpened},
		SegmentField{Value: "bounced", Label: "Bounced", Group: emailActivity, Type: FlagType, Options: []Option{}, engaged: hasBounced},
	), nil
}

var contactMail = []string{"broadcast_recipients", "drip_deliveries", "sequence_messages"}

// opened means a likely human open. Mail apps that load images by themselves don't count.
func opened(q *db.Query) *db.Query {
	return q.WhereNotNull("opened_at").WhereEq("machine_open", false)
}

func clicked(q *db.Query) *db.Query { return q.WhereNotNull("clicked_at") }

func received(q *db.Query) *db.Query {
	return q.WhereNotNull("sent_at").WhereNotIn("status", []models.RecipientStatus{models.RecipientBounced, models.RecipientSoftBounce, models.RecipientFailed})
}

// mailedContacts selects the contacts with a matching row in one of the email tables.
func mailedContacts(table string, matching contactFilter) *db.Query {
	return db.Table(table).Select("contact_id").WhereNotNull("contact_id").Scope(matching)
}

func inAny(queries ...*db.Query) contactFilter {
	return func(q *db.Query) *db.Query {
		for _, query := range queries {
			q = q.OrWhereGroup(func(q *db.Query) *db.Query { return q.WhereIn("id", query) })
		}
		return q
	}
}

func inNone(queries ...*db.Query) contactFilter {
	return func(q *db.Query) *db.Query {
		for _, query := range queries {
			q = q.WhereNotIn("id", query)
		}
		return q
	}
}

// engagedWith tests what the contact did with the chosen broadcasts or drip emails.
func engagedWith(table, column string) func(models.Condition, time.Time) contactFilter {
	return func(condition models.Condition, _ time.Time) contactFilter {
		values, _ := stringsOf(condition.Value)
		ids := []int64{}
		for _, value := range values {
			if id, err := strconv.ParseInt(value, 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
		mail := func(matching contactFilter) *db.Query { return mailedContacts(table, matching).WhereIn(column, ids) }

		switch condition.Operator {
		case "opened":
			return inAny(mail(opened))
		case "clicked":
			return inAny(mail(clicked))
		default:
			return func(q *db.Query) *db.Query { return q.WhereIn("id", mail(received)).WhereNotIn("id", mail(opened)) }
		}
	}
}

func engagedSince(engaged contactFilter, column string) func(models.Condition, time.Time) contactFilter {
	return func(condition models.Condition, now time.Time) contactFilter {
		days, ok := numberOf(condition.Value)
		if !ok {
			return matchNone
		}
		since := now.Add(-time.Duration(days * float64(24*time.Hour)))
		recent := make([]*db.Query, len(contactMail))
		for i, table := range contactMail {
			recent[i] = mailedContacts(table, engaged).WhereGe(column, since)
		}
		if condition.Operator == "within" {
			return inAny(recent...)
		}
		return inNone(recent...)
	}
}

// neverOpened matches contacts who received at least one email and opened none.
func neverOpened(condition models.Condition, _ time.Time) contactFilter {
	mailed, opens := make([]*db.Query, len(contactMail)), make([]*db.Query, len(contactMail))
	for i, table := range contactMail {
		mailed[i] = mailedContacts(table, func(q *db.Query) *db.Query {
			if table == "sequence_messages" {
				return q
			}
			return received(q)
		})
		opens[i] = mailedContacts(table, opened)
	}
	silent := func(q *db.Query) *db.Query { return inNone(opens...)(q.WhereGroup(inAny(mailed...))) }
	if condition.Operator == "true" {
		return silent
	}

	return func(q *db.Query) *db.Query {
		return q.WhereNotIn("id", db.Table("contacts").Select("id").Scope(silent))
	}
}

// hasBounced matches a permanent bounce from any email, including ones on addresses imported as bounced.
func hasBounced(condition models.Condition, _ time.Time) contactFilter {
	bounced := func(q *db.Query) *db.Query { return q.WhereEq("status", models.RecipientBounced) }
	bounces := []*db.Query{
		mailedContacts("broadcast_recipients", bounced),
		mailedContacts("drip_deliveries", bounced),
		db.Table("contacts").Select("id").WhereIn("normalized_email", db.Table("suppressions").Select("email").WhereEq("reason", models.HardBounce)),
	}
	if condition.Operator == "true" {
		return inAny(bounces...)
	}

	return inNone(bounces...)
}

package actions

import (
	"context"
	"maps"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// DripPathBasis says where a contact's upcoming emails are counted from.
type DripPathBasis string

const (
	PathEnrolled DripPathBasis = "enrolled"
	PathEnded    DripPathBasis = "ended"
	PathJoinsNow DripPathBasis = "joins_now"
	PathStarts   DripPathBasis = "starts_now"
	PathClosed   DripPathBasis = "closed"
)

// DripPathEmail is one email on a contact's path. Status is a delivery status for emails already handled, or
// "upcoming" or "skip" for ones still to come.
type DripPathEmail struct {
	DeliveryID *int64              `json:"delivery_id"`
	Position   int                 `json:"position"`
	Subject    string              `json:"subject"`
	Variant    *models.DripVariant `json:"variant"`
	Status     string              `json:"status"`
	At         *time.Time          `json:"at"`
	Detail     *string             `json:"detail"`
}

// DripPath is a contact's way through a drip campaign. Upcoming emails use the contact's fields and subscriptions as
// they are at CheckedAt, so a later check can pick another variant.
type DripPath struct {
	Basis      DripPathBasis                `json:"basis"`
	Status     *models.DripEnrollmentStatus `json:"status"`
	Past       []DripPathEmail              `json:"past"`
	Upcoming   []DripPathEmail              `json:"upcoming"`
	WaitingFor *string                      `json:"waiting_for"`
	Group      *int                         `json:"group"`
	StartsAt   *time.Time                   `json:"starts_at"`
	CheckedAt  time.Time                    `json:"checked_at"`
}

// PreviewDripPath works out what the contact has had from the drip campaign and what comes next, without sending.
func PreviewDripPath(ctx context.Context, drip *models.DripCampaign, contact *models.Contact) (DripPath, error) {
	now := date.Now(ctx)
	path := DripPath{Past: []DripPathEmail{}, Upcoming: []DripPathEmail{}, CheckedAt: now}
	emails, err := DripEmails(ctx, drip.ID)
	if err != nil {
		return path, err
	}
	positions := map[int64]int{}
	for i, email := range emails {
		positions[email.ID] = i + 1
	}
	values := MergeValues(contact, contact.Company)

	enrollment, err := model.Query[models.DripEnrollment]().
		WhereEq("drip_campaign_id", drip.ID).
		WhereEq("contact_id", contact.ID).
		First(ctx)
	switch {
	case err == nil:
		path.Group = enrollment.StaggerGroup
		path.Status = &enrollment.Status
		path.Basis = PathEnded
		if enrollment.Status == models.DripActive {
			path.Basis = PathEnrolled
		}
		if path.Past, err = pastDripEmails(ctx, enrollment.ID, positions, values); err != nil {
			return path, err
		}
	case !db.IsNotFound(err):
		return path, err
	case drip.Status == models.DripArchived:
		path.Basis = PathClosed
	default:
		path.Basis = PathJoinsNow
		start, group, err := joinStart(ctx, drip, now)
		if drip.Status == models.DripDraft {
			path.Basis = PathStarts
			start, group, err = startingGroup(ctx, drip, contact.ID, now)
		}
		if err != nil {
			return path, err
		}
		path.Group = group
		enrollment = models.DripEnrollment{
			DripCampaignID: drip.ID, ContactID: contact.ID, Status: models.DripActive, StartedAt: start, StaggerGroup: group,
		}
	}
	if path.Group != nil {
		path.StartsAt = &enrollment.StartedAt
	}
	if path.Basis == PathEnded || path.Basis == PathClosed {
		return path, nil
	}

	location, err := InstallLocation(ctx)
	if err != nil {
		return path, err
	}
	enrollment.Contact = contact
	for range emails {
		step, ok := nextDripStep(drip, emails, &enrollment, location)
		if !ok {
			break
		}
		if step.Waiting {
			field, err := dripDateField(ctx, drip)
			if err != nil {
				return path, err
			}
			label := "a date field that was deleted"
			if field != nil {
				label = field.Label
			}
			path.WaitingFor = &label
			break
		}

		choice, err := chooseDripEmail(ctx, drip, contact, step.Email, now)
		if err != nil {
			return path, err
		}
		due := step.Due
		merge := maps.Clone(values)
		maps.Copy(merge, DateValues(due.In(location)))
		row := DripPathEmail{
			Position: positions[step.Email.ID], Subject: Merge(choice.Subject, merge, false),
			Variant: choice.Variant, Status: "upcoming", At: &due,
		}
		if choice.Skip != "" {
			row.Status, row.Detail = "skip", &choice.Skip
		}
		path.Upcoming = append(path.Upcoming, row)

		enrollment.CycleYear, enrollment.SentThrough, enrollment.LastEmailID = step.Cycle, &step.Email.DelayMinutes, &step.Email.ID
	}

	return path, nil
}

func pastDripEmails(ctx context.Context, enrollmentID int64, positions map[int64]int, values map[string]string) ([]DripPathEmail, error) {
	deliveries, err := model.Query[models.DripDelivery]().WhereEq("drip_enrollment_id", enrollmentID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]DripPathEmail, len(deliveries))
	for i, delivery := range deliveries {
		rows[i] = DripPathEmail{
			Subject: Merge(delivery.Subject, values, false), Variant: delivery.Variant,
			Status: string(delivery.Status), At: delivery.SentAt, Detail: delivery.Detail,
		}
		if delivery.DripBodyID != nil && delivery.SentAt != nil {
			rows[i].DeliveryID = &delivery.ID
		}
		if delivery.DripEmailID != nil {
			rows[i].Position = positions[*delivery.DripEmailID]
		}
	}

	return rows, nil
}

// startingGroup is the group a list member would be in if the drip campaign started now, and when that group starts.
func startingGroup(ctx context.Context, drip *models.DripCampaign, contactID int64, now time.Time) (time.Time, *int, error) {
	if !drip.Staggered() || drip.ListID == nil {
		return now, nil, nil
	}
	members := func() *db.Query {
		return db.Table("list_members").WhereEq("list_id", *drip.ListID)
	}
	joined, err := members().WhereEq("contact_id", contactID).Value[time.Time](ctx, "joined_at")
	if db.IsNotFound(err) {
		return now, nil, nil
	}
	if err != nil {
		return now, nil, err
	}
	before, err := members().WhereGroup(func(q *db.Query) *db.Query {
		return q.Where("joined_at", "<", joined).OrWhereGroup(func(q *db.Query) *db.Query {
			return q.WhereEq("joined_at", joined).Where("contact_id", "<", contactID)
		})
	}).Count(ctx)
	if err != nil {
		return now, nil, err
	}
	total, err := members().Count(ctx)
	if err != nil {
		return now, nil, err
	}
	group := staggerGroup(before, total, drip.StaggerGroups)

	return now.Add(drip.StaggerOffset(&group)), &group, nil
}

// staggerGroup is the group of the member at index i, in join order, when n members split into groups. Earlier groups
// take one extra member when n doesn't split evenly.
func staggerGroup(i, n, groups int) int {
	base, extra := n/groups, n%groups
	if i < extra*(base+1) {
		return i/(base+1) + 1
	}

	return extra + (i-extra*(base+1))/base + 1
}

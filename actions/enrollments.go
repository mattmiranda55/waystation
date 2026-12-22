package actions

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type SkipReason string

const (
	SkipInSequence SkipReason = "in_sequence"
	SkipSuppressed SkipReason = "suppressed"
	SkipNoMailbox  SkipReason = "no_mailbox"
	SkipNotOwner   SkipReason = "not_owner"
)

// OwnerLeft is the note on enrollments paused because the contact's owner was deactivated.
const OwnerLeft = "Owner left"

var openStatuses = []models.EnrollmentStatus{models.EnrollmentActive, models.EnrollmentPaused}

func inOpenEnrollment() *db.Query {
	return db.Table("enrollments").Select("contact_id").WhereIn("status", openStatuses)
}

func suppressedEmails() *db.Query {
	return db.Table("suppressions").Select("email")
}

func ownersWithMailbox() *db.Query {
	return db.Table("mailboxes").Select("user_id").WhereEq("status", models.MailboxConnected)
}

// Enrollable narrows a contacts query to the contacts someone who can edit what editable allows may enroll right now.
func Enrollable(contacts *db.Query, editable models.Editable) *db.Query {
	contacts = contacts.
		WhereNull("contacts.hidden_at").
		WhereNotIn("contacts.id", inOpenEnrollment()).
		WhereNotIn("contacts.normalized_email", suppressedEmails()).
		WhereIn("contacts.owner_id", ownersWithMailbox())
	if !editable.All {
		contacts = contacts.WhereIn("contacts.owner_id", editable.Owners)
	}

	return contacts
}

type Skip struct {
	Reason SkipReason
	Detail string
}

// EnrollmentSkips says why each of the contacts can't be enrolled. Contacts that can be enrolled are left out.
func EnrollmentSkips(ctx context.Context, contacts []models.Contact, user *models.User) (map[int64]Skip, error) {
	ids := make([]int64, len(contacts))
	emails := make([]string, len(contacts))
	for i, contact := range contacts {
		ids[i] = contact.ID
		emails[i] = contact.NormalizedEmail
	}

	open, err := model.Query[models.Enrollment]().With("sequence").WhereIn("contact_id", ids).WhereIn("status", openStatuses).Get(ctx)
	if err != nil {
		return nil, err
	}
	sequenceOf := map[int64]string{}
	for _, enrollment := range open {
		sequenceOf[enrollment.ContactID] = enrollment.Sequence.Name
	}
	suppressed, err := db.Table("suppressions").WhereIn("email", emails).Pluck[string](ctx, "email")
	if err != nil {
		return nil, err
	}
	isSuppressed := map[string]bool{}
	for _, email := range suppressed {
		isSuppressed[email] = true
	}
	editable, err := models.EditableBy(ctx, user)
	if err != nil {
		return nil, err
	}
	withMailbox, err := ownersWithMailbox().Pluck[int64](ctx, "user_id")
	if err != nil {
		return nil, err
	}
	hasMailbox := map[int64]bool{}
	for _, id := range withMailbox {
		hasMailbox[id] = true
	}

	skips := map[int64]Skip{}
	for _, contact := range contacts {
		switch {
		case contact.OwnerID != nil && !editable.Allows(contact.OwnerID):
			skips[contact.ID] = Skip{Reason: SkipNotOwner}
		case sequenceOf[contact.ID] != "":
			skips[contact.ID] = Skip{Reason: SkipInSequence, Detail: sequenceOf[contact.ID]}
		case isSuppressed[contact.NormalizedEmail]:
			skips[contact.ID] = Skip{Reason: SkipSuppressed}
		case contact.OwnerID == nil || !hasMailbox[*contact.OwnerID]:
			detail := "No owner"
			if contact.Owner != nil {
				detail = contact.Owner.Name
			}
			skips[contact.ID] = Skip{Reason: SkipNoMailbox, Detail: detail}
		}
	}

	return skips, nil
}

// Enroll adds the contacts that can be enrolled to an active sequence, starting at start, and returns how many it added.
func Enroll(ctx context.Context, sequence *models.Sequence, contacts *db.Query, start time.Time, user *models.User) (int, error) {
	steps, err := SequenceSteps(ctx, sequence.ID)
	if err != nil {
		return 0, err
	}
	if len(steps) == 0 {
		return 0, fmt.Errorf("actions: sequence %d has no steps", sequence.ID)
	}

	editable, err := models.EditableBy(ctx, user)
	if err != nil {
		return 0, err
	}

	enrolled := 0
	err = db.Transaction(ctx, func(tx context.Context) error {
		ids, err := Enrollable(contacts, editable).Distinct().Pluck[int64](tx, "contacts.id")
		if err != nil {
			return err
		}
		now := date.Now(tx)
		rows := make([]db.Values, len(ids))
		for i, id := range ids {
			rows[i] = db.Values{
				"sequence_id":    sequence.ID,
				"contact_id":     id,
				"enrolled_by_id": user.ID,
				"status":         models.EnrollmentActive,
				"next_position":  steps[0].Position,
				"next_step_at":   start,
				"created_at":     now,
				"updated_at":     now,
			}
		}
		for chunk := range slices.Chunk(rows, 500) {
			if err := db.Table("enrollments").Insert(tx, chunk...); err != nil {
				return err
			}
		}
		enrolled = len(ids)

		return RecountSequence(tx, sequence.ID)
	})

	return enrolled, err
}

func Unenroll(ctx context.Context, enrollment *models.Enrollment) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		err := model.Update(tx, enrollment, db.Values{
			"status":       models.EnrollmentUnenrolled,
			"next_step_at": nil,
			"finished_at":  date.Now(tx),
		})
		if err != nil {
			return err
		}

		return RecountSequence(tx, enrollment.SequenceID)
	})
}

// PauseForDeparture pauses the open enrollments of contacts owned by a user who was deactivated.
func PauseForDeparture(ctx context.Context, user *models.User) error {
	owned := db.Table("contacts").Select("id").WhereEq("owner_id", user.ID)
	sequences, err := db.Table("enrollments").
		WhereIn("contact_id", owned).
		WhereEq("status", models.EnrollmentActive).
		Distinct().
		Pluck[int64](ctx, "sequence_id")
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		_, err := db.Table("enrollments").
			WhereIn("contact_id", owned).
			WhereEq("status", models.EnrollmentActive).
			Update(tx, db.Values{"status": models.EnrollmentPaused, "note": OwnerLeft, "updated_at": date.Now(tx)})
		if err != nil {
			return err
		}
		for _, id := range sequences {
			if err := RecountSequence(tx, id); err != nil {
				return err
			}
		}

		return nil
	})
}

func moveSequenceTasks(ctx context.Context, contactIDs []int64, ownerID int64) error {
	pending := db.Table("enrollments").
		Select("task_id").
		WhereIn("contact_id", contactIDs).
		WhereIn("status", openStatuses).
		WhereNotNull("task_id")
	_, err := db.Table("tasks").
		WhereIn("id", pending).
		WhereNull("completed_at").
		WhereNe("assignee_id", ownerID).
		Update(ctx, db.Values{"assignee_id": ownerID, "overdue_posted_at": nil, "updated_at": date.Now(ctx)})

	return err
}

// Reassign gives the contacts a new owner, who takes over their open sequence work.
func Reassign(ctx context.Context, contactIDs []int64, owner *models.User) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		_, err := db.Table("contacts").WhereIn("id", contactIDs).Update(tx, db.Values{"owner_id": owner.ID, "updated_at": date.Now(tx)})
		if err != nil {
			return err
		}

		return handOver(tx, contactIDs, owner.ID)
	})
}

// handOver gives the contacts' open sequence tasks to their new owner and resumes the enrollments that were paused
// over the previous one. If the new owner has no mailbox, the next email pauses the enrollment again.
func handOver(ctx context.Context, contactIDs []int64, ownerID int64) error {
	paused := func() *db.Query {
		return db.Table("enrollments").
			WhereIn("contact_id", contactIDs).
			WhereEq("status", models.EnrollmentPaused).
			WhereIn("note", []string{OwnerLeft, NoOwner, MailboxMissing})
	}
	sequences, err := paused().Distinct().Pluck[int64](ctx, "sequence_id")
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		if err := moveSequenceTasks(tx, contactIDs, ownerID); err != nil {
			return err
		}
		now := date.Now(tx)
		if _, err := paused().WhereNull("task_id").WhereNull("next_step_at").
			Update(tx, db.Values{"next_step_at": now}); err != nil {
			return err
		}
		_, err := paused().Update(tx, db.Values{"status": models.EnrollmentActive, "note": nil, "updated_at": now})
		if err != nil {
			return err
		}
		for _, id := range sequences {
			if err := RecountSequence(tx, id); err != nil {
				return err
			}
		}

		return nil
	})
}

// RecountSequence refreshes the sequence's enrollment counters and reply rate.
func RecountSequence(ctx context.Context, sequenceID int64) error {
	by := map[models.EnrollmentStatus]int{}
	enrolled := 0
	for _, status := range []models.EnrollmentStatus{
		models.EnrollmentActive, models.EnrollmentPaused, models.EnrollmentReplied, models.EnrollmentFinished,
		models.EnrollmentBounced, models.EnrollmentUnsubscribed,
	} {
		total, err := db.Table("enrollments").WhereEq("sequence_id", sequenceID).WhereEq("status", status).Count(ctx)
		if err != nil {
			return err
		}
		by[status] = int(total)
		enrolled += int(total)
	}
	// Sequences that keep going after a reply still count it, so replies come from replied_at.
	replied, err := db.Table("enrollments").WhereEq("sequence_id", sequenceID).WhereNotNull("replied_at").Count(ctx)
	if err != nil {
		return err
	}
	var replyRate *float64
	if enrolled > 0 {
		rate := float64(replied) / float64(enrolled)
		replyRate = &rate
	}

	_, err = db.Table("sequences").WhereEq("id", sequenceID).Update(ctx, db.Values{
		"enrolled_count": enrolled,
		"active_count":   by[models.EnrollmentActive],
		"replied_count":  replied,
		"bounced_count":  by[models.EnrollmentBounced],
		"finished_count": by[models.EnrollmentFinished],
		"reply_rate":     replyRate,
	})

	return err
}

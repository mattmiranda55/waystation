package contacts

import (
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/props"
)

type contactDrip struct {
	ID         int64                       `json:"id"`
	Drip       props.Ref                   `json:"drip"`
	DripStatus models.DripStatus           `json:"drip_status"`
	Status     models.DripEnrollmentStatus `json:"status"`
	Sent       int                         `json:"sent"`
	Next       *nextStep                   `json:"next"`
	WaitingFor *string                     `json:"waiting_for"`
	StartedAt  time.Time                   `json:"started_at"`
	EndedAt    *time.Time                  `json:"ended_at"`
}

// contactDrips is every drip campaign the contact was enrolled in, newest first, with their next email.
func contactDrips(r *web.Request, contact *models.Contact) ([]contactDrip, error) {
	enrollments, err := model.Query[models.DripEnrollment]().
		With("drip_campaign").
		WhereEq("contact_id", contact.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil || len(enrollments) == 0 {
		return []contactDrip{}, err
	}
	location, err := actions.InstallLocation(r)
	if err != nil {
		return nil, err
	}

	rows := make([]contactDrip, len(enrollments))
	for i, enrollment := range enrollments {
		drip := enrollment.DripCampaign
		sent, err := db.Table("drip_deliveries").WhereEq("drip_enrollment_id", enrollment.ID).
			WhereNotNull("sent_at").Count(r)
		if err != nil {
			return nil, err
		}
		row := contactDrip{
			ID:         enrollment.ID,
			Drip:       props.Ref{ID: drip.ID, Name: drip.Name},
			DripStatus: drip.Status,
			Status:     enrollment.Status,
			Sent:       int(sent),
			StartedAt:  enrollment.StartedAt,
			EndedAt:    enrollment.EndedAt,
		}
		if enrollment.Status == models.DripActive {
			if row.Next, row.WaitingFor, err = nextDripEmail(r, drip, &enrollment, contact, location); err != nil {
				return nil, err
			}
		}
		rows[i] = row
	}

	return rows, nil
}

func nextDripEmail(r *web.Request, drip *models.DripCampaign, enrollment *models.DripEnrollment, contact *models.Contact, location *time.Location) (*nextStep, *string, error) {
	emails, err := actions.DripEmails(r, drip.ID)
	if err != nil {
		return nil, nil, err
	}
	enrollment.Contact = contact
	next, ok := actions.NextDripEmail(drip, emails, enrollment, location)
	if !ok {
		return nil, nil, nil
	}
	if next.Email == nil {
		field, err := model.Query[models.CustomField]().
			WhereEq("entity", models.ContactField).
			WhereEq("key", *drip.DateField).
			First(r)
		if db.IsNotFound(err) {
			deleted := "a deleted date field"
			return nil, &deleted, nil
		}
		if err != nil {
			return nil, nil, err
		}
		return nil, &field.Label, nil
	}

	return &nextStep{Label: fmt.Sprintf("Email %d: %s", next.Position, next.Email.Subject), At: next.Due}, nil, nil
}

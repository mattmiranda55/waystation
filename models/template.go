package models

import "time"

type Template struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Subject     string    `json:"subject" db:",default"`
	HTML        string    `json:"html" db:"html,default"`
	Text        string    `json:"text" db:",default"`
	UpdatedByID *int64    `json:"updated_by_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	UpdatedBy      *User      `json:"updated_by,omitzero" model:"belongs_to"`
	Campaigns      []Campaign `json:"-" model:"has_many"`
	CampaignsCount *int       `json:"-" model:"count"`
}

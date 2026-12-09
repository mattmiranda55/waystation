package models

import "time"

type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`

	Contacts      []Contact `json:"-" model:"belongs_to_many"`
	ContactsCount *int      `json:"-" model:"count"`
}

package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
)

type Tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// NormalizedName is the lowercase name, for case-insensitive lookups and sorting.
	NormalizedName string    `json:"-"`
	CreatedAt      time.Time `json:"-"`
	UpdatedAt      time.Time `json:"-"`

	Contacts      []Contact `json:"-" model:"belongs_to_many"`
	ContactsCount *int      `json:"-" model:"count"`
}

func (t *Tag) Creating(_ context.Context) error {
	t.NormalizedName = strings.ToLower(t.Name)

	return nil
}

func (t *Tag) Updating(_ context.Context, values db.Values) error {
	if name, ok := values["name"].(string); ok {
		values["normalized_name"] = strings.ToLower(name)
	}

	return nil
}

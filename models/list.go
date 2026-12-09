package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type ListKind string

const (
	StaticList  ListKind = "static"
	SegmentList ListKind = "segment"
)

// List is a static list people add contacts to, or a segment whose members come from its rules.
type List struct {
	ID          int64                  `json:"id"`
	Name        string                 `json:"name"`
	Kind        ListKind               `json:"kind"`
	Description *string                `json:"description"`
	OwnerID     int64                  `json:"owner_id"`
	Rules       *db.JSON[SegmentRules] `json:"rules"`
	ComputedAt  *time.Time             `json:"computed_at"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`

	Owner        *User     `json:"owner,omitzero" model:"belongs_to"`
	Members      []Contact `json:"-" model:"belongs_to_many,table=list_members,parent_column=list_id,related_column=contact_id"`
	MembersCount *int      `json:"-" model:"count"`
}

type Match string

const (
	MatchAll Match = "all"
	MatchAny Match = "any"
)

type SegmentRules struct {
	Match  Match            `json:"match"`
	Groups []ConditionGroup `json:"groups"`
}

type ConditionGroup struct {
	Match      Match       `json:"match"`
	Conditions []Condition `json:"conditions"`
}

type Condition struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}

type ListAction string

const (
	Joined ListAction = "joined"
	Left   ListAction = "left"
)

type ListEvent struct {
	ID           int64      `json:"id"`
	ListID       int64      `json:"list_id"`
	ContactID    *int64     `json:"contact_id"`
	ContactName  *string    `json:"contact_name"`
	ContactEmail string     `json:"contact_email"`
	Action       ListAction `json:"action"`
	Via          string     `json:"via"`
	UserID       *int64     `json:"user_id"`
	At           time.Time  `json:"at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func UpdateList(list *List) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanEditAnyRecord() || list.OwnerID == user.ID)
	}
}

func DeleteList(list *List) auth.Ability[User] {
	return UpdateList(list)
}

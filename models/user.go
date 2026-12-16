package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type Role string

const (
	Admin   Role = "admin"
	Manager Role = "manager"
	Member  Role = "member"
	// Marketing edits contacts as a member does, and manages lists, segments, broadcasts, templates and suppressions.
	Marketing Role = "marketing"
)

type UserStatus string

const (
	Active      UserStatus = "active"
	Invited     UserStatus = "invited"
	Deactivated UserStatus = "deactivated"
)

type User struct {
	ID              int64              `json:"id"`
	Name            string             `json:"name"`
	Email           string             `json:"email"`
	EmailVerifiedAt *time.Time         `json:"email_verified_at"`
	Password        string             `json:"-"`
	Role            Role               `json:"role" db:",default"`
	Status          UserStatus         `json:"status" db:",default"`
	Timezone        string             `json:"timezone" db:",default"`
	RememberToken   *string            `json:"-"`
	ManagerID       *int64             `json:"manager_id"`
	Team            *string            `json:"team"`
	LastActiveAt    *time.Time         `json:"last_active_at"`
	Signature       string             `json:"-" db:",default"`
	BusinessDays    db.JSON[[]string]  `json:"-" db:",default"`
	BusinessStart   string             `json:"-" db:",default"`
	BusinessEnd     string             `json:"-" db:",default"`
	TestRecipients  *db.JSON[[]string] `json:"-"`
	MicrosoftID     *string            `json:"-"`

	OwnedContacts      []Contact `json:"-" model:"has_many,foreign_key=owner_id"`
	OwnedContactsCount *int      `json:"-" model:"count"`
	Invite             *Invite   `json:"-" model:"has_one"`
	Mailbox            *Mailbox  `json:"-" model:"has_one"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// Users keeps deactivated users from signing in, and signs them out on their next request.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("status", Active).Find(ctx, id)

	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereEq("status", Active).WhereEq("email", email).First(ctx)

	return auth.Found(&user, err)
}

func (u *User) IsAdmin() bool {
	return u.Role == Admin
}

// LeadsTeam reports whether the user sees their team's work as well as their own: admins see everyone's, managers their team tree's.
func (u *User) LeadsTeam() bool {
	return u.Role == Admin || u.Role == Manager
}

func (u *User) CanManageMarketing() bool {
	return u.Role == Admin || u.Role == Manager || u.Role == Marketing
}

var Roles = []Role{Admin, Manager, Marketing, Member}

var roleArticles = map[Role]string{Admin: "an admin", Manager: "a manager", Member: "a member", Marketing: "a marketer"}

// WithArticle is the role as a sentence reads it, like "a manager".
func (r Role) WithArticle() string {
	return roleArticles[r]
}

var Weekdays = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

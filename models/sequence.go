package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type SequenceStatus string

const (
	SequenceDraft  SequenceStatus = "draft"
	SequenceActive SequenceStatus = "active"
	SequencePaused SequenceStatus = "paused"
)

var SequenceStatuses = []SequenceStatus{SequenceActive, SequencePaused, SequenceDraft}

type Sequence struct {
	ID                     int64          `json:"id"`
	Name                   string         `json:"name"`
	Status                 SequenceStatus `json:"status" db:",default"`
	OwnerID                int64          `json:"owner_id"`
	StopOnReply            bool           `json:"stop_on_reply"`
	UnenrollCompanyOnReply bool           `json:"unenroll_company_on_reply"`
	IncludeUnsubscribeLink bool           `json:"include_unsubscribe_link"`
	TrackOpens             bool           `json:"track_opens"`
	TrackClicks            bool           `json:"track_clicks"`
	EnrolledCount          int            `json:"enrolled_count" db:",default"`
	ActiveCount            int            `json:"active_count" db:",default"`
	RepliedCount           int            `json:"replied_count" db:",default"`
	BouncedCount           int            `json:"bounced_count" db:",default"`
	FinishedCount          int            `json:"finished_count" db:",default"`
	EmailedCount           int            `json:"emailed_count" db:",default"`
	ReplyRate              *float64       `json:"reply_rate"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`

	Owner      *User          `json:"owner,omitzero" model:"belongs_to"`
	Steps      []SequenceStep `json:"steps,omitzero" model:"has_many"`
	StepsCount *int           `json:"-" model:"count"`
}

type StepType string

const (
	EmailStep StepType = "email"
	WaitStep  StepType = "wait"
	TaskStep  StepType = "task"
)

type SequenceStep struct {
	ID         int64    `json:"id"`
	SequenceID int64    `json:"sequence_id"`
	Position   int      `json:"position"`
	Type       StepType `json:"type"`
	Subject    string   `json:"subject" db:",default"`
	Body       *string  `json:"body"`
	SameThread bool     `json:"same_thread"`
	Days       int      `json:"days" db:",default"`
	TaskType   TaskType `json:"task_type" db:",default"`
	Title      string   `json:"title" db:",default"`
	Note       *string  `json:"note"`
	// Fillable email steps can be swapped or removed for one contact. Both kinds may send a bank template's
	// TemplateVersion instead of their own subject and body.
	Fillable        bool      `json:"fillable"`
	SalesTemplateID *int64    `json:"sales_template_id"`
	TemplateVersion *int      `json:"template_version"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type EnrollmentStatus string

const (
	EnrollmentActive       EnrollmentStatus = "active"
	EnrollmentPaused       EnrollmentStatus = "paused"
	EnrollmentReplied      EnrollmentStatus = "replied"
	EnrollmentFinished     EnrollmentStatus = "finished"
	EnrollmentBounced      EnrollmentStatus = "bounced"
	EnrollmentUnsubscribed EnrollmentStatus = "unsubscribed"
	EnrollmentUnenrolled   EnrollmentStatus = "unenrolled"
)

var EnrollmentStatuses = []EnrollmentStatus{EnrollmentActive, EnrollmentPaused, EnrollmentReplied, EnrollmentFinished, EnrollmentBounced, EnrollmentUnsubscribed, EnrollmentUnenrolled}

// Enrollment is one contact's way through a sequence. NextPosition is the position of the next step to run.
type Enrollment struct {
	ID           int64            `json:"id"`
	SequenceID   int64            `json:"sequence_id"`
	ContactID    int64            `json:"contact_id"`
	EnrolledByID *int64           `json:"enrolled_by_id"`
	Status       EnrollmentStatus `json:"status" db:",default"`
	NextPosition int              `json:"next_position" db:",default"`
	StepsDone    int              `json:"steps_done" db:",default"`
	NextStepAt   *time.Time       `json:"next_step_at"`
	Note         *string          `json:"note"`
	RepliedAt    *time.Time       `json:"replied_at"`
	FinishedAt   *time.Time       `json:"finished_at"`
	// ThreadMessageID is the last message sent in the enrollment's thread, which same-thread steps reply to.
	ThreadMessageID *string `json:"-"`
	ThreadUserID    *int64  `json:"-"`
	// SendingSince is set while a worker sends the next email, so another one doesn't send it too.
	SendingSince *time.Time `json:"-"`
	// DraftMessageID is the email Microsoft was last asked to send, until the send is recorded. DraftToken is its token.
	DraftMessageID *string `json:"-"`
	DraftToken     *string `json:"-"`
	// TaskID is the open task a task step waits on.
	TaskID    *int64    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Sequence *Sequence `json:"sequence,omitzero" model:"belongs_to"`
	Contact  *Contact  `json:"contact,omitzero" model:"belongs_to"`
}

// Open enrollments show the next step even while the previous task is pending.
func (e *Enrollment) CurrentStep(steps int) int {
	if e.Status == EnrollmentActive || e.Status == EnrollmentPaused {
		return min(e.StepsDone+1, steps)
	}

	return e.StepsDone
}

// UpdateSequence lets the person who created a sequence, or an admin or manager, change it.
func UpdateSequence(sequence *Sequence) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return canEdit(ctx, user, &sequence.OwnerID)
	}
}

// SequenceMessage is one email a sequence sent from a rep's mailbox.
type SequenceMessage struct {
	ID                int64              `json:"id"`
	EnrollmentID      int64              `json:"enrollment_id"`
	SequenceStepID    *int64             `json:"sequence_step_id"`
	ContactID         int64              `json:"contact_id"`
	UserID            *int64             `json:"user_id"`
	Token             string             `json:"-"`
	RecipientEmail    *string            `json:"-"`
	GraphMessageID    string             `json:"-"`
	ConversationID    string             `json:"-"`
	InternetMessageID string             `json:"-"`
	Subject           string             `json:"subject"`
	EnrollmentStepID  *int64             `json:"enrollment_step_id"`
	SalesTemplateID   *int64             `json:"sales_template_id"`
	TemplateVersion   *int               `json:"template_version"`
	SentAt            time.Time          `json:"sent_at"`
	RepliedAt         *time.Time         `json:"replied_at"`
	Links             *db.JSON[[]string] `json:"-"`
	OpenedAt          *time.Time         `json:"opened_at"`
	MachineOpen       bool               `json:"machine_open" db:",default"`
	ClickedAt         *time.Time         `json:"clicked_at"`
	Clicks            int                `json:"clicks" db:",default"`
	CreatedAt         time.Time          `json:"-"`
	UpdatedAt         time.Time          `json:"-"`

	Enrollment *Enrollment `json:"-" model:"belongs_to"`
	Contact    *Contact    `json:"-" model:"belongs_to"`
	User       *User       `json:"-" model:"belongs_to"`
}

type EnrollmentStepKind string

const (
	SwapStep   EnrollmentStepKind = "swap"
	RemoveStep EnrollmentStepKind = "remove"
	AddStep    EnrollmentStepKind = "add"
)

// EnrollmentStep changes one contact's way through a sequence. A swap or remove applies to the fillable step
// SequenceStepID. An add sends Days business days after SequenceStepID and always replies in the thread.
type EnrollmentStep struct {
	ID              int64              `json:"id"`
	EnrollmentID    int64              `json:"enrollment_id"`
	Kind            EnrollmentStepKind `json:"kind"`
	SequenceStepID  int64              `json:"sequence_step_id"`
	Days            int                `json:"days"`
	SalesTemplateID *int64             `json:"sales_template_id"`
	LockedVersion   *int               `json:"locked_version"`
	WaitedAt        *time.Time         `json:"waited_at"`
	SentAt          *time.Time         `json:"sent_at"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`

	SalesTemplate *SalesTemplate `json:"-" model:"belongs_to"`
}

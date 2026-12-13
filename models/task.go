package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type TaskType string

const (
	CallTask  TaskType = "call"
	EmailTask TaskType = "email"
	TodoTask  TaskType = "todo"
)

var TaskTypes = []TaskType{CallTask, EmailTask, TodoTask}

type Task struct {
	ID              int64      `json:"id"`
	AssigneeID      int64      `json:"assignee_id"`
	ContactID       *int64     `json:"contact_id"`
	Type            TaskType   `json:"type" db:",default"`
	Title           string     `json:"title"`
	Note            *string    `json:"note"`
	DueAt           *time.Time `json:"due_at"`
	CompletedAt     *time.Time `json:"completed_at"`
	EnrollmentID    *int64     `json:"enrollment_id"`
	SequenceStepID  *int64     `json:"-"`
	OverduePostedAt *time.Time `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Assignee *User    `json:"assignee,omitzero" model:"belongs_to"`
	Contact  *Contact `json:"contact,omitzero" model:"belongs_to"`
}

func UpdateTask(task *Task) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return canEdit(ctx, user, &task.AssigneeID)
	}
}

func DeleteTask(task *Task) auth.Ability[User] {
	return UpdateTask(task)
}

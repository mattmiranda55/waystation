// Package taskexports downloads the task list as CSV.
package taskexports

import (
	"time"

	"go.laravel.com/web"

	"app/handlers/tasks"
	"app/models"
	"app/support/exports"
)

func Show(r *web.Request) *web.Response {
	filters := tasks.Filters{View: "today", Type: "all"}
	var selection exports.Selection
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if err := r.QueryInto(&selection); err != nil {
		return web.Fail(err)
	}
	columns, err := exports.Columns(tasks.ExportColumns, selection.Columns)
	if err != nil {
		return web.Fail(err)
	}
	loc, err := exports.Location(r)
	if err != nil {
		return web.Fail(err)
	}
	day, err := tasks.Today(r)
	if err != nil {
		return web.Fail(err)
	}

	scoped, err := tasks.Scoped(r, models.CurrentUser(r), filters)
	if err != nil {
		return web.Fail(err)
	}
	query := tasks.InView(scoped, filters.View, day).With("contact.company", "assignee")
	if len(selection.IDs) > 0 {
		query = query.WhereIn("id", selection.IDs)
	}

	return exports.Download(r, "tasks", columns, query.ChunkByID(r, 500), func(chunk []models.Task) ([][]string, error) {
		sequences, err := tasks.Sequences(r, chunk)
		if err != nil {
			return nil, err
		}
		lines := make([][]string, len(chunk))
		for i, task := range chunk {
			for _, column := range columns {
				lines[i] = append(lines[i], cell(&task, sequences, column.Key, loc))
			}
		}
		return lines, nil
	})
}

func cell(task *models.Task, sequences map[int64]tasks.SequenceRef, key string, loc *time.Location) string {
	switch key {
	case "title":
		return task.Title
	case "type":
		return exports.Label(string(task.Type))
	case "sequence":
		return sequences[task.ID].Name
	case "owner":
		return task.Assignee.Name
	case "due_at":
		return exports.Time(task.DueAt, loc)
	case "completed_at":
		return exports.Time(task.CompletedAt, loc)
	case "note":
		return exports.Text(task.Note)
	}
	if task.Contact == nil {
		return ""
	}
	switch key {
	case "contact":
		return task.Contact.DisplayName()
	case "email":
		return task.Contact.Email
	}

	return exports.ContactCell(task.Contact, key, loc)
}

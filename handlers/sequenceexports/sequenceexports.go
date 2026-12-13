// Package sequenceexports downloads a sequence's enrollments as CSV.
package sequenceexports

import (
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/sequences"
	"app/models"
	"app/support/exports"
)

func Show(r *web.Request) *web.Response {
	sequence, err := model.FromRoute[models.Sequence](r, "sequence")
	if err != nil {
		return web.Fail(err)
	}

	filters := sequences.EnrollmentFilters{Status: "all"}
	var selection exports.Selection
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if err := r.QueryInto(&selection); err != nil {
		return web.Fail(err)
	}
	columns, err := exports.Columns(sequences.ExportColumns, selection.Columns)
	if err != nil {
		return web.Fail(err)
	}
	loc, err := exports.Location(r)
	if err != nil {
		return web.Fail(err)
	}

	steps, err := db.Table("sequence_steps").WhereEq("sequence_id", sequence.ID).WhereNe("type", models.WaitStep).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	query := sequences.Enrollments(sequence.ID, filters)
	if len(selection.IDs) > 0 {
		query = query.WhereIn("id", selection.IDs)
	}
	name := exports.Slug(sequence.Name) + "-enrollments"

	return exports.Download(r, name, columns, query.ChunkByID(r, 500), func(chunk []models.Enrollment) ([][]string, error) {
		lines := make([][]string, len(chunk))
		for i, enrollment := range chunk {
			for _, column := range columns {
				lines[i] = append(lines[i], cell(&enrollment, column.Key, steps, loc))
			}
		}
		return lines, nil
	})
}

func cell(enrollment *models.Enrollment, key string, steps int, loc *time.Location) string {
	switch key {
	case "status":
		return exports.Label(string(enrollment.Status))
	case "current_step":
		return strconv.Itoa(enrollment.CurrentStep(steps))
	case "enrolled_at":
		return exports.Time(&enrollment.CreatedAt, loc)
	case "replied_at":
		return exports.Time(enrollment.RepliedAt, loc)
	case "note":
		return exports.Text(enrollment.Note)
	}

	return exports.ContactCell(enrollment.Contact, key, loc)
}

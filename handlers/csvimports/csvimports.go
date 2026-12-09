// Package csvimports starts imports from uploaded CSV files.
package csvimports

import (
	"encoding/json"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type CSVForm struct {
	File           *web.Upload `json:"file"`
	Mapping        string      `json:"mapping"`
	UpdateExisting string      `json:"update_existing"`
	ListID         *int64      `json:"list_id"`
	NewList        string      `json:"new_list"`
}

func (f *CSVForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Message(rule.Required, "Choose a CSV file.")),
		rule.Field(&f.Mapping, rule.Message(rule.Required, "Map one column to Email.")),
		rule.Field(&f.UpdateExisting, rule.In("0", "1")),
		rule.Field(&f.NewList, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CSVForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !strings.HasPrefix(form.File.ContentType(), "text/") {
		return web.Fail(actions.Invalid("file", "Choose a CSV file."))
	}

	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	header, err := actions.ReadCSVHeader(file)
	file.Close()
	if problem, ok := err.(*actions.ImportProblem); ok {
		return web.Fail(actions.Invalid("file", problem.Message))
	}
	if err != nil {
		return web.Fail(err)
	}

	var mapping []string
	if err := json.Unmarshal([]byte(form.Mapping), &mapping); err != nil {
		return web.Fail(actions.Invalid("mapping", "Map one column to Email."))
	}
	fields, err := actions.MappingFields(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CheckMapping(header, mapping, fields); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	listID, err := actions.ImportList(r, form.ListID, strings.TrimSpace(form.NewList), user)
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.File.Store(r, storage.From(r), "imports")
	if err != nil {
		return web.Fail(err)
	}

	imp := models.Import{
		Source:   models.CSVImport,
		Name:     form.File.Name,
		UserID:   &user.ID,
		FilePath: &path,
		FileSize: form.File.Size,
	}
	imp.Options.V = models.ImportOptions{
		Header:         header,
		Mapping:        mapping,
		UpdateExisting: form.UpdateExisting == "1",
		ListID:         listID,
	}
	if err := actions.StartImport(r, &imp); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "CSV file import started", "color": "success"})

	return web.Back()
}

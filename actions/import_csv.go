package actions

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"golang.org/x/text/encoding/charmap"

	"app/models"
)

const SkipColumn = "skip"

// MappingField is a contact field a CSV column can fill.
type MappingField struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

var contactColumns = []MappingField{
	{Value: "email", Label: "Email"},
	{Value: "name", Label: "Full name"},
	{Value: "first_name", Label: "First name"},
	{Value: "last_name", Label: "Last name"},
	{Value: "job_title", Label: "Job title"},
	{Value: "company", Label: "Company name"},
	{Value: "lifecycle_stage", Label: "Lifecycle stage"},
	{Value: "tags", Label: "Tags"},
	{Value: "source", Label: "Source"},
}

// MappingFields lists what a CSV column can map to, custom contact fields included.
func MappingFields(ctx context.Context) ([]MappingField, error) {
	fields, err := model.Query[models.CustomField]().WhereEq("entity", models.ContactField).OrderBy("label").Get(ctx)
	if err != nil {
		return nil, err
	}

	options := append([]MappingField{}, contactColumns...)
	for _, field := range fields {
		options = append(options, MappingField{Value: "custom." + field.Key, Label: "Custom field: " + field.Label})
	}

	return append(options, MappingField{Value: SkipColumn, Label: "Do not import"}), nil
}

// ReadCSVHeader reads the column names from the first row.
func ReadCSVHeader(file io.Reader) ([]string, error) {
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, &ImportProblem{"The file is empty."}
	}
	if err != nil {
		return nil, &ImportProblem{"The first row can't be read as CSV."}
	}
	header[0] = strings.TrimPrefix(header[0], "\uFEFF")
	readable(header)

	return header, nil
}

// readable converts the Windows-1252 text Excel saves by default to UTF-8, in place.
func readable(row []string) {
	for i, value := range row {
		if !utf8.ValidString(value) {
			if decoded, err := charmap.Windows1252.NewDecoder().String(value); err == nil {
				value = decoded
			}
		}
		row[i] = strings.ReplaceAll(strings.ToValidUTF8(value, ""), "\x00", "")
	}
}

// CheckMapping makes sure each column maps to a known field and exactly one maps to Email.
func CheckMapping(header, mapping []string, fields []MappingField) error {
	if len(mapping) != len(header) {
		return Invalid("mapping", "Map every column, or set it to Do not import.")
	}

	known := map[string]bool{}
	for _, field := range fields {
		known[field.Value] = true
	}

	emails := 0
	for i, field := range mapping {
		if !known[field] {
			return Invalid("mapping", fmt.Sprintf("Pick a field for the %s column.", header[i]))
		}
		if field == "email" {
			emails++
		}
	}
	if emails != 1 {
		return Invalid("mapping", "Map one column to Email.")
	}

	return nil
}

func (run *importRun) csvStep(ctx context.Context) (bool, error) {
	file, err := storage.ReadStream(ctx, *run.imp.FilePath)
	if err != nil {
		return false, err
	}
	defer file.Close()

	start := run.cursor.Offset
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return false, err
	}

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	if run.cursor.Row == 0 {
		if _, err := reader.Read(); err != nil {
			return false, &ImportProblem{"The first row can't be read as CSV."}
		}
	}

	done := false
	for range importStepRows {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			done = true
			break
		}
		if err != nil {
			return false, &ImportProblem{fmt.Sprintf("Row %d can't be read as CSV. Fix the file and import it again.", run.cursor.Row+2)}
		}
		run.cursor.Row++
		readable(row)

		rec, problem := run.csvRecord(row)
		if problem != "" {
			err = run.skip(ctx, rec.skipped(models.InvalidValue, problem))
		} else {
			_, err = run.importContact(ctx, rec)
		}
		if err != nil {
			return false, err
		}
	}

	run.cursor.Offset = start + reader.InputOffset()
	run.imp.Progress = min(float64(run.cursor.Offset)/float64(max(run.imp.FileSize, 1)), 1)

	return done, nil
}

// csvRecord reads one row through the column mapping. A problem means a value doesn't fit its field.
func (run *importRun) csvRecord(row []string) (contactRecord, string) {
	rec := contactRecord{Label: fmt.Sprintf("Row %d", run.cursor.Row+1), Row: row}
	var first, last string
	problem := ""

	for i, field := range run.imp.Options.V.Mapping {
		if i >= len(row) {
			break
		}
		value := strings.TrimSpace(row[i])
		if value == "" {
			continue
		}

		switch field {
		case "email":
			rec.Email = value
		case "name":
			rec.Name = &value
		case "first_name":
			first = value
		case "last_name":
			last = value
		case "job_title":
			rec.JobTitle = &value
		case "company":
			rec.CompanyName = value
		case "source":
			rec.Source = &value
		case "tags":
			rec.Tags = splitTags(value)
		case "lifecycle_stage":
			stage, ok := parseStage(value)
			if !ok && problem == "" {
				problem = fmt.Sprintf("Lifecycle stage %q isn't one of the stages.", value)
			}
			rec.LifecycleStage = stage
		default:
			key, custom := strings.CutPrefix(field, "custom.")
			definition, known := run.fields[key]
			if !custom || !known {
				continue
			}
			converted, fieldProblem := customValue(definition, value)
			if fieldProblem != "" && problem == "" {
				problem = fieldProblem
			}
			if rec.CustomFields == nil {
				rec.CustomFields = map[string]any{}
			}
			rec.CustomFields[key] = converted
		}
	}

	if rec.Name == nil && (first != "" || last != "") {
		rec.Name = new(strings.TrimSpace(first + " " + last))
	}
	if rec.Name != nil {
		rec.Label = *rec.Name
	}

	return rec, problem
}

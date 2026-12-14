package models

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
)

type ImportOrigin string

const (
	CSVImport     ImportOrigin = "csv"
	HubSpotImport ImportOrigin = "hubspot"
	SendyImport   ImportOrigin = "sendy"
)

var importSourceLabels = map[ImportOrigin]string{
	CSVImport:     "CSV file",
	HubSpotImport: "HubSpot",
	SendyImport:   "Sendy",
}

func (s ImportOrigin) Label() string {
	return importSourceLabels[s]
}

type ImportStatus string

const (
	ImportRunning           ImportStatus = "running"
	ImportCompleted         ImportStatus = "completed"
	ImportCompletedSkipping ImportStatus = "completed_with_skips"
	ImportFailed            ImportStatus = "failed"
	ImportCanceled          ImportStatus = "canceled"
)

// Import brings contacts and related records in from a CSV file, HubSpot or Sendy. It runs as a chain of queued steps.
type Import struct {
	ID          int64                    `json:"id"`
	Source      ImportOrigin             `json:"source"`
	Name        string                   `json:"name"`
	Status      ImportStatus             `json:"status" db:",default"`
	UserID      *int64                   `json:"user_id"`
	Options     db.JSON[ImportOptions]   `json:"-"`
	Credentials *crypt.Encrypted[string] `json:"-"`
	FilePath    *string                  `json:"-"`
	FileSize    int64                    `json:"-" db:",default"`
	Cursor      *db.JSON[ImportCursor]   `json:"-"`
	Revision    int                      `json:"-"`
	RecoveryAt  *time.Time               `json:"-"`
	Progress    float64                  `json:"progress" db:",default"`
	Created     int                      `json:"created" db:",default"`
	Updated     int                      `json:"updated" db:",default"`
	Skipped     int                      `json:"skipped" db:",default"`
	Suppressed  int                      `json:"suppressed" db:",default"`
	Breakdown   db.JSON[[]ImportTally]   `json:"breakdown"`
	Owners      *db.JSON[[]ImportOwner]  `json:"-"`
	Error       *string                  `json:"error"`
	StartedAt   time.Time                `json:"started_at"`
	FinishedAt  *time.Time               `json:"finished_at"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

type ImportOptions struct {
	// Header and Mapping line up by column: Mapping names the field each CSV column fills.
	Header         []string `json:"header,omitempty"`
	Mapping        []string `json:"mapping,omitempty"`
	UpdateExisting bool     `json:"update_existing"`
	ListID         *int64   `json:"list_id,omitempty"`
	Parts          []string `json:"parts,omitempty"`
	Host           string   `json:"host,omitempty"`
	Port           int      `json:"port,omitempty"`
	Database       string   `json:"database,omitempty"`
	Username       string   `json:"username,omitempty"`
	// Properties are the HubSpot custom properties the import brings in as custom fields.
	Properties []ImportProperty `json:"properties,omitempty"`
}

type ImportProperty struct {
	Entity CustomFieldEntity `json:"entity"`
	Name   string            `json:"name"`
	Key    string            `json:"key"`
	// Labels maps option values to the labels the dropdown field stores.
	Labels map[string]string `json:"labels,omitempty"`
}

// ImportCursor is where the next step picks up.
type ImportCursor struct {
	Offset int64  `json:"offset,omitempty"`
	Row    int    `json:"row,omitempty"`
	Stage  string `json:"stage,omitempty"`
	After  string `json:"after,omitempty"`
}

type ImportTally struct {
	Type    string `json:"type"`
	Created int    `json:"created"`
	Updated int    `json:"updated"`
	Skipped int    `json:"skipped"`
}

// ImportOwner pairs a record owner in the source system with the Waystation user of the same email.
type ImportOwner struct {
	SourceID    string `json:"source_id"`
	SourceEmail string `json:"source_email"`
	UserID      *int64 `json:"user_id"`
	Contacts    int    `json:"contacts"`
}

type SkipReason string

const (
	NoEmail         SkipReason = "no_email"
	InvalidEmail    SkipReason = "invalid_email"
	DuplicateRow    SkipReason = "duplicate_row"
	AlreadyExists   SkipReason = "exists"
	InvalidValue    SkipReason = "invalid_value"
	DuplicateDomain SkipReason = "duplicate_domain"
)

var skipReasonLabels = map[SkipReason]string{
	NoEmail:         "No email address",
	InvalidEmail:    "Email isn't valid",
	DuplicateRow:    "Email appears earlier in the import",
	AlreadyExists:   "Contact already exists",
	InvalidValue:    "Value doesn't fit the field",
	DuplicateDomain: "Domain already used by another company",
}

func (r SkipReason) Label() string {
	return skipReasonLabels[r]
}

type ImportSkip struct {
	ID        int64              `json:"id"`
	ImportID  int64              `json:"import_id"`
	Record    string             `json:"record"`
	Type      string             `json:"type"`
	SourceID  *string            `json:"source_id"`
	Reason    SkipReason         `json:"reason"`
	Detail    *string            `json:"detail"`
	Row       *db.JSON[[]string] `json:"-"`
	CreatedAt time.Time          `json:"created_at"`
}

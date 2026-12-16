package models

import (
	"time"

	"go.laravel.com/db"
)

type DomainStatus string

const (
	DomainPending  DomainStatus = "pending"
	DomainVerified DomainStatus = "verified"
	DomainFailed   DomainStatus = "failed"
)

// SendingDomain is a domain broadcasts send from through Amazon SES.
type SendingDomain struct {
	ID         int64                `json:"id"`
	Domain     string               `json:"domain"`
	Status     DomainStatus         `json:"status"`
	Records    db.JSON[[]DNSRecord] `json:"records"`
	CheckedAt  *time.Time           `json:"checked_at"`
	VerifiedAt *time.Time           `json:"verified_at"`
	CreatedAt  time.Time            `json:"created_at"`
	UpdatedAt  time.Time            `json:"updated_at"`
}

type DNSRecord struct {
	Purpose string       `json:"purpose"`
	Type    string       `json:"type"`
	Name    string       `json:"name"`
	Value   string       `json:"value"`
	Status  DomainStatus `json:"status"`
	Found   *string      `json:"found,omitempty"`
}

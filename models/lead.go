package models

import (
	"fmt"
	"time"

	"go.laravel.com/db"
)

const LeadKeyPrefix = "wsk_"

type LeadSourceKind string

const (
	FormSource LeadSourceKind = "form"
	APISource  LeadSourceKind = "api"
)

// LeadSource is a form or another system that sends inbound leads. API sources sign in with their own key.
type LeadSource struct {
	ID             int64          `json:"id"`
	Name           string         `json:"name"`
	Kind           LeadSourceKind `json:"kind"`
	KeyHash        *string        `json:"-"`
	KeyHint        *string        `json:"key_hint"`
	CreatedByID    *int64         `json:"created_by_id"`
	LastReceivedAt *time.Time     `json:"last_received_at"`
	DeletedAt      *time.Time     `json:"deleted_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`

	CreatedBy *User `json:"created_by,omitzero" model:"belongs_to,foreign_key=created_by_id"`
}

// Value is how routing conditions and the lead filters name the source, like "api:3".
func (s LeadSource) Value() string {
	return fmt.Sprintf("%s:%d", s.Kind, s.ID)
}

type RoutingMethod string

const (
	RoundRobin RoutingMethod = "round_robin"
	FixedUser  RoutingMethod = "fixed"
)

type RoutingCondition struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}

// RoutingRule picks an owner for new leads that match its conditions. Rules are tried in position order.
type RoutingRule struct {
	ID             int64                       `json:"id"`
	Name           string                      `json:"name"`
	Position       int                         `json:"position"`
	Active         bool                        `json:"active" db:",default"`
	Match          Match                       `json:"match"`
	Conditions     db.JSON[[]RoutingCondition] `json:"conditions"`
	Method         RoutingMethod               `json:"method"`
	TeamID         *int64                      `json:"team_id"`
	IncludeManager bool                        `json:"include_manager" db:",default"`
	UserID         *int64                      `json:"user_id"`
	LastAssignedID *int64                      `json:"-"`
	LastMatchedAt  *time.Time                  `json:"last_matched_at"`
	CreatedAt      time.Time                   `json:"created_at"`
	UpdatedAt      time.Time                   `json:"updated_at"`
}

type LeadStatus string

const (
	NewLead       LeadStatus = "new"
	QualifiedLead LeadStatus = "qualified"
	RejectedLead  LeadStatus = "rejected"
)

var LeadStatuses = []LeadStatus{NewLead, QualifiedLead, RejectedLead}

// LeadRouting says how the lead's owner was chosen.
type LeadRouting string

const (
	RoutedByRule   LeadRouting = "rule"
	RoutedFallback LeadRouting = "fallback"
	ExistingOwner  LeadRouting = "existing_owner"
	Reassigned     LeadRouting = "reassigned"
)

var RejectReasons = []string{"Spam or fake details", "Not a fit", "Duplicate", "Job seeker or student", "Competitor", "Other"}

type LeadField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
}

// InboundLead is one submission from a lead source, waiting in the lead inbox until someone qualifies or rejects it.
type InboundLead struct {
	ID           int64      `json:"id"`
	ContactID    int64      `json:"contact_id"`
	LeadSourceID int64      `json:"lead_source_id"`
	Status       LeadStatus `json:"status" db:",default"`
	// StatusChangedAt is when someone last qualified, rejected or reopened the lead.
	StatusChangedAt *time.Time  `json:"-"`
	Existing        bool        `json:"existing" db:",default"`
	Routing         LeadRouting `json:"routing"`
	RoutingRuleID   *int64      `json:"routing_rule_id"`
	// RoutingLabel keeps the rule's name, or who reassigned the lead, after the rule or user is gone.
	RoutingLabel    *string              `json:"routing_label"`
	Fields          db.JSON[[]LeadField] `json:"fields"`
	RejectionReason *string              `json:"rejection_reason"`
	RejectionNote   *string              `json:"rejection_note"`
	ReceivedAt      time.Time            `json:"received_at"`
	PageURL         *string              `json:"page_url" db:"page_url"`
	Referrer        *string              `json:"referrer"`
	IPAddress       *string              `json:"ip_address" db:"ip_address"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`

	Contact    *Contact    `json:"contact,omitzero" model:"belongs_to"`
	LeadSource *LeadSource `json:"lead_source,omitzero" model:"belongs_to"`
}

func (InboundLead) TableName() string {
	return "leads"
}

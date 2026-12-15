package paubox

import "time"

// Filter is a segment or automation filter. A rule sets Type "rule" with
// Field, Operator and Value; a group sets Type "and" or "or" with Rules.
type Filter struct {
	Type     string   `json:"type"`
	Field    string   `json:"field,omitempty"`
	Operator string   `json:"operator,omitempty"`
	Value    any      `json:"value,omitempty"`
	Rules    []Filter `json:"rules,omitempty"`
}

// Segment is a static or dynamic group of contacts.
type Segment struct {
	Object    string        `json:"object"`
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Type      string        `json:"type"`
	Filter    *Filter       `json:"filter"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt *time.Time    `json:"updated_at"`
	Forms     []SegmentForm `json:"forms"`
}

// SegmentForm is a Paubox Form linked to a segment.
type SegmentForm struct {
	FormID    string    `json:"form_id"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateSegmentRequest is the request for [Client.CreateSegment]. Leave
// Filter nil for a static segment.
type CreateSegmentRequest struct {
	Name   string  `json:"name"`
	Filter *Filter `json:"filter,omitempty"`
}

// CreateSegmentResponse is the result of [Client.CreateSegment].
type CreateSegmentResponse struct {
	Object string `json:"object"`
	ID     string `json:"id"`
	Name   string `json:"name"`
}

// UpdateSegmentRequest is the request for [Client.UpdateSegment].
type UpdateSegmentRequest struct {
	Name   *string `json:"name,omitempty"`
	Filter *Filter `json:"filter,omitempty"`
}

// PreviewSegmentRequest is the request for [Client.PreviewSegment].
type PreviewSegmentRequest struct {
	Filter Filter `json:"filter"`
}

// SegmentPreview is the result of [Client.PreviewSegment].
type SegmentPreview struct {
	Object        string           `json:"object"`
	ContactsCount int              `json:"contacts_count"`
	Sample        []ContactSummary `json:"sample"`
}

// ListSegmentsParams are the optional query parameters for
// [Client.ListSegments]. Type is "static" or "dynamic".
type ListSegmentsParams struct {
	ListParams
	Type string
}

// SegmentMetricsParams are the optional query parameters for
// [Client.GetSegmentMetrics].
type SegmentMetricsParams struct {
	Metrics    []string
	Dimensions []string
	SegmentIDs []string
}

// SegmentMetrics is the result of [Client.GetSegmentMetrics].
type SegmentMetrics struct {
	Object     string           `json:"object"`
	Metrics    []string         `json:"metrics"`
	Dimensions []string         `json:"dimensions"`
	Totals     map[string]int64 `json:"totals"`
	Data       []map[string]any `json:"data"`
}

// Topic is a subscription topic contacts can opt in to or out of.
type Topic struct {
	Object              string    `json:"object"`
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	Description         *string   `json:"description"`
	DefaultSubscription string    `json:"default_subscription"`
	Visibility          string    `json:"visibility"`
	CreatedAt           time.Time `json:"created_at"`
}

// CreateTopicRequest is the request for [Client.CreateTopic].
// DefaultSubscription is "opt_in" or "opt_out"; Visibility is "public" or
// "private".
type CreateTopicRequest struct {
	Name                string  `json:"name"`
	Description         *string `json:"description,omitempty"`
	DefaultSubscription string  `json:"default_subscription"`
	Visibility          string  `json:"visibility,omitempty"`
}

// UpdateTopicRequest is the request for [Client.UpdateTopic]. Only the
// fields set are sent; [Null] clears Description.
type UpdateTopicRequest struct {
	Name        *string          `json:"name,omitempty"`
	Description Nullable[string] `json:"description,omitempty"`
	Visibility  *string          `json:"visibility,omitempty"`
}

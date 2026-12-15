package paubox

import "time"

// ContactSummary is a contact as returned in lists.
type ContactSummary struct {
	Object          string     `json:"object"`
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	FirstName       *string    `json:"first_name"`
	LastName        *string    `json:"last_name"`
	Unsubscribed    bool       `json:"unsubscribed"`
	CreatedAt       time.Time  `json:"created_at"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
	RestorableUntil *time.Time `json:"restorable_until,omitempty"`
}

// Contact is a single contact with its property values.
type Contact struct {
	ContactSummary
	Properties map[string]TypedPropertyValue `json:"properties"`
	UpdatedAt  time.Time                     `json:"updated_at"`
}

// TypedPropertyValue is a contact property value together with the type of
// its property definition.
type TypedPropertyValue struct {
	Value any    `json:"value"`
	Type  string `json:"type"`
}

// SegmentRef names a segment by id in contact and import requests.
type SegmentRef struct {
	ID string `json:"id"`
}

// TopicSubscription sets a contact's subscription to a topic. Subscription
// is "opt_in" or "opt_out".
type TopicSubscription struct {
	ID           string `json:"id"`
	Subscription string `json:"subscription"`
}

// CreateContactRequest is the request for [Client.CreateContact]. Email is
// required. Properties maps property keys to string, number, boolean or nil
// values.
type CreateContactRequest struct {
	Email        string              `json:"email"`
	FirstName    *string             `json:"first_name,omitempty"`
	LastName     *string             `json:"last_name,omitempty"`
	Unsubscribed *bool               `json:"unsubscribed,omitempty"`
	Properties   map[string]any      `json:"properties,omitempty"`
	Segments     []SegmentRef        `json:"segments,omitempty"`
	Topics       []TopicSubscription `json:"topics,omitempty"`
}

// CreateContactResponse is the result of [Client.CreateContact]. Restored is
// true when the email belonged to a soft-deleted contact that was restored.
type CreateContactResponse struct {
	Object   string `json:"object"`
	ID       string `json:"id"`
	Restored bool   `json:"restored"`
}

// UpdateContactRequest is the request for [Client.UpdateContact]. Only the
// fields set are sent; [Null] clears a name. Properties merge: a key set to
// nil clears it, keys left out keep their value.
type UpdateContactRequest struct {
	FirstName    Nullable[string] `json:"first_name,omitempty"`
	LastName     Nullable[string] `json:"last_name,omitempty"`
	Unsubscribed *bool            `json:"unsubscribed,omitempty"`
	Properties   map[string]any   `json:"properties,omitempty"`
}

// DeleteContactResponse is the result of [Client.DeleteContact]. The contact
// can be restored with [Client.RestoreContact] until RestorableUntil.
type DeleteContactResponse struct {
	DeletedObject
	RestorableUntil *time.Time `json:"restorable_until"`
}

// ListContactsParams are the optional query parameters for
// [Client.ListContacts]. Status takes any of "subscribed", "unsubscribed"
// and "deleted".
type ListContactsParams struct {
	ListParams
	SegmentID string
	Search    string
	Deleted   *bool
	Status    []string
}

// ContactSegment is a segment a contact belongs to.
type ContactSegment struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

// ContactTopic is a contact's subscription to a topic.
type ContactTopic struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  *string `json:"description"`
	Subscription string  `json:"subscription"`
}

// UpdateContactTopicsRequest is the request for [Client.UpdateContactTopics].
type UpdateContactTopicsRequest struct {
	Topics []TopicSubscription `json:"topics"`
}

// ContactActivity is one entry in a contact's activity feed.
type ContactActivity struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	OccurredAt time.Time      `json:"occurred_at"`
	Data       map[string]any `json:"data"`
}

// ListContactActivityParams are the optional query parameters for
// [Client.ListContactActivity].
type ListContactActivityParams struct {
	ListParams
	Type string
}

// ContactEngagement summarises a contact's recent email engagement.
type ContactEngagement struct {
	Object        string     `json:"object"`
	ContactID     string     `json:"contact_id"`
	WindowDays    int        `json:"window_days"`
	Delivered     int        `json:"delivered"`
	Opened        int        `json:"opened"`
	Clicked       int        `json:"clicked"`
	OpenRate      float64    `json:"open_rate"`
	ClickRate     float64    `json:"click_rate"`
	LastOpenedAt  *time.Time `json:"last_opened_at"`
	LastClickedAt *time.Time `json:"last_clicked_at"`
}

// ConsentRecord is one change to a contact's global or topic subscription.
type ConsentRecord struct {
	ID         string        `json:"id"`
	OccurredAt time.Time     `json:"occurred_at"`
	Scope      string        `json:"scope"`
	TopicID    *string       `json:"topic_id"`
	Action     string        `json:"action"`
	Source     ConsentSource `json:"source"`
}

// ConsentSource says what made a consent change.
type ConsentSource struct {
	Type        string  `json:"type"`
	ID          *string `json:"id"`
	BroadcastID *string `json:"broadcast_id"`
}

// ContactProperty is a contact property definition.
type ContactProperty struct {
	Object        string    `json:"object"`
	ID            string    `json:"id"`
	Key           string    `json:"key"`
	Label         *string   `json:"label"`
	Type          string    `json:"type"`
	FallbackValue any       `json:"fallback_value"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreateContactPropertyRequest is the request for
// [Client.CreateContactProperty]. Type is "string", "number", "boolean" or
// "date".
type CreateContactPropertyRequest struct {
	Key           string  `json:"key"`
	Label         *string `json:"label,omitempty"`
	Type          string  `json:"type"`
	FallbackValue any     `json:"fallback_value,omitempty"`
}

// UpdateContactPropertyRequest is the request for
// [Client.UpdateContactProperty]. Only the fields set are sent; [Null]
// clears a field.
type UpdateContactPropertyRequest struct {
	Label         Nullable[string] `json:"label,omitempty"`
	FallbackValue Nullable[any]    `json:"fallback_value,omitempty"`
}

// ContactImport is a contact import and its progress.
type ContactImport struct {
	Object             string               `json:"object"`
	ID                 string               `json:"id"`
	Status             string               `json:"status"`
	FileName           *string              `json:"file_name"`
	OnConflict         string               `json:"on_conflict"`
	ColumnMap          *ColumnMap           `json:"column_map"`
	Segments           []SegmentRef         `json:"segments"`
	Topics             []TopicSubscription  `json:"topics"`
	TriggerAutomations bool                 `json:"trigger_automations"`
	Counts             ImportCounts         `json:"counts"`
	FailedRowsURL      *string              `json:"failed_rows_url"`
	FailureReason      *string              `json:"failure_reason"`
	Upload             *ContactImportUpload `json:"upload"`
	CreatedAt          time.Time            `json:"created_at"`
	StartedAt          *time.Time           `json:"started_at"`
	CompletedAt        *time.Time           `json:"completed_at"`
}

// ContactImportUpload is the presigned request to upload an import's file
// with.
type ContactImportUpload struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt time.Time         `json:"expires_at"`
}

// ImportCounts are an import's row counts.
type ImportCounts struct {
	Total   int `json:"total"`
	Created int `json:"created"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
	Failed  int `json:"failed"`
}

// ColumnMap maps import file headers onto contact fields. Each field names
// the header of the column that fills it.
type ColumnMap struct {
	Email        string                       `json:"email,omitempty"`
	FirstName    string                       `json:"first_name,omitempty"`
	LastName     string                       `json:"last_name,omitempty"`
	Unsubscribed string                       `json:"unsubscribed,omitempty"`
	Properties   map[string]ColumnMapProperty `json:"properties,omitempty"`
}

// ColumnMapProperty maps one import column onto a contact property. Type is
// only needed for a property key that doesn't exist yet.
type ColumnMapProperty struct {
	Column string `json:"column"`
	Type   string `json:"type,omitempty"`
}

// CreateContactImportRequest is the request for [Client.CreateContactImport].
// ContentType is "text/csv" or "application/gzip"; SizeBytes is the file's
// exact size.
type CreateContactImportRequest struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
}

// ContactImportPreview is the result of [Client.PreviewContactImport].
type ContactImportPreview struct {
	Object             string     `json:"object"`
	ID                 string     `json:"id"`
	Delimiter          string     `json:"delimiter"`
	Headers            []string   `json:"headers"`
	Sample             [][]string `json:"sample"`
	SuggestedColumnMap ColumnMap  `json:"suggested_column_map"`
}

// StartContactImportRequest is the request for [Client.StartContactImport].
// OnConflict is "upsert" or "skip".
type StartContactImportRequest struct {
	ColumnMap          ColumnMap           `json:"column_map"`
	OnConflict         string              `json:"on_conflict,omitempty"`
	Segments           []SegmentRef        `json:"segments,omitempty"`
	Topics             []TopicSubscription `json:"topics,omitempty"`
	TriggerAutomations *bool               `json:"trigger_automations,omitempty"`
}

// ListContactImportsParams are the optional query parameters for
// [Client.ListContactImports].
type ListContactImportsParams struct {
	ListParams
	Status string
}

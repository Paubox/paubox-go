package paubox

import "time"

// Export is a CSV (or zip) export and its status. DownloadURL is set once
// Status is "completed" and is valid for 15 minutes from each read.
type Export struct {
	Object           string     `json:"object"`
	ID               string     `json:"id"`
	Type             string     `json:"type"`
	Layout           string     `json:"layout"`
	Status           string     `json:"status"`
	SegmentID        *string    `json:"segment_id"`
	Search           *string    `json:"search"`
	ContactStatus    *string    `json:"contact_status"`
	SelectedContacts *int       `json:"selected_contacts"`
	BroadcastID      *string    `json:"broadcast_id"`
	BroadcastIDs     []string   `json:"broadcast_ids"`
	StartDate        *string    `json:"start_date"`
	EndDate          *string    `json:"end_date"`
	Rows             *int       `json:"rows"`
	DownloadURL      *string    `json:"download_url"`
	ExpiresAt        *time.Time `json:"expires_at"`
	FailureReason    *string    `json:"failure_reason"`
	CreatedAt        time.Time  `json:"created_at"`
	CompletedAt      *time.Time `json:"completed_at"`
}

// CreateExportRequest is the request for [Client.CreateExport]. Type is
// "contacts", "broadcast_recipients", "broadcast_report" or
// "broadcast_analytics"; Layout is "standard" or "classic".
type CreateExportRequest struct {
	Type          string   `json:"type"`
	Layout        string   `json:"layout,omitempty"`
	SegmentID     string   `json:"segment_id,omitempty"`
	ContactStatus string   `json:"contact_status,omitempty"`
	ContactIDs    []string `json:"contact_ids,omitempty"`
	BroadcastID   string   `json:"broadcast_id,omitempty"`
	BroadcastIDs  []string `json:"broadcast_ids,omitempty"`
	StartDate     string   `json:"start_date,omitempty"`
	EndDate       string   `json:"end_date,omitempty"`
	Search        *string  `json:"search,omitempty"`
}

// AuditEntry is one entry in the audit log.
type AuditEntry struct {
	Object     string        `json:"object"`
	ID         string        `json:"id"`
	OccurredAt time.Time     `json:"occurred_at"`
	Actor      AuditActor    `json:"actor"`
	Action     string        `json:"action"`
	Resource   AuditResource `json:"resource"`
	IP         *string       `json:"ip"`
	UserAgent  *string       `json:"user_agent"`
}

// AuditActor is who made an audited change. Type is "user", "api_key" or
// "system".
type AuditActor struct {
	Type string  `json:"type"`
	ID   *string `json:"id"`
	Name *string `json:"name"`
}

// AuditResource is what an audited change acted on.
type AuditResource struct {
	Type string  `json:"type"`
	ID   *string `json:"id"`
	Name *string `json:"name"`
}

// ListAuditLogParams are the optional query parameters for
// [Client.ListAuditLog]. Filters combine with AND.
type ListAuditLogParams struct {
	ListParams
	ActorType    string
	ActorID      string
	Action       string
	ResourceType string
	ResourceID   string
	ResourceName string
	StartDate    string
	EndDate      string
}

// Settings are the account's sending settings.
type Settings struct {
	Object          string                  `json:"object"`
	Business        BusinessSettings        `json:"business"`
	Sending         SendingSettings         `json:"sending"`
	UnsubscribePage UnsubscribePageSettings `json:"unsubscribe_page"`
	AutoPause       AutoPauseSettings       `json:"auto_pause"`
	UpdatedAt       time.Time               `json:"updated_at"`
}

// BusinessSettings hold the company name and the physical address sending
// requires.
type BusinessSettings struct {
	CompanyName     *string `json:"company_name,omitempty"`
	PhysicalAddress *string `json:"physical_address,omitempty"`
}

// SendingSettings hold the default sender addresses.
type SendingSettings struct {
	DefaultFrom    *string `json:"default_from,omitempty"`
	DefaultReplyTo *string `json:"default_reply_to,omitempty"`
}

// UnsubscribePageSettings hold the unsubscribe page's branding. LogoURL is
// read-only.
type UnsubscribePageSettings struct {
	LogoURL         *string `json:"logo_url,omitempty"`
	PrimaryColor    *string `json:"primary_color,omitempty"`
	TextColor       *string `json:"text_color,omitempty"`
	BackgroundColor *string `json:"background_color,omitempty"`
	Title           *string `json:"title,omitempty"`
	Description     *string `json:"description,omitempty"`
}

// AutoPauseSettings hold the bounce and complaint rates, as percentages,
// that fail a sending broadcast.
type AutoPauseSettings struct {
	Enabled       bool     `json:"enabled"`
	BounceRate    *float64 `json:"bounce_rate"`
	ComplaintRate *float64 `json:"complaint_rate"`
}

// UpdateSettingsRequest is the request for [Client.UpdateSettings]. Only the
// sections and fields set are sent; [Null] clears a field.
type UpdateSettingsRequest struct {
	Business        *BusinessUpdate        `json:"business,omitempty"`
	Sending         *SendingUpdate         `json:"sending,omitempty"`
	UnsubscribePage *UnsubscribePageUpdate `json:"unsubscribe_page,omitempty"`
	AutoPause       *AutoPauseUpdate       `json:"auto_pause,omitempty"`
}

// BusinessUpdate changes the business settings.
type BusinessUpdate struct {
	CompanyName     Nullable[string] `json:"company_name,omitempty"`
	PhysicalAddress Nullable[string] `json:"physical_address,omitempty"`
}

// SendingUpdate changes the default sender addresses.
type SendingUpdate struct {
	DefaultFrom    Nullable[string] `json:"default_from,omitempty"`
	DefaultReplyTo Nullable[string] `json:"default_reply_to,omitempty"`
}

// UnsubscribePageUpdate changes the unsubscribe page's branding. The logo
// can't be set here.
type UnsubscribePageUpdate struct {
	PrimaryColor    Nullable[string] `json:"primary_color,omitempty"`
	TextColor       Nullable[string] `json:"text_color,omitempty"`
	BackgroundColor Nullable[string] `json:"background_color,omitempty"`
	Title           Nullable[string] `json:"title,omitempty"`
	Description     Nullable[string] `json:"description,omitempty"`
}

// AutoPauseUpdate changes the auto-pause settings.
type AutoPauseUpdate struct {
	Enabled       *bool             `json:"enabled,omitempty"`
	BounceRate    Nullable[float64] `json:"bounce_rate,omitempty"`
	ComplaintRate Nullable[float64] `json:"complaint_rate,omitempty"`
}

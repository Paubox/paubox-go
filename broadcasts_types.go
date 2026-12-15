package paubox

import "time"

// BroadcastSummary is a broadcast as returned in lists.
type BroadcastSummary struct {
	Object      string     `json:"object"`
	ID          string     `json:"id"`
	Name        *string    `json:"name"`
	SegmentID   *string    `json:"segment_id"`
	TopicID     *string    `json:"topic_id"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	SentAt      *time.Time `json:"sent_at"`
}

// Broadcast is a single broadcast with its content.
type Broadcast struct {
	BroadcastSummary
	From              string          `json:"from"`
	ReplyTo           []string        `json:"reply_to"`
	Subject           *string         `json:"subject"`
	PreviewText       *string         `json:"preview_text"`
	HTML              *string         `json:"html"`
	Text              *string         `json:"text"`
	TemplateID        *string         `json:"template_id"`
	TemplateVersionID *string         `json:"template_version_id"`
	BrandID           *string         `json:"brand_id"`
	Brand             *BroadcastBrand `json:"brand"`
	RecipientsCount   *int            `json:"recipients_count"`
	FailureReason     *string         `json:"failure_reason"`
	CanceledAt        *time.Time      `json:"canceled_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// BroadcastBrand is the sender detail a broadcast was given.
type BroadcastBrand struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	CompanyName     *string `json:"company_name"`
	PhysicalAddress *string `json:"physical_address"`
	FromName        *string `json:"from_name"`
	FromAddress     *string `json:"from_address"`
	ReplyTo         *string `json:"reply_to"`
}

// CreateBroadcastRequest is the request for [Client.CreateBroadcast].
// SegmentID, From and Subject are required. Set HTML and Text, or TemplateID
// to send an Email API template.
type CreateBroadcastRequest struct {
	Name        *string  `json:"name,omitempty"`
	SegmentID   string   `json:"segment_id"`
	TopicID     *string  `json:"topic_id,omitempty"`
	From        string   `json:"from"`
	ReplyTo     []string `json:"reply_to,omitempty"`
	Subject     string   `json:"subject"`
	PreviewText *string  `json:"preview_text,omitempty"`
	HTML        *string  `json:"html,omitempty"`
	Text        *string  `json:"text,omitempty"`
	TemplateID  *string  `json:"template_id,omitempty"`
}

// UpdateBroadcastRequest is the request for [Client.UpdateBroadcast]. Only
// the fields set are sent; [Null] clears a nullable field. To switch a
// template-based draft to inline content, set TemplateID to [Null] and HTML
// to the new body. A null BrandID goes back to the default brand.
type UpdateBroadcastRequest struct {
	Name        Nullable[string] `json:"name,omitempty"`
	SegmentID   *string          `json:"segment_id,omitempty"`
	TopicID     Nullable[string] `json:"topic_id,omitempty"`
	From        *string          `json:"from,omitempty"`
	ReplyTo     []string         `json:"reply_to,omitempty"`
	Subject     *string          `json:"subject,omitempty"`
	PreviewText Nullable[string] `json:"preview_text,omitempty"`
	HTML        Nullable[string] `json:"html,omitempty"`
	Text        Nullable[string] `json:"text,omitempty"`
	TemplateID  Nullable[string] `json:"template_id,omitempty"`
	BrandID     Nullable[string] `json:"brand_id,omitempty"`
}

// ListBroadcastsParams are the optional query parameters for
// [Client.ListBroadcasts].
type ListBroadcastsParams struct {
	ListParams
	Status string
}

// NamedRef is an id and name pair.
type NamedRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// BroadcastAudience is the result of [Client.GetBroadcastAudience].
type BroadcastAudience struct {
	Object          string                     `json:"object"`
	BroadcastID     string                     `json:"broadcast_id"`
	Segment         NamedRef                   `json:"segment"`
	Topic           *NamedRef                  `json:"topic"`
	RecipientsCount int                        `json:"recipients_count"`
	Excluded        BroadcastAudienceExclusion `json:"excluded"`
	ComputedAt      time.Time                  `json:"computed_at"`
}

// BroadcastAudienceExclusion counts the segment members a send would skip.
type BroadcastAudienceExclusion struct {
	Unsubscribed  int  `json:"unsubscribed"`
	TopicOptedOut int  `json:"topic_opted_out"`
	Suppressed    *int `json:"suppressed"`
}

// PreviewBroadcastRequest is the request for [Client.PreviewBroadcast].
type PreviewBroadcastRequest struct {
	ContactID  string         `json:"contact_id,omitempty"`
	TestValues map[string]any `json:"test_values,omitempty"`
}

// RenderedEmail is a broadcast rendered for one contact.
type RenderedEmail struct {
	Object      string  `json:"object"`
	Subject     string  `json:"subject"`
	PreviewText *string `json:"preview_text"`
	HTML        string  `json:"html"`
	Text        *string `json:"text"`
}

// TestBroadcastRequest is the request for [Client.SendTestBroadcast].
type TestBroadcastRequest struct {
	To         []string       `json:"to"`
	TestValues map[string]any `json:"test_values,omitempty"`
}

// TestBroadcastResult is the result of [Client.SendTestBroadcast].
type TestBroadcastResult struct {
	Object string                  `json:"object"`
	Data   []TestBroadcastDelivery `json:"data"`
}

// TestBroadcastDelivery is the outcome of a test send to one address.
type TestBroadcastDelivery struct {
	To        string  `json:"to"`
	Status    string  `json:"status"`
	MessageID *string `json:"message_id"`
	Reason    *string `json:"reason"`
}

// SendBroadcastRequest is the request for [Client.SendBroadcast].
// ScheduledAt is an RFC 3339 time or "in <n> minutes|hours|days"; leave it
// empty to send now.
type SendBroadcastRequest struct {
	ScheduledAt             string `json:"scheduled_at,omitempty"`
	ExpectedRecipientsCount *int   `json:"expected_recipients_count,omitempty"`
}

// BroadcastStatus is the result of [Client.SendBroadcast] and
// [Client.CancelBroadcast].
type BroadcastStatus struct {
	Object      string     `json:"object"`
	ID          string     `json:"id"`
	Status      string     `json:"status"`
	ScheduledAt *time.Time `json:"scheduled_at"`
}

// BroadcastRecipient is one recipient of a broadcast.
type BroadcastRecipient struct {
	ID              string               `json:"id"`
	ContactID       *string              `json:"contact_id"`
	Email           string               `json:"email"`
	Count           int                  `json:"count"`
	BounceType      *string              `json:"bounce_type"`
	ClickedLinks    []RecipientLinkClick `json:"clicked_links"`
	FirstOccurredAt *time.Time           `json:"first_occurred_at"`
}

// RecipientLinkClick counts one recipient's clicks on a link.
type RecipientLinkClick struct {
	URL    string `json:"url"`
	Clicks int    `json:"clicks"`
}

// ListBroadcastRecipientsParams are the optional query parameters for
// [Client.ListBroadcastRecipients].
type ListBroadcastRecipientsParams struct {
	ListParams
	Email      string
	BounceType string
	URL        string
}

// ClickedLink counts the clicks on one link in a broadcast.
type ClickedLink struct {
	ID           string `json:"id"`
	URL          string `json:"url"`
	Clicks       int    `json:"clicks"`
	UniqueClicks int    `json:"unique_clicks"`
}

// MetricsParams are the query parameters shared by broadcast and automation
// metrics. StartDate and EndDate are YYYY-MM-DD or RFC 3339.
type MetricsParams struct {
	StartDate   string
	EndDate     string
	Timezone    string
	Granularity string
	Metrics     []string
	Dimensions  []string
}

// BroadcastMetricsParams are the optional query parameters for
// [Client.GetBroadcastMetrics].
type BroadcastMetricsParams struct {
	MetricsParams
	BroadcastIDs []string
	Domains      []string
}

// Metrics is a broadcast or automation metrics report.
type Metrics struct {
	Object      string             `json:"object"`
	StartDate   time.Time          `json:"start_date"`
	EndDate     time.Time          `json:"end_date"`
	Granularity string             `json:"granularity"`
	Metrics     []string           `json:"metrics"`
	Dimensions  []string           `json:"dimensions"`
	Totals      map[string]float64 `json:"totals"`
	Data        []map[string]any   `json:"data"`
}

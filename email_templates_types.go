package paubox

import "time"

// EmailTemplateSummary is a versioned Email API template as returned in
// lists. These are distinct from the Handlebars dynamic templates of
// [Client.ListTemplates].
type EmailTemplateSummary struct {
	Object                 string     `json:"object"`
	ID                     string     `json:"id"`
	Name                   string     `json:"name"`
	Alias                  *string    `json:"alias"`
	Status                 string     `json:"status"`
	HasUnpublishedChanges  bool       `json:"has_unpublished_changes"`
	CurrentVersion         *int       `json:"current_version"`
	PublishedAt            *time.Time `json:"published_at"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	CurrentVersionID       *string    `json:"current_version_id"`
	HasUnpublishedVersions bool       `json:"has_unpublished_versions"`
	FolderID               *string    `json:"folder_id"`
}

// EmailTemplate is a single versioned Email API template with its content.
type EmailTemplate struct {
	EmailTemplateSummary
	Subject     *string            `json:"subject"`
	From        *string            `json:"from"`
	ReplyTo     *string            `json:"reply_to"`
	HTML        string             `json:"html"`
	Text        *string            `json:"text"`
	PreviewText *string            `json:"preview_text"`
	EditorJSON  any                `json:"editor_json"`
	Variables   []TemplateVariable `json:"variables"`
}

// TemplateVariable declares a template variable. Type is "string" or
// "number".
type TemplateVariable struct {
	Key           string `json:"key"`
	Type          string `json:"type,omitempty"`
	FallbackValue any    `json:"fallback_value,omitempty"`
}

// CreateEmailTemplateRequest is the request for
// [Client.CreateEmailTemplate]. Name and HTML are required.
type CreateEmailTemplateRequest struct {
	Name        string             `json:"name"`
	Alias       *string            `json:"alias,omitempty"`
	Subject     *string            `json:"subject,omitempty"`
	From        *string            `json:"from,omitempty"`
	ReplyTo     *string            `json:"reply_to,omitempty"`
	HTML        string             `json:"html"`
	Text        *string            `json:"text,omitempty"`
	PreviewText *string            `json:"preview_text,omitempty"`
	EditorJSON  any                `json:"editor_json,omitempty"`
	Variables   []TemplateVariable `json:"variables,omitempty"`
	FolderID    *string            `json:"folder_id,omitempty"`
}

// UpdateEmailTemplateRequest is the request for
// [Client.UpdateEmailTemplate]. Only the fields set are sent; [Null] clears
// a nullable field, e.g. FolderID to take the template out of its folder.
type UpdateEmailTemplateRequest struct {
	Name        *string            `json:"name,omitempty"`
	Alias       Nullable[string]   `json:"alias,omitempty"`
	Subject     Nullable[string]   `json:"subject,omitempty"`
	From        Nullable[string]   `json:"from,omitempty"`
	ReplyTo     Nullable[string]   `json:"reply_to,omitempty"`
	HTML        *string            `json:"html,omitempty"`
	Text        Nullable[string]   `json:"text,omitempty"`
	PreviewText Nullable[string]   `json:"preview_text,omitempty"`
	EditorJSON  Nullable[any]      `json:"editor_json,omitempty"`
	Variables   []TemplateVariable `json:"variables,omitempty"`
	FolderID    Nullable[string]   `json:"folder_id,omitempty"`
}

// ListEmailTemplatesParams are the optional query parameters for
// [Client.ListEmailTemplates].
type ListEmailTemplatesParams struct {
	ListParams
	FolderID string
}

// RenderEmailTemplateRequest is the request for
// [Client.RenderEmailTemplate]. Version is "published" or "draft".
type RenderEmailTemplateRequest struct {
	Variables map[string]any `json:"variables,omitempty"`
	Version   string         `json:"version,omitempty"`
}

// RenderedEmailTemplate is the result of [Client.RenderEmailTemplate].
type RenderedEmailTemplate struct {
	Object  string  `json:"object"`
	Subject *string `json:"subject"`
	From    *string `json:"from"`
	ReplyTo *string `json:"reply_to"`
	HTML    string  `json:"html"`
	Text    string  `json:"text"`
}

// EmailTemplateVersionSummary is a template version as returned in lists.
type EmailTemplateVersionSummary struct {
	Object    string    `json:"object"`
	ID        string    `json:"id"`
	Version   int       `json:"version"`
	Subject   *string   `json:"subject"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
}

// EmailTemplateVersion is a single template version with its content.
type EmailTemplateVersion struct {
	EmailTemplateVersionSummary
	From        *string            `json:"from"`
	ReplyTo     *string            `json:"reply_to"`
	HTML        string             `json:"html"`
	Text        *string            `json:"text"`
	PreviewText *string            `json:"preview_text"`
	EditorJSON  any                `json:"editor_json"`
	Variables   []TemplateVariable `json:"variables"`
}

// TemplateFolder groups templates.
type TemplateFolder struct {
	Object    string    `json:"object"`
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TemplateFolderRequest is the request for [Client.CreateTemplateFolder] and
// [Client.UpdateTemplateFolder].
type TemplateFolderRequest struct {
	Name string `json:"name"`
}

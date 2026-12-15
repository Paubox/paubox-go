package paubox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ListEmailTemplates returns a page of versioned templates.
//
// API: GET /templates
func (c *Client) ListEmailTemplates(ctx context.Context, params *ListEmailTemplatesParams) (*List[EmailTemplateSummary], error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQuery(q, "folder_id", params.FolderID)
	}
	return callJSON[List[EmailTemplateSummary]](ctx, c, http.MethodGet, withQuery("/templates", q), nil)
}

// CreateEmailTemplate creates a draft template.
//
// API: POST /templates
func (c *Client) CreateEmailTemplate(ctx context.Context, req *CreateEmailTemplateRequest) (*EmailTemplate, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateEmailTemplate: request must not be nil")
	}
	if req.Name == "" {
		return nil, fmt.Errorf("paubox: CreateEmailTemplate: Name must not be empty")
	}
	return callJSON[EmailTemplate](ctx, c, http.MethodPost, "/templates", req)
}

// GetEmailTemplate returns a template. template is its id or alias.
//
// API: GET /templates/{template}
func (c *Client) GetEmailTemplate(ctx context.Context, template string) (*EmailTemplate, error) {
	p, err := pathSegment("GetEmailTemplate", "template", template)
	if err != nil {
		return nil, err
	}
	return callJSON[EmailTemplate](ctx, c, http.MethodGet, "/templates/"+p, nil)
}

// UpdateEmailTemplate updates a template's draft. template is its id or
// alias.
//
// API: PATCH /templates/{template}
func (c *Client) UpdateEmailTemplate(ctx context.Context, template string, req *UpdateEmailTemplateRequest) (*EmailTemplate, error) {
	p, err := pathSegment("UpdateEmailTemplate", "template", template)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateEmailTemplate: request must not be nil")
	}
	return callJSON[EmailTemplate](ctx, c, http.MethodPatch, "/templates/"+p, req)
}

// DeleteEmailTemplate deletes a template. template is its id or alias.
//
// API: DELETE /templates/{template}
func (c *Client) DeleteEmailTemplate(ctx context.Context, template string) (*DeletedObject, error) {
	p, err := pathSegment("DeleteEmailTemplate", "template", template)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/templates/"+p, nil)
}

// PublishEmailTemplate publishes a template's draft as a new version.
//
// API: POST /templates/{template}/publish
func (c *Client) PublishEmailTemplate(ctx context.Context, template string) (*EmailTemplate, error) {
	p, err := pathSegment("PublishEmailTemplate", "template", template)
	if err != nil {
		return nil, err
	}
	return callJSON[EmailTemplate](ctx, c, http.MethodPost, "/templates/"+p+"/publish", nil)
}

// DuplicateEmailTemplate copies a template into a new draft.
//
// API: POST /templates/{template}/duplicate
func (c *Client) DuplicateEmailTemplate(ctx context.Context, template string) (*EmailTemplate, error) {
	p, err := pathSegment("DuplicateEmailTemplate", "template", template)
	if err != nil {
		return nil, err
	}
	return callJSON[EmailTemplate](ctx, c, http.MethodPost, "/templates/"+p+"/duplicate", nil)
}

// RenderEmailTemplate renders a template with the given variables. req may
// be nil.
//
// API: POST /templates/{template}/render
func (c *Client) RenderEmailTemplate(ctx context.Context, template string, req *RenderEmailTemplateRequest) (*RenderedEmailTemplate, error) {
	p, err := pathSegment("RenderEmailTemplate", "template", template)
	if err != nil {
		return nil, err
	}
	body := any(map[string]any{})
	if req != nil {
		body = req
	}
	return callJSON[RenderedEmailTemplate](ctx, c, http.MethodPost, "/templates/"+p+"/render", body)
}

// RevertEmailTemplate replaces a template's draft with an earlier version.
//
// API: POST /templates/{template}/revert
func (c *Client) RevertEmailTemplate(ctx context.Context, template, versionID string) (*EmailTemplate, error) {
	p, err := pathSegment("RevertEmailTemplate", "template", template)
	if err != nil {
		return nil, err
	}
	if versionID == "" {
		return nil, fmt.Errorf("paubox: RevertEmailTemplate: versionID must not be empty")
	}
	return callJSON[EmailTemplate](ctx, c, http.MethodPost, "/templates/"+p+"/revert", map[string]string{"version_id": versionID})
}

// ListEmailTemplateVersions returns a page of a template's versions.
//
// API: GET /templates/{template}/versions
func (c *Client) ListEmailTemplateVersions(ctx context.Context, template string, params *ListParams) (*List[EmailTemplateVersionSummary], error) {
	p, err := pathSegment("ListEmailTemplateVersions", "template", template)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	params.apply(q)
	return callJSON[List[EmailTemplateVersionSummary]](ctx, c, http.MethodGet, withQuery("/templates/"+p+"/versions", q), nil)
}

// GetEmailTemplateVersion returns one version of a template.
//
// API: GET /templates/{template}/versions/{version_id}
func (c *Client) GetEmailTemplateVersion(ctx context.Context, template, versionID string) (*EmailTemplateVersion, error) {
	p, err := pathSegment("GetEmailTemplateVersion", "template", template)
	if err != nil {
		return nil, err
	}
	v, err := pathSegment("GetEmailTemplateVersion", "versionID", versionID)
	if err != nil {
		return nil, err
	}
	return callJSON[EmailTemplateVersion](ctx, c, http.MethodGet, "/templates/"+p+"/versions/"+v, nil)
}

// ListTemplateFolders returns a page of template folders.
//
// API: GET /template-folders
func (c *Client) ListTemplateFolders(ctx context.Context, params *ListParams) (*List[TemplateFolder], error) {
	q := url.Values{}
	params.apply(q)
	return callJSON[List[TemplateFolder]](ctx, c, http.MethodGet, withQuery("/template-folders", q), nil)
}

// CreateTemplateFolder creates a template folder.
//
// API: POST /template-folders
func (c *Client) CreateTemplateFolder(ctx context.Context, req *TemplateFolderRequest) (*TemplateFolder, error) {
	if req == nil || req.Name == "" {
		return nil, fmt.Errorf("paubox: CreateTemplateFolder: Name must not be empty")
	}
	return callJSON[TemplateFolder](ctx, c, http.MethodPost, "/template-folders", req)
}

// GetTemplateFolder returns a template folder.
//
// API: GET /template-folders/{id}
func (c *Client) GetTemplateFolder(ctx context.Context, id string) (*TemplateFolder, error) {
	p, err := pathSegment("GetTemplateFolder", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[TemplateFolder](ctx, c, http.MethodGet, "/template-folders/"+p, nil)
}

// UpdateTemplateFolder renames a template folder.
//
// API: PATCH /template-folders/{id}
func (c *Client) UpdateTemplateFolder(ctx context.Context, id string, req *TemplateFolderRequest) (*TemplateFolder, error) {
	p, err := pathSegment("UpdateTemplateFolder", "id", id)
	if err != nil {
		return nil, err
	}
	if req == nil || req.Name == "" {
		return nil, fmt.Errorf("paubox: UpdateTemplateFolder: Name must not be empty")
	}
	return callJSON[TemplateFolder](ctx, c, http.MethodPatch, "/template-folders/"+p, req)
}

// DeleteTemplateFolder deletes a template folder.
//
// API: DELETE /template-folders/{id}
func (c *Client) DeleteTemplateFolder(ctx context.Context, id string) (*DeletedObject, error) {
	p, err := pathSegment("DeleteTemplateFolder", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/template-folders/"+p, nil)
}

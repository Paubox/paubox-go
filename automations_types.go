package paubox

import "time"

// AutomationSummary is an automation as returned in lists.
type AutomationSummary struct {
	Object    string    `json:"object"`
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Automation is a single automation with its step graph.
type Automation struct {
	AutomationSummary
	Version     int                    `json:"version"`
	Steps       []AutomationStep       `json:"steps"`
	Connections []AutomationConnection `json:"connections"`
}

// AutomationStep is one keyed step in an automation graph. Type is
// "trigger", "condition", "delay", "wait_for_event", "send_email",
// "add_to_segment", "contact_update" or "contact_delete"; Config holds that
// type's settings (an empty map for "contact_delete").
type AutomationStep struct {
	Key    string         `json:"key"`
	Type   string         `json:"type"`
	Config map[string]any `json:"config"`
}

// AutomationConnection joins two steps. Type is "default", "condition_met",
// "condition_not_met", "event_received" or "timeout".
type AutomationConnection struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type,omitempty"`
}

// CreateAutomationRequest is the request for [Client.CreateAutomation].
// Automations are always created disabled.
type CreateAutomationRequest struct {
	Name        string                 `json:"name"`
	Steps       []AutomationStep       `json:"steps,omitempty"`
	Connections []AutomationConnection `json:"connections,omitempty"`
}

// UpdateAutomationRequest is the request for [Client.UpdateAutomation].
// Status is "enabled" or "disabled"; the graph can only change while the
// automation is disabled.
type UpdateAutomationRequest struct {
	Name        *string                `json:"name,omitempty"`
	Status      *string                `json:"status,omitempty"`
	Steps       []AutomationStep       `json:"steps,omitempty"`
	Connections []AutomationConnection `json:"connections,omitempty"`
}

// ListAutomationsParams are the optional query parameters for
// [Client.ListAutomations].
type ListAutomationsParams struct {
	ListParams
	Status string
}

// AutomationMetricsParams are the optional query parameters for
// [Client.GetAutomationMetrics].
type AutomationMetricsParams struct {
	MetricsParams
	AutomationIDs []string
}

// StopAutomationRequest is the request for [Client.StopAutomation].
// CancelRuns cancels open runs instead of letting them finish.
type StopAutomationRequest struct {
	CancelRuns bool `json:"cancel_runs,omitempty"`
}

// AutomationStatus is the result of [Client.StopAutomation].
type AutomationStatus struct {
	Object string `json:"object"`
	ID     string `json:"id"`
	Status string `json:"status"`
}

// AutomationRunSummary is one contact's run through an automation.
type AutomationRunSummary struct {
	Object            string     `json:"object"`
	ID                string     `json:"id"`
	Status            string     `json:"status"`
	ContactID         *string    `json:"contact_id"`
	AutomationVersion int        `json:"automation_version"`
	StartedAt         *time.Time `json:"started_at"`
	CompletedAt       *time.Time `json:"completed_at"`
	CreatedAt         time.Time  `json:"created_at"`
}

// AutomationRun is a single run with its steps.
type AutomationRun struct {
	AutomationRunSummary
	Steps []AutomationRunStep `json:"steps"`
}

// AutomationRunStep is the state of one step in a run.
type AutomationRunStep struct {
	Key         string         `json:"key"`
	Type        string         `json:"type"`
	Status      string         `json:"status"`
	StartedAt   *time.Time     `json:"started_at"`
	CompletedAt *time.Time     `json:"completed_at"`
	Output      map[string]any `json:"output"`
	Error       *string        `json:"error"`
	CreatedAt   time.Time      `json:"created_at"`
}

// ListAutomationRunsParams are the optional query parameters for
// [Client.ListAutomationRuns].
type ListAutomationRunsParams struct {
	ListParams
	Status    []string
	ContactID string
}

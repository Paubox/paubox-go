package paubox

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const resourceStubBody = `{"object":"list","id":"id1","has_more":true,"data":[]}`

type resourceCase struct {
	name   string
	call   func(ctx context.Context, c *Client) error
	method string
	uri    string
	body   string
}

func ignore[T any](_ T, err error) error { return err }

func resourceCases() []resourceCase {
	page := &ListParams{Limit: Ptr(5), After: "a1"}
	return []resourceCase{
		{"ListContacts", func(ctx context.Context, c *Client) error {
			return ignore(c.ListContacts(ctx, &ListContactsParams{
				ListParams: ListParams{Limit: Ptr(100), Before: "b1"},
				SegmentID:  "s1", Search: "jane", Deleted: Ptr(true), Status: []string{"subscribed", "deleted"},
			}))
		}, "GET", "/contacts?before=b1&deleted=true&limit=100&search=jane&segment_id=s1&status=subscribed%2Cdeleted", ""},
		{"CreateContact", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateContact(ctx, &CreateContactRequest{
				Email: "jane@example.com", FirstName: Ptr("Jane"),
				Properties: map[string]any{"plan": "pro"},
				Segments:   []SegmentRef{{ID: "s1"}},
				Topics:     []TopicSubscription{{ID: "t1", Subscription: "opt_in"}},
			}))
		}, "POST", "/contacts", `{"email":"jane@example.com","first_name":"Jane","properties":{"plan":"pro"},"segments":[{"id":"s1"}],"topics":[{"id":"t1","subscription":"opt_in"}]}`},
		{"GetContact", func(ctx context.Context, c *Client) error {
			return ignore(c.GetContact(ctx, "jane@example.com"))
		}, "GET", "/contacts/jane@example.com", ""},
		{"UpdateContact", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateContact(ctx, "c1", &UpdateContactRequest{FirstName: Value("Jane"), LastName: Null[string](), Unsubscribed: Ptr(false), Properties: map[string]any{"plan": nil}}))
		}, "PATCH", "/contacts/c1", `{"first_name":"Jane","last_name":null,"unsubscribed":false,"properties":{"plan":null}}`},
		{"DeleteContact", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteContact(ctx, "c1"))
		}, "DELETE", "/contacts/c1", ""},
		{"RestoreContact", func(ctx context.Context, c *Client) error {
			return ignore(c.RestoreContact(ctx, "c1"))
		}, "POST", "/contacts/c1/restore", ""},
		{"ListContactSegments", func(ctx context.Context, c *Client) error {
			return ignore(c.ListContactSegments(ctx, "c1", page))
		}, "GET", "/contacts/c1/segments?after=a1&limit=5", ""},
		{"AddContactToSegment", func(ctx context.Context, c *Client) error {
			return ignore(c.AddContactToSegment(ctx, "c1", "s1"))
		}, "POST", "/contacts/c1/segments/s1", ""},
		{"RemoveContactFromSegment", func(ctx context.Context, c *Client) error {
			return ignore(c.RemoveContactFromSegment(ctx, "c1", "s1"))
		}, "DELETE", "/contacts/c1/segments/s1", ""},
		{"ListContactTopics", func(ctx context.Context, c *Client) error {
			return ignore(c.ListContactTopics(ctx, "c1", nil))
		}, "GET", "/contacts/c1/topics", ""},
		{"UpdateContactTopics", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateContactTopics(ctx, "c1", &UpdateContactTopicsRequest{Topics: []TopicSubscription{{ID: "t1", Subscription: "opt_out"}}}))
		}, "PATCH", "/contacts/c1/topics", `{"topics":[{"id":"t1","subscription":"opt_out"}]}`},
		{"ListContactActivity", func(ctx context.Context, c *Client) error {
			return ignore(c.ListContactActivity(ctx, "c1", &ListContactActivityParams{Type: "email.opened"}))
		}, "GET", "/contacts/c1/activity?type=email.opened", ""},
		{"GetContactEngagement", func(ctx context.Context, c *Client) error {
			return ignore(c.GetContactEngagement(ctx, "c1"))
		}, "GET", "/contacts/c1/engagement", ""},
		{"ListContactConsentHistory", func(ctx context.Context, c *Client) error {
			return ignore(c.ListContactConsentHistory(ctx, "c1", page))
		}, "GET", "/contacts/c1/consent-history?after=a1&limit=5", ""},

		{"ListContactProperties", func(ctx context.Context, c *Client) error {
			return ignore(c.ListContactProperties(ctx, page))
		}, "GET", "/contact-properties?after=a1&limit=5", ""},
		{"CreateContactProperty", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateContactProperty(ctx, &CreateContactPropertyRequest{Key: "plan", Type: "string", FallbackValue: "free"}))
		}, "POST", "/contact-properties", `{"key":"plan","type":"string","fallback_value":"free"}`},
		{"GetContactProperty", func(ctx context.Context, c *Client) error {
			return ignore(c.GetContactProperty(ctx, "p1"))
		}, "GET", "/contact-properties/p1", ""},
		{"UpdateContactProperty", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateContactProperty(ctx, "p1", &UpdateContactPropertyRequest{Label: Value("Plan"), FallbackValue: Null[any]()}))
		}, "PATCH", "/contact-properties/p1", `{"label":"Plan","fallback_value":null}`},
		{"DeleteContactProperty", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteContactProperty(ctx, "p1"))
		}, "DELETE", "/contact-properties/p1", ""},

		{"ListContactImports", func(ctx context.Context, c *Client) error {
			return ignore(c.ListContactImports(ctx, &ListContactImportsParams{Status: "completed"}))
		}, "GET", "/contacts/imports?status=completed", ""},
		{"CreateContactImport", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateContactImport(ctx, &CreateContactImportRequest{FileName: "contacts.csv", ContentType: "text/csv", SizeBytes: 48213}))
		}, "POST", "/contacts/imports", `{"file_name":"contacts.csv","content_type":"text/csv","size_bytes":48213}`},
		{"GetContactImport", func(ctx context.Context, c *Client) error {
			return ignore(c.GetContactImport(ctx, "i1"))
		}, "GET", "/contacts/imports/i1", ""},
		{"PreviewContactImport", func(ctx context.Context, c *Client) error {
			return ignore(c.PreviewContactImport(ctx, "i1"))
		}, "GET", "/contacts/imports/i1/preview", ""},
		{"StartContactImport", func(ctx context.Context, c *Client) error {
			return ignore(c.StartContactImport(ctx, "i1", &StartContactImportRequest{
				ColumnMap:  ColumnMap{Email: "Email", Properties: map[string]ColumnMapProperty{"plan": {Column: "Plan"}}},
				OnConflict: "upsert",
			}))
		}, "POST", "/contacts/imports/i1/start", `{"column_map":{"email":"Email","properties":{"plan":{"column":"Plan"}}},"on_conflict":"upsert"}`},

		{"ListSegments", func(ctx context.Context, c *Client) error {
			return ignore(c.ListSegments(ctx, &ListSegmentsParams{Type: "dynamic"}))
		}, "GET", "/segments?type=dynamic", ""},
		{"CreateSegment", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateSegment(ctx, &CreateSegmentRequest{Name: "Pro", Filter: &Filter{Type: "and", Rules: []Filter{
				{Type: "rule", Field: "contact.properties.plan", Operator: "eq", Value: "pro"},
				{Type: "rule", Field: "contact.unsubscribed", Operator: "eq", Value: false},
			}}}))
		}, "POST", "/segments", `{"name":"Pro","filter":{"type":"and","rules":[{"type":"rule","field":"contact.properties.plan","operator":"eq","value":"pro"},{"type":"rule","field":"contact.unsubscribed","operator":"eq","value":false}]}}`},
		{"PreviewSegment", func(ctx context.Context, c *Client) error {
			return ignore(c.PreviewSegment(ctx, &PreviewSegmentRequest{Filter: Filter{Type: "rule", Field: "contact.email", Operator: "ends_with", Value: "@example.com"}}))
		}, "POST", "/segments/preview", `{"filter":{"type":"rule","field":"contact.email","operator":"ends_with","value":"@example.com"}}`},
		{"GetSegmentMetrics", func(ctx context.Context, c *Client) error {
			return ignore(c.GetSegmentMetrics(ctx, &SegmentMetricsParams{Metrics: []string{"subscribers"}, Dimensions: []string{"segment"}, SegmentIDs: []string{"s1", "s2"}}))
		}, "GET", "/segments/metrics?dimensions=segment&metrics=subscribers&segment_id=s1%2Cs2", ""},
		{"GetSegment", func(ctx context.Context, c *Client) error {
			return ignore(c.GetSegment(ctx, "s1"))
		}, "GET", "/segments/s1", ""},
		{"UpdateSegment", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateSegment(ctx, "s1", &UpdateSegmentRequest{Name: Ptr("Renamed")}))
		}, "PATCH", "/segments/s1", `{"name":"Renamed"}`},
		{"DeleteSegment", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteSegment(ctx, "s1"))
		}, "DELETE", "/segments/s1", ""},
		{"ListSegmentContacts", func(ctx context.Context, c *Client) error {
			return ignore(c.ListSegmentContacts(ctx, "s1", page))
		}, "GET", "/segments/s1/contacts?after=a1&limit=5", ""},
		{"LinkFormToSegment", func(ctx context.Context, c *Client) error {
			return ignore(c.LinkFormToSegment(ctx, "s1", "f1"))
		}, "POST", "/segments/s1/forms", `{"form_id":"f1"}`},
		{"UnlinkFormFromSegment", func(ctx context.Context, c *Client) error {
			return ignore(c.UnlinkFormFromSegment(ctx, "s1", "f1"))
		}, "DELETE", "/segments/s1/forms/f1", ""},

		{"ListTopics", func(ctx context.Context, c *Client) error {
			return ignore(c.ListTopics(ctx, nil))
		}, "GET", "/topics", ""},
		{"CreateTopic", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateTopic(ctx, &CreateTopicRequest{Name: "News", DefaultSubscription: "opt_in", Visibility: "public"}))
		}, "POST", "/topics", `{"name":"News","default_subscription":"opt_in","visibility":"public"}`},
		{"GetTopic", func(ctx context.Context, c *Client) error {
			return ignore(c.GetTopic(ctx, "t1"))
		}, "GET", "/topics/t1", ""},
		{"UpdateTopic", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateTopic(ctx, "t1", &UpdateTopicRequest{Description: Null[string](), Visibility: Ptr("private")}))
		}, "PATCH", "/topics/t1", `{"description":null,"visibility":"private"}`},
		{"DeleteTopic", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteTopic(ctx, "t1"))
		}, "DELETE", "/topics/t1", ""},

		{"ListEvents", func(ctx context.Context, c *Client) error {
			return ignore(c.ListEvents(ctx, &ListEventsParams{System: Ptr(false), Search: "plan"}))
		}, "GET", "/events?search=plan&system=false", ""},
		{"CreateEvent", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateEvent(ctx, &CreateEventRequest{Name: "plan_upgraded", Schema: map[string]string{"seats": "number"}}))
		}, "POST", "/events", `{"name":"plan_upgraded","schema":{"seats":"number"}}`},
		{"SendEvent", func(ctx context.Context, c *Client) error {
			return ignore(c.SendEvent(ctx, &SendEventRequest{Event: "plan_upgraded", Email: "jane@example.com", Payload: map[string]any{"seats": 5}, CreateContact: true}))
		}, "POST", "/events/send", `{"event":"plan_upgraded","email":"jane@example.com","payload":{"seats":5},"create_contact":true}`},
		{"GetEvent", func(ctx context.Context, c *Client) error {
			return ignore(c.GetEvent(ctx, "plan_upgraded"))
		}, "GET", "/events/plan_upgraded", ""},
		{"UpdateEvent", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateEvent(ctx, "e1", &UpdateEventRequest{Schema: map[string]string{"plan": "string"}}))
		}, "PATCH", "/events/e1", `{"schema":{"plan":"string"}}`},
		{"DeleteEvent", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteEvent(ctx, "e1"))
		}, "DELETE", "/events/e1", ""},

		{"ListBroadcasts", func(ctx context.Context, c *Client) error {
			return ignore(c.ListBroadcasts(ctx, &ListBroadcastsParams{Status: "sent"}))
		}, "GET", "/broadcasts?status=sent", ""},
		{"CreateBroadcast", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateBroadcast(ctx, &CreateBroadcastRequest{SegmentID: "s1", From: "news@example.com", Subject: "Hi", HTML: Ptr("<p>Hi</p>")}))
		}, "POST", "/broadcasts", `{"segment_id":"s1","from":"news@example.com","subject":"Hi","html":"<p>Hi</p>"}`},
		{"GetBroadcastMetrics", func(ctx context.Context, c *Client) error {
			return ignore(c.GetBroadcastMetrics(ctx, &BroadcastMetricsParams{
				MetricsParams: MetricsParams{StartDate: "2026-12-01", Granularity: "daily", Metrics: []string{"opened", "clicked"}},
				BroadcastIDs:  []string{"b1"},
			}))
		}, "GET", "/broadcasts/metrics?broadcast_id=b1&granularity=daily&metrics=opened%2Cclicked&start_date=2026-12-01", ""},
		{"GetBroadcast", func(ctx context.Context, c *Client) error {
			return ignore(c.GetBroadcast(ctx, "b1"))
		}, "GET", "/broadcasts/b1", ""},
		{"UpdateBroadcast", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateBroadcast(ctx, "b1", &UpdateBroadcastRequest{Subject: Ptr("New subject")}))
		}, "PATCH", "/broadcasts/b1", `{"subject":"New subject"}`},
		{"DeleteBroadcast", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteBroadcast(ctx, "b1"))
		}, "DELETE", "/broadcasts/b1", ""},
		{"DuplicateBroadcast", func(ctx context.Context, c *Client) error {
			return ignore(c.DuplicateBroadcast(ctx, "b1"))
		}, "POST", "/broadcasts/b1/duplicate", ""},
		{"GetBroadcastAudience", func(ctx context.Context, c *Client) error {
			return ignore(c.GetBroadcastAudience(ctx, "b1"))
		}, "GET", "/broadcasts/b1/audience", ""},
		{"PreviewBroadcast", func(ctx context.Context, c *Client) error {
			return ignore(c.PreviewBroadcast(ctx, "b1", &PreviewBroadcastRequest{ContactID: "c1"}))
		}, "POST", "/broadcasts/b1/preview", `{"contact_id":"c1"}`},
		{"SendTestBroadcast", func(ctx context.Context, c *Client) error {
			return ignore(c.SendTestBroadcast(ctx, "b1", &TestBroadcastRequest{To: []string{"qa@example.com"}}))
		}, "POST", "/broadcasts/b1/test", `{"to":["qa@example.com"]}`},
		{"SendBroadcast", func(ctx context.Context, c *Client) error {
			return ignore(c.SendBroadcast(ctx, "b1", &SendBroadcastRequest{ScheduledAt: "in 2 hours", ExpectedRecipientsCount: Ptr(1200)}))
		}, "POST", "/broadcasts/b1/send", `{"scheduled_at":"in 2 hours","expected_recipients_count":1200}`},
		{"SendBroadcastNow", func(ctx context.Context, c *Client) error {
			return ignore(c.SendBroadcast(ctx, "b1", nil))
		}, "POST", "/broadcasts/b1/send", ""},
		{"CancelBroadcast", func(ctx context.Context, c *Client) error {
			return ignore(c.CancelBroadcast(ctx, "b1"))
		}, "POST", "/broadcasts/b1/cancel", ""},
		{"ListBroadcastRecipients", func(ctx context.Context, c *Client) error {
			return ignore(c.ListBroadcastRecipients(ctx, "b1", "bounced", &ListBroadcastRecipientsParams{BounceType: "permanent"}))
		}, "GET", "/broadcasts/b1/recipients?bounce_type=permanent&type=bounced", ""},
		{"ListBroadcastClickedLinks", func(ctx context.Context, c *Client) error {
			return ignore(c.ListBroadcastClickedLinks(ctx, "b1", page))
		}, "GET", "/broadcasts/b1/clicked-links?after=a1&limit=5", ""},

		{"ListAutomations", func(ctx context.Context, c *Client) error {
			return ignore(c.ListAutomations(ctx, &ListAutomationsParams{Status: "enabled"}))
		}, "GET", "/automations?status=enabled", ""},
		{"CreateAutomation", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateAutomation(ctx, &CreateAutomationRequest{
				Name: "Follow-up",
				Steps: []AutomationStep{
					{Key: "start", Type: "trigger", Config: map[string]any{"event_name": "plan_upgraded"}},
					{Key: "wait", Type: "delay", Config: map[string]any{"duration": "1 day"}},
				},
				Connections: []AutomationConnection{{From: "start", To: "wait", Type: "default"}},
			}))
		}, "POST", "/automations", `{"name":"Follow-up","steps":[{"key":"start","type":"trigger","config":{"event_name":"plan_upgraded"}},{"key":"wait","type":"delay","config":{"duration":"1 day"}}],"connections":[{"from":"start","to":"wait","type":"default"}]}`},
		{"GetAutomationMetrics", func(ctx context.Context, c *Client) error {
			return ignore(c.GetAutomationMetrics(ctx, &AutomationMetricsParams{
				MetricsParams: MetricsParams{EndDate: "2026-12-15", Timezone: "America/Los_Angeles", Dimensions: []string{"period"}},
				AutomationIDs: []string{"a1", "a2"},
			}))
		}, "GET", "/automations/metrics?automation_id=a1%2Ca2&dimensions=period&end_date=2026-12-15&timezone=America%2FLos_Angeles", ""},
		{"GetAutomation", func(ctx context.Context, c *Client) error {
			return ignore(c.GetAutomation(ctx, "a1"))
		}, "GET", "/automations/a1", ""},
		{"UpdateAutomation", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateAutomation(ctx, "a1", &UpdateAutomationRequest{Status: Ptr("enabled")}))
		}, "PATCH", "/automations/a1", `{"status":"enabled"}`},
		{"DeleteAutomation", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteAutomation(ctx, "a1"))
		}, "DELETE", "/automations/a1", ""},
		{"DuplicateAutomation", func(ctx context.Context, c *Client) error {
			return ignore(c.DuplicateAutomation(ctx, "a1"))
		}, "POST", "/automations/a1/duplicate", ""},
		{"StopAutomation", func(ctx context.Context, c *Client) error {
			return ignore(c.StopAutomation(ctx, "a1", &StopAutomationRequest{CancelRuns: true}))
		}, "POST", "/automations/a1/stop", `{"cancel_runs":true}`},
		{"StopAutomationDefault", func(ctx context.Context, c *Client) error {
			return ignore(c.StopAutomation(ctx, "a1", nil))
		}, "POST", "/automations/a1/stop", ""},
		{"ListAutomationRuns", func(ctx context.Context, c *Client) error {
			return ignore(c.ListAutomationRuns(ctx, "a1", &ListAutomationRunsParams{Status: []string{"running", "failed"}, ContactID: "c1"}))
		}, "GET", "/automations/a1/runs?contact_id=c1&status=running%2Cfailed", ""},
		{"GetAutomationRun", func(ctx context.Context, c *Client) error {
			return ignore(c.GetAutomationRun(ctx, "a1", "r1"))
		}, "GET", "/automations/a1/runs/r1", ""},

		{"ListExports", func(ctx context.Context, c *Client) error {
			return ignore(c.ListExports(ctx, page))
		}, "GET", "/exports?after=a1&limit=5", ""},
		{"CreateExport", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateExport(ctx, &CreateExportRequest{Type: "contacts", SegmentID: "s1", Layout: "classic"}))
		}, "POST", "/exports", `{"type":"contacts","layout":"classic","segment_id":"s1"}`},
		{"GetExport", func(ctx context.Context, c *Client) error {
			return ignore(c.GetExport(ctx, "x1"))
		}, "GET", "/exports/x1", ""},
		{"ListAuditLog", func(ctx context.Context, c *Client) error {
			return ignore(c.ListAuditLog(ctx, &ListAuditLogParams{ListParams: ListParams{Limit: Ptr(50)}, Action: "broadcast.scheduled", StartDate: "2026-10-01"}))
		}, "GET", "/audit-log?action=broadcast.scheduled&limit=50&start_date=2026-10-01", ""},
		{"GetSettings", func(ctx context.Context, c *Client) error {
			return ignore(c.GetSettings(ctx))
		}, "GET", "/settings", ""},
		{"UpdateSettings", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateSettings(ctx, &UpdateSettingsRequest{
				Business:        &BusinessUpdate{PhysicalAddress: Value("1 Main St"), CompanyName: Null[string]()},
				UnsubscribePage: &UnsubscribePageUpdate{Title: Null[string](), PrimaryColor: Value("#112233")},
				AutoPause:       &AutoPauseUpdate{Enabled: Ptr(false), BounceRate: Value(2.5), ComplaintRate: Null[float64]()},
			}))
		}, "PATCH", "/settings", `{"business":{"physical_address":"1 Main St","company_name":null},"unsubscribe_page":{"title":null,"primary_color":"#112233"},"auto_pause":{"enabled":false,"bounce_rate":2.5,"complaint_rate":null}}`},

		{"ListEmailTemplates", func(ctx context.Context, c *Client) error {
			return ignore(c.ListEmailTemplates(ctx, &ListEmailTemplatesParams{FolderID: "fo1"}))
		}, "GET", "/templates?folder_id=fo1", ""},
		{"CreateEmailTemplate", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateEmailTemplate(ctx, &CreateEmailTemplateRequest{Name: "Welcome", Alias: Ptr("welcome"), HTML: "<p>Hi</p>"}))
		}, "POST", "/templates", `{"name":"Welcome","alias":"welcome","html":"<p>Hi</p>"}`},
		{"GetEmailTemplate", func(ctx context.Context, c *Client) error {
			return ignore(c.GetEmailTemplate(ctx, "welcome"))
		}, "GET", "/templates/welcome", ""},
		{"UpdateEmailTemplate", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateEmailTemplate(ctx, "welcome", &UpdateEmailTemplateRequest{HTML: Ptr("<p>Hello</p>")}))
		}, "PATCH", "/templates/welcome", `{"html":"<p>Hello</p>"}`},
		{"DeleteEmailTemplate", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteEmailTemplate(ctx, "welcome"))
		}, "DELETE", "/templates/welcome", ""},
		{"PublishEmailTemplate", func(ctx context.Context, c *Client) error {
			return ignore(c.PublishEmailTemplate(ctx, "welcome"))
		}, "POST", "/templates/welcome/publish", ""},
		{"DuplicateEmailTemplate", func(ctx context.Context, c *Client) error {
			return ignore(c.DuplicateEmailTemplate(ctx, "welcome"))
		}, "POST", "/templates/welcome/duplicate", ""},
		{"RenderEmailTemplate", func(ctx context.Context, c *Client) error {
			return ignore(c.RenderEmailTemplate(ctx, "welcome", &RenderEmailTemplateRequest{Variables: map[string]any{"name": "Jane"}, Version: "draft"}))
		}, "POST", "/templates/welcome/render", `{"variables":{"name":"Jane"},"version":"draft"}`},
		{"RenderEmailTemplateDefault", func(ctx context.Context, c *Client) error {
			return ignore(c.RenderEmailTemplate(ctx, "welcome", nil))
		}, "POST", "/templates/welcome/render", `{}`},
		{"RevertEmailTemplate", func(ctx context.Context, c *Client) error {
			return ignore(c.RevertEmailTemplate(ctx, "welcome", "v1"))
		}, "POST", "/templates/welcome/revert", `{"version_id":"v1"}`},
		{"ListEmailTemplateVersions", func(ctx context.Context, c *Client) error {
			return ignore(c.ListEmailTemplateVersions(ctx, "welcome", page))
		}, "GET", "/templates/welcome/versions?after=a1&limit=5", ""},
		{"GetEmailTemplateVersion", func(ctx context.Context, c *Client) error {
			return ignore(c.GetEmailTemplateVersion(ctx, "welcome", "v1"))
		}, "GET", "/templates/welcome/versions/v1", ""},

		{"ListTemplateFolders", func(ctx context.Context, c *Client) error {
			return ignore(c.ListTemplateFolders(ctx, nil))
		}, "GET", "/template-folders", ""},
		{"CreateTemplateFolder", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateTemplateFolder(ctx, &TemplateFolderRequest{Name: "Onboarding"}))
		}, "POST", "/template-folders", `{"name":"Onboarding"}`},
		{"GetTemplateFolder", func(ctx context.Context, c *Client) error {
			return ignore(c.GetTemplateFolder(ctx, "fo1"))
		}, "GET", "/template-folders/fo1", ""},
		{"UpdateTemplateFolder", func(ctx context.Context, c *Client) error {
			return ignore(c.UpdateTemplateFolder(ctx, "fo1", &TemplateFolderRequest{Name: "Renamed"}))
		}, "PATCH", "/template-folders/fo1", `{"name":"Renamed"}`},
		{"DeleteTemplateFolder", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteTemplateFolder(ctx, "fo1"))
		}, "DELETE", "/template-folders/fo1", ""},

		{"ListSuppressions", func(ctx context.Context, c *Client) error {
			return ignore(c.ListSuppressions(ctx, &ListSuppressionsParams{Origin: "bounce", Reason: "hard_bounce"}))
		}, "GET", "/suppressions?origin=bounce&reason=hard_bounce", ""},
		{"CreateSuppression", func(ctx context.Context, c *Client) error {
			return ignore(c.CreateSuppression(ctx, &CreateSuppressionRequest{Email: "jane@example.com", Reason: "manual"}))
		}, "POST", "/suppressions", `{"email":"jane@example.com","reason":"manual"}`},
		{"GetSuppression", func(ctx context.Context, c *Client) error {
			return ignore(c.GetSuppression(ctx, "jane@example.com"))
		}, "GET", "/suppressions/jane@example.com", ""},
		{"DeleteSuppression", func(ctx context.Context, c *Client) error {
			return ignore(c.DeleteSuppression(ctx, "su1"))
		}, "DELETE", "/suppressions/su1", ""},
		{"AddSuppressions", func(ctx context.Context, c *Client) error {
			return ignore(c.AddSuppressions(ctx, []string{"a@example.com", "b@example.com"}))
		}, "POST", "/suppressions/batch/add", `{"emails":["a@example.com","b@example.com"]}`},
		{"RemoveSuppressions", func(ctx context.Context, c *Client) error {
			return ignore(c.RemoveSuppressions(ctx, &RemoveSuppressionsRequest{IDs: []string{"su1"}}))
		}, "POST", "/suppressions/batch/remove", `{"ids":["su1"]}`},
	}
}

func TestResources_MethodPathAndBody(t *testing.T) {
	for _, tc := range resourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod, gotURI, gotAuth string
			var gotBody []byte
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotURI = r.URL.RequestURI()
				gotAuth = r.Header.Get("Authorization")
				gotBody, _ = io.ReadAll(r.Body)
				respondJSON(w, http.StatusOK, resourceStubBody)
			}))
			defer srv.Close()

			if err := tc.call(context.Background(), newTestClient(t, srv)); err != nil {
				t.Fatalf("%s() error: %v", tc.name, err)
			}
			if gotMethod != tc.method {
				t.Errorf("method = %s, want %s", gotMethod, tc.method)
			}
			if gotURI != tc.uri {
				t.Errorf("uri = %s, want %s", gotURI, tc.uri)
			}
			if gotAuth != "Token token=test-api-key" {
				t.Errorf("Authorization = %q, want the Email API token header", gotAuth)
			}
			if tc.body == "" {
				if len(gotBody) != 0 {
					t.Errorf("body = %s, want empty", gotBody)
				}
				return
			}
			var got, want any
			if err := json.Unmarshal(gotBody, &got); err != nil {
				t.Fatalf("request body is not JSON: %v (%s)", err, gotBody)
			}
			if err := json.Unmarshal([]byte(tc.body), &want); err != nil {
				t.Fatalf("bad test body: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("body = %s, want %s", gotBody, tc.body)
			}
		})
	}
}

func TestResources_ErrorEnvelopeMapsToPauboxError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Request-Id", "rid-1")
		respondJSON(w, http.StatusNotFound, `{"statusCode":404,"name":"not_found","message":"contact not found"}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	for _, tc := range resourceCases() {
		err := tc.call(context.Background(), c)
		var apiErr *PauboxError
		if !errors.As(err, &apiErr) {
			t.Fatalf("%s: error = %v, want *PauboxError", tc.name, err)
		}
		if apiErr.Code != "not_found" || apiErr.Title != "contact not found" || apiErr.RequestID != "rid-1" {
			t.Errorf("%s: error = %+v, want not_found / contact not found / rid-1", tc.name, apiErr)
		}
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: errors.Is(err, ErrNotFound) = false", tc.name)
		}
	}
}

func TestResources_ValidationErrorsAreLocal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Error("validation failure reached the server")
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	ctx := context.Background()

	cases := map[string]error{
		"CreateContact":             ignore(c.CreateContact(ctx, nil)),
		"GetContact":                ignore(c.GetContact(ctx, " ")),
		"UpdateContact":             ignore(c.UpdateContact(ctx, "c1", nil)),
		"DeleteContact":             ignore(c.DeleteContact(ctx, "")),
		"RestoreContact":            ignore(c.RestoreContact(ctx, "")),
		"ListContactSegments":       ignore(c.ListContactSegments(ctx, "", nil)),
		"AddContactToSegment":       ignore(c.AddContactToSegment(ctx, "c1", "")),
		"RemoveContactFromSegment":  ignore(c.RemoveContactFromSegment(ctx, "", "s1")),
		"ListContactTopics":         ignore(c.ListContactTopics(ctx, "", nil)),
		"UpdateContactTopics":       ignore(c.UpdateContactTopics(ctx, "c1", nil)),
		"ListContactActivity":       ignore(c.ListContactActivity(ctx, "", nil)),
		"GetContactEngagement":      ignore(c.GetContactEngagement(ctx, "")),
		"ListContactConsentHistory": ignore(c.ListContactConsentHistory(ctx, "", nil)),
		"CreateContactProperty":     ignore(c.CreateContactProperty(ctx, &CreateContactPropertyRequest{})),
		"GetContactProperty":        ignore(c.GetContactProperty(ctx, "")),
		"UpdateContactProperty":     ignore(c.UpdateContactProperty(ctx, "p1", nil)),
		"DeleteContactProperty":     ignore(c.DeleteContactProperty(ctx, "")),
		"CreateContactImport":       ignore(c.CreateContactImport(ctx, &CreateContactImportRequest{})),
		"GetContactImport":          ignore(c.GetContactImport(ctx, "")),
		"PreviewContactImport":      ignore(c.PreviewContactImport(ctx, "")),
		"StartContactImport":        ignore(c.StartContactImport(ctx, "i1", nil)),
		"CreateSegment":             ignore(c.CreateSegment(ctx, &CreateSegmentRequest{})),
		"PreviewSegment":            ignore(c.PreviewSegment(ctx, nil)),
		"GetSegment":                ignore(c.GetSegment(ctx, "")),
		"UpdateSegment":             ignore(c.UpdateSegment(ctx, "s1", nil)),
		"DeleteSegment":             ignore(c.DeleteSegment(ctx, "")),
		"ListSegmentContacts":       ignore(c.ListSegmentContacts(ctx, "", nil)),
		"LinkFormToSegment":         ignore(c.LinkFormToSegment(ctx, "s1", "")),
		"UnlinkFormFromSegment":     ignore(c.UnlinkFormFromSegment(ctx, "s1", "")),
		"CreateTopic":               ignore(c.CreateTopic(ctx, &CreateTopicRequest{})),
		"GetTopic":                  ignore(c.GetTopic(ctx, "")),
		"UpdateTopic":               ignore(c.UpdateTopic(ctx, "t1", nil)),
		"DeleteTopic":               ignore(c.DeleteTopic(ctx, "")),
		"CreateEvent":               ignore(c.CreateEvent(ctx, &CreateEventRequest{})),
		"SendEvent":                 ignore(c.SendEvent(ctx, &SendEventRequest{})),
		"GetEvent":                  ignore(c.GetEvent(ctx, "")),
		"UpdateEvent":               ignore(c.UpdateEvent(ctx, "e1", nil)),
		"DeleteEvent":               ignore(c.DeleteEvent(ctx, "")),
		"CreateBroadcast":           ignore(c.CreateBroadcast(ctx, &CreateBroadcastRequest{})),
		"GetBroadcast":              ignore(c.GetBroadcast(ctx, "")),
		"UpdateBroadcast":           ignore(c.UpdateBroadcast(ctx, "b1", nil)),
		"DeleteBroadcast":           ignore(c.DeleteBroadcast(ctx, "")),
		"DuplicateBroadcast":        ignore(c.DuplicateBroadcast(ctx, "")),
		"GetBroadcastAudience":      ignore(c.GetBroadcastAudience(ctx, "")),
		"PreviewBroadcast":          ignore(c.PreviewBroadcast(ctx, "", nil)),
		"SendTestBroadcast":         ignore(c.SendTestBroadcast(ctx, "b1", &TestBroadcastRequest{})),
		"SendBroadcast":             ignore(c.SendBroadcast(ctx, "", nil)),
		"CancelBroadcast":           ignore(c.CancelBroadcast(ctx, "")),
		"ListBroadcastRecipients":   ignore(c.ListBroadcastRecipients(ctx, "b1", " ", nil)),
		"ListBroadcastClickedLinks": ignore(c.ListBroadcastClickedLinks(ctx, "", nil)),
		"CreateAutomation":          ignore(c.CreateAutomation(ctx, &CreateAutomationRequest{})),
		"GetAutomation":             ignore(c.GetAutomation(ctx, "")),
		"UpdateAutomation":          ignore(c.UpdateAutomation(ctx, "a1", nil)),
		"DeleteAutomation":          ignore(c.DeleteAutomation(ctx, "")),
		"DuplicateAutomation":       ignore(c.DuplicateAutomation(ctx, "")),
		"StopAutomation":            ignore(c.StopAutomation(ctx, "", nil)),
		"ListAutomationRuns":        ignore(c.ListAutomationRuns(ctx, "", nil)),
		"GetAutomationRun":          ignore(c.GetAutomationRun(ctx, "a1", "")),
		"CreateExport":              ignore(c.CreateExport(ctx, &CreateExportRequest{})),
		"GetExport":                 ignore(c.GetExport(ctx, "")),
		"UpdateSettings":            ignore(c.UpdateSettings(ctx, nil)),
		"CreateEmailTemplate":       ignore(c.CreateEmailTemplate(ctx, &CreateEmailTemplateRequest{})),
		"GetEmailTemplate":          ignore(c.GetEmailTemplate(ctx, "")),
		"UpdateEmailTemplate":       ignore(c.UpdateEmailTemplate(ctx, "t", nil)),
		"DeleteEmailTemplate":       ignore(c.DeleteEmailTemplate(ctx, "")),
		"PublishEmailTemplate":      ignore(c.PublishEmailTemplate(ctx, "")),
		"DuplicateEmailTemplate":    ignore(c.DuplicateEmailTemplate(ctx, "")),
		"RenderEmailTemplate":       ignore(c.RenderEmailTemplate(ctx, "", nil)),
		"RevertEmailTemplate":       ignore(c.RevertEmailTemplate(ctx, "t", "")),
		"ListEmailTemplateVersions": ignore(c.ListEmailTemplateVersions(ctx, "", nil)),
		"GetEmailTemplateVersion":   ignore(c.GetEmailTemplateVersion(ctx, "t", "")),
		"CreateTemplateFolder":      ignore(c.CreateTemplateFolder(ctx, nil)),
		"GetTemplateFolder":         ignore(c.GetTemplateFolder(ctx, "")),
		"UpdateTemplateFolder":      ignore(c.UpdateTemplateFolder(ctx, "fo1", &TemplateFolderRequest{})),
		"DeleteTemplateFolder":      ignore(c.DeleteTemplateFolder(ctx, "")),
		"CreateSuppression":         ignore(c.CreateSuppression(ctx, &CreateSuppressionRequest{})),
		"GetSuppression":            ignore(c.GetSuppression(ctx, "")),
		"DeleteSuppression":         ignore(c.DeleteSuppression(ctx, "")),
		"AddSuppressions":           ignore(c.AddSuppressions(ctx, nil)),
		"RemoveSuppressions":        ignore(c.RemoveSuppressions(ctx, &RemoveSuppressionsRequest{})),
	}
	for name, err := range cases {
		if err == nil {
			t.Errorf("%s: error = nil, want a validation error", name)
			continue
		}
		if prefix := "paubox: " + name + ": "; !strings.HasPrefix(err.Error(), prefix) {
			t.Errorf("%s: error = %q, want prefix %q", name, err, prefix)
		}
	}
}

func TestResources_PathSegmentsAreEscaped(t *testing.T) {
	var gotURI string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.URL.RequestURI()
		respondJSON(w, http.StatusOK, `{}`)
	}))
	defer srv.Close()

	if _, err := newTestClient(t, srv).GetContact(context.Background(), "a/b c@example.com"); err != nil {
		t.Fatalf("GetContact() error: %v", err)
	}
	if gotURI != "/contacts/a%2Fb%20c@example.com" {
		t.Errorf("uri = %s, want the identifier escaped as one segment", gotURI)
	}
}

func TestListContacts_DecodesListEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		respondJSON(w, http.StatusOK, `{"object":"list","has_more":true,"data":[
			{"object":"contact","id":"c1","email":"jane@example.com","first_name":"Jane","last_name":null,
			 "unsubscribed":false,"created_at":"2026-12-15T10:00:00.123456+00:00","deleted_at":null,"restorable_until":null}]}`)
	}))
	defer srv.Close()

	list, err := newTestClient(t, srv).ListContacts(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListContacts() error: %v", err)
	}
	if list.Object != "list" || !list.HasMore || len(list.Data) != 1 {
		t.Fatalf("list = %+v, want one contact with has_more", list)
	}
	got := list.Data[0]
	if got.ID != "c1" || got.Email != "jane@example.com" || got.FirstName == nil || *got.FirstName != "Jane" || got.LastName != nil {
		t.Errorf("contact = %+v", got)
	}
	if got.CreatedAt.Year() != 2026 {
		t.Errorf("CreatedAt = %v, want 2026", got.CreatedAt)
	}
}

func TestGetContact_DecodesProperties(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		respondJSON(w, http.StatusOK, `{"object":"contact","id":"c1","email":"jane@example.com","unsubscribed":true,
			"created_at":"2026-12-15T10:00:00Z","updated_at":"2026-12-15T11:00:00Z",
			"properties":{"plan":{"value":"pro","type":"string"},"seats":{"value":5,"type":"number"}}}`)
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).GetContact(context.Background(), "c1")
	if err != nil {
		t.Fatalf("GetContact() error: %v", err)
	}
	if got.ID != "c1" || !got.Unsubscribed || got.UpdatedAt.Hour() != 11 {
		t.Errorf("contact = %+v", got)
	}
	if p := got.Properties["plan"]; p.Value != "pro" || p.Type != "string" {
		t.Errorf("plan = %+v", p)
	}
	if p := got.Properties["seats"]; p.Value != float64(5) || p.Type != "number" {
		t.Errorf("seats = %+v", p)
	}
}

func TestDeleteContact_DecodesDeleteEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		respondJSON(w, http.StatusOK, `{"object":"contact","id":"c1","deleted":true,"restorable_until":"2027-01-14T10:00:00Z"}`)
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).DeleteContact(context.Background(), "c1")
	if err != nil {
		t.Fatalf("DeleteContact() error: %v", err)
	}
	if got.Object != "contact" || got.ID != "c1" || !got.Deleted {
		t.Errorf("deleted = %+v, want contact c1 deleted", got)
	}
	if got.RestorableUntil == nil || got.RestorableUntil.Year() != 2027 {
		t.Errorf("RestorableUntil = %v, want 2027", got.RestorableUntil)
	}
}

func TestDeleteTopic_DecodesDeleteEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		respondJSON(w, http.StatusOK, `{"object":"topic","id":"t1","deleted":true}`)
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).DeleteTopic(context.Background(), "t1")
	if err != nil {
		t.Fatalf("DeleteTopic() error: %v", err)
	}
	if *got != (DeletedObject{Object: "topic", ID: "t1", Deleted: true}) {
		t.Errorf("deleted = %+v", got)
	}
}

func TestCreateTopic_DecodesObjectRef(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		respondJSON(w, http.StatusCreated, `{"object":"topic","id":"t1"}`)
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).CreateTopic(context.Background(), &CreateTopicRequest{Name: "News", DefaultSubscription: "opt_in"})
	if err != nil {
		t.Fatalf("CreateTopic() error: %v", err)
	}
	if *got != (ObjectRef{Object: "topic", ID: "t1"}) {
		t.Errorf("ref = %+v", got)
	}
}

func TestSendBroadcast_DecodesStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		respondJSON(w, http.StatusOK, `{"object":"broadcast","id":"b1","status":"scheduled","scheduled_at":"2026-12-15T12:00:00Z"}`)
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).SendBroadcast(context.Background(), "b1", &SendBroadcastRequest{ScheduledAt: "in 2 hours"})
	if err != nil {
		t.Fatalf("SendBroadcast() error: %v", err)
	}
	if got.Status != "scheduled" || got.ScheduledAt == nil || got.ScheduledAt.Hour() != 12 {
		t.Errorf("status = %+v", got)
	}
}

func TestGetBroadcast_DecodesEmbeddedSummary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		respondJSON(w, http.StatusOK, `{"object":"broadcast","id":"b1","status":"draft","segment_id":"s1",
			"from":"news@example.com","reply_to":["help@example.com"],"subject":"Hi",
			"created_at":"2026-12-15T10:00:00Z","updated_at":"2026-12-15T10:00:00Z"}`)
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).GetBroadcast(context.Background(), "b1")
	if err != nil {
		t.Fatalf("GetBroadcast() error: %v", err)
	}
	if got.ID != "b1" || got.Status != "draft" || got.SegmentID == nil || *got.SegmentID != "s1" {
		t.Errorf("summary = %+v", got.BroadcastSummary)
	}
	if got.From != "news@example.com" || len(got.ReplyTo) != 1 || got.Subject == nil || *got.Subject != "Hi" {
		t.Errorf("broadcast = %+v", got)
	}
}

func TestListParams_NilAndEmpty(t *testing.T) {
	for _, path := range []string{withQuery("/topics", nil), withQuery("/topics", map[string][]string{})} {
		if path != "/topics" {
			t.Errorf("path = %q, want /topics", path)
		}
	}
}

func captureBody(t *testing.T, call func(c *Client) error) (uri, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uri = r.URL.RequestURI()
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		respondJSON(w, http.StatusOK, `{"object":"broadcast","id":"b1"}`)
	}))
	defer srv.Close()
	if err := call(newTestClient(t, srv)); err != nil {
		t.Fatalf("call error: %v", err)
	}
	return uri, body
}

func assertJSONBody(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("request body is not JSON: %v (%s)", err, got)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("bad test body: %v", err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestUpdateBroadcast_SwitchesTemplateDraftToHTML(t *testing.T) {
	uri, body := captureBody(t, func(c *Client) error {
		return ignore(c.UpdateBroadcast(context.Background(), "b1", &UpdateBroadcastRequest{
			TemplateID: Null[string](),
			HTML:       Value("<p>Hi {{contact.first_name}}</p>"),
			Text:       Value("Hi"),
		}))
	})
	if uri != "/broadcasts/b1" {
		t.Errorf("uri = %s", uri)
	}
	assertJSONBody(t, body, `{"template_id":null,"html":"<p>Hi {{contact.first_name}}</p>","text":"Hi"}`)
}

func TestUpdateEmailTemplate_RemovesFromFolder(t *testing.T) {
	uri, body := captureBody(t, func(c *Client) error {
		return ignore(c.UpdateEmailTemplate(context.Background(), "welcome", &UpdateEmailTemplateRequest{FolderID: Null[string]()}))
	})
	if uri != "/templates/welcome" {
		t.Errorf("uri = %s", uri)
	}
	if body != `{"folder_id":null}` {
		t.Errorf("body = %s, want only folder_id:null", body)
	}
}

func TestUpdateEmailTemplate_ClearsNullableFields(t *testing.T) {
	_, body := captureBody(t, func(c *Client) error {
		return ignore(c.UpdateEmailTemplate(context.Background(), "welcome", &UpdateEmailTemplateRequest{
			Alias: Null[string](), Subject: Null[string](), From: Null[string](), ReplyTo: Null[string](),
			Text: Null[string](), PreviewText: Null[string](), EditorJSON: Null[any](),
			HTML: Ptr("<p>Hi</p>"), FolderID: Value("fo1"),
		}))
	})
	assertJSONBody(t, body, `{"alias":null,"subject":null,"from":null,"reply_to":null,"text":null,
		"preview_text":null,"editor_json":null,"html":"<p>Hi</p>","folder_id":"fo1"}`)
}

func TestUpdateRequests_OmitUnsetFields(t *testing.T) {
	for name, req := range map[string]any{
		"UpdateBroadcastRequest":       &UpdateBroadcastRequest{},
		"UpdateEmailTemplateRequest":   &UpdateEmailTemplateRequest{},
		"UpdateContactRequest":         &UpdateContactRequest{},
		"UpdateContactPropertyRequest": &UpdateContactPropertyRequest{},
		"UpdateTopicRequest":           &UpdateTopicRequest{},
		"UpdateSettingsRequest":        &UpdateSettingsRequest{Business: &BusinessUpdate{}, Sending: &SendingUpdate{}, UnsubscribePage: &UnsubscribePageUpdate{}, AutoPause: &AutoPauseUpdate{}},
	} {
		got, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		want := "{}"
		if name == "UpdateSettingsRequest" {
			want = `{"business":{},"sending":{},"unsubscribe_page":{},"auto_pause":{}}`
		}
		if string(got) != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

func TestUpdateSettings_DoesNotSendLogoAfterGet(t *testing.T) {
	settings := Settings{UnsubscribePage: UnsubscribePageSettings{LogoURL: Ptr("https://api.paubox.com/u/logos/l1"), Title: Ptr("Bye")}}
	_, body := captureBody(t, func(c *Client) error {
		return ignore(c.UpdateSettings(context.Background(), &UpdateSettingsRequest{
			UnsubscribePage: &UnsubscribePageUpdate{Title: Value(*settings.UnsubscribePage.Title + "!"), Description: Null[string]()},
		}))
	})
	if strings.Contains(body, "logo") {
		t.Errorf("body = %s, must not carry the read-only logo", body)
	}
	assertJSONBody(t, body, `{"unsubscribe_page":{"title":"Bye!","description":null}}`)
}

func TestNullable_States(t *testing.T) {
	var unset Nullable[string]
	if unset.IsSet() || unset.IsNull() {
		t.Errorf("zero Nullable: IsSet=%v IsNull=%v, want unset", unset.IsSet(), unset.IsNull())
	}
	if _, ok := unset.Get(); ok {
		t.Error("zero Nullable: Get ok = true")
	}
	null := Null[string]()
	if !null.IsSet() || !null.IsNull() {
		t.Errorf("Null: IsSet=%v IsNull=%v, want set and null", null.IsSet(), null.IsNull())
	}
	if b, err := json.Marshal(null); err != nil || string(b) != "null" {
		t.Errorf("Null marshals to %s, %v", b, err)
	}
	v := Value("x")
	if got, ok := v.Get(); !ok || got != "x" || !v.IsSet() || v.IsNull() {
		t.Errorf("Value: Get=%q,%v IsSet=%v IsNull=%v", got, ok, v.IsSet(), v.IsNull())
	}
	if b, err := json.Marshal(Value(0.0)); err != nil || string(b) != "0" {
		t.Errorf("Value(0.0) marshals to %s, %v", b, err)
	}
	if b, err := json.Marshal(Value("")); err != nil || string(b) != `""` {
		t.Errorf(`Value("") marshals to %s, %v`, b, err)
	}
}

func TestResources_DotPathSegmentsAreRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("dot segment reached the server: %s %s", r.Method, r.URL.RequestURI())
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	f := newTestFormsClient(t, srv)
	ctx := context.Background()

	for _, dot := range []string{".", ".."} {
		cases := map[string]error{
			"RemoveContactFromSegment": ignore(c.RemoveContactFromSegment(ctx, "c1", dot)),
			"UnlinkFormFromSegment":    ignore(c.UnlinkFormFromSegment(ctx, "s1", dot)),
			"GetContact":               ignore(c.GetContact(ctx, dot)),
			"DeleteEmailTemplate":      ignore(c.DeleteEmailTemplate(ctx, dot)),
			"GetReceivedEmail":         ignore(c.GetReceivedEmail(ctx, dot)),
			"GetScheduledMessage":      ignore(c.GetScheduledMessage(ctx, dot)),
			"GetForm":                  ignore(f.GetForm(ctx, dot)),
			"ExportFormSubmissionPDF":  ignore(f.ExportFormSubmissionPDF(ctx, "f1", dot)),
		}
		for name, err := range cases {
			want := "paubox: " + name + ": "
			if err == nil || !strings.HasPrefix(err.Error(), want) || !strings.Contains(err.Error(), `must not be "`+dot+`"`) {
				t.Errorf("%s(%q): error = %v, want a local dot-segment error", name, dot, err)
			}
		}
	}
}

func TestResources_ErrorEnvelopesFromProduction(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		body     string
		call     func(ctx context.Context, c *Client) error
		sentinel error
		code     string
		title    string
		details  string
	}{
		{
			"contacts 403", http.StatusForbidden,
			`{"statusCode":403,"name":"invalid_api_key","message":"API key is invalid"}`,
			func(ctx context.Context, c *Client) error { return ignore(c.ListContacts(ctx, nil)) },
			ErrForbidden, "invalid_api_key", "API key is invalid", "",
		},
		{
			"suppressions 401", http.StatusUnauthorized,
			`{"errors":[{"code":401,"details":"Access token is missing or does not match endpoint username","title":"Invalid Access Token"}]}`,
			func(ctx context.Context, c *Client) error { return ignore(c.ListSuppressions(ctx, nil)) },
			ErrUnauthorized, "401", "Invalid Access Token", "Access token is missing or does not match endpoint username",
		},
		{
			"templates 401", http.StatusUnauthorized,
			`{"errors":[{"code":401,"details":"Access token is missing or does not match endpoint username","title":"Invalid Access Token"}]}`,
			func(ctx context.Context, c *Client) error { return ignore(c.ListEmailTemplates(ctx, nil)) },
			ErrUnauthorized, "401", "Invalid Access Token", "Access token is missing or does not match endpoint username",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				respondJSON(w, tc.status, tc.body)
			}))
			defer srv.Close()
			err := tc.call(context.Background(), newTestClient(t, srv))
			var apiErr *PauboxError
			if !errors.As(err, &apiErr) {
				t.Fatalf("error = %v, want *PauboxError", err)
			}
			if apiErr.Code != tc.code || apiErr.Title != tc.title || apiErr.Details != tc.details {
				t.Errorf("error = %+v, want %q / %q / %q", apiErr, tc.code, tc.title, tc.details)
			}
			if !errors.Is(err, tc.sentinel) {
				t.Errorf("errors.Is(err, %v) = false", tc.sentinel)
			}
		})
	}
}

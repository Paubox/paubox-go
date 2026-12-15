# API Reference — paubox-go

Full reference for the `github.com/paubox/paubox-go/v2` SDK.

---

## Client

### `New`

```go
func New(apiKey string, opts ...Option) (*Client, error)
```

Creates a new client. `apiKey` is required and must be non-empty. Returns an error if it is blank or whitespace-only.

```go
client, err := paubox.New("your-api-key")
```

### Options

| Option | Description |
|---|---|
| `WithBaseURL(url string)` | Override the API base URL (no trailing slash). Useful for staging environments or tests. |
| `WithHTTPClient(hc *http.Client)` | Replace the default HTTP client. Caller is responsible for TLS ≥ 1.2 and not setting `InsecureSkipVerify`. |
| `WithTimeout(d time.Duration)` | Set the per-request timeout on the default HTTP client. Ignored if `WithHTTPClient` is also used. |
| `WithRetry(cfg RetryConfig)` | Configure retry behaviour. Pass a zero value (`RetryConfig{}`) to disable retries. |
| `WithUserAgent(ua string)` | Prepend a custom token to the `User-Agent` header. The SDK identifier is always appended. |

### `RetryConfig`

```go
type RetryConfig struct {
    MaxAttempts        int           // total attempts (1 = no retries)
    WaitMin            time.Duration // minimum backoff
    WaitMax            time.Duration // maximum backoff (cap)
    RetryNonIdempotent bool          // enable retries for POST, PUT, and PATCH
}
```

Default: 3 attempts, 100 ms–2 s exponential backoff with jitter, GET/DELETE only. The `Retry-After` response header is honoured when present. The same `RetryConfig` type configures both the Email client (`WithRetry`) and the Forms client (`WithFormsRetry`).

---

## Messages

### `SendMessage`

```go
func (c *Client) SendMessage(ctx context.Context, req *SendMessageRequest) (*SendMessageResponse, error)
```

Sends a single HIPAA-compliant email. `POST /messages`

**`SendMessageRequest`**

| Field | Type | Required | Description |
|---|---|---|---|
| `Message` | `Message` | ✅ | The email to send. |
| `OverrideOpenTracking` | `bool` | | Enable open tracking for this message. |
| `OverrideLinkTracking` | `bool` | | Enable click tracking for this message. |
| `UnsubscribeURL` | `string` | | URL to redirect unsubscribe requests to. |

**`Message`**

| Field | Type | Required | Description |
|---|---|---|---|
| `Recipients` | `[]string` | ✅ | To: addresses. Plain address or `"Name <addr>"` format. |
| `Headers` | `MessageHeaders` | ✅ | See below. |
| `Content` | `MessageContent` | ✅ | See below. At least one of `PlainText` or `HTML` required. |
| `BCC` | `[]string` | | Blind carbon-copy recipients. |
| `CC` | `[]string` | | Carbon-copy recipients. |
| `AllowNonTLS` | `bool` | | Permit delivery without TLS. May affect HIPAA compliance. |
| `ForceSecureNotification` | `bool` | | Force delivery via the Paubox Secure Message portal. |
| `Attachments` | `[]Attachment` | | File attachments. |

**`MessageHeaders`**

| Field | Type | Required | Description |
|---|---|---|---|
| `From` | `string` | ✅ | Sender address. Must be a verified domain in your account. |
| `Subject` | `string` | ✅ | Email subject line. |
| `ReplyTo` | `string` | | Reply-To address. |
| `ListUnsubscribe` | `string` | | `List-Unsubscribe` header (RFC 2369). |
| `ListUnsubscribePost` | `string` | | `List-Unsubscribe-Post` header (RFC 8058). |
| `CustomHeaders` | `map[string]string` | | Additional headers. Keys must begin with `x-` or `X-`. Serialised as top-level fields alongside standard headers. |

**`MessageContent`**

| Field | Type | Description |
|---|---|---|
| `PlainText` | `*string` | `text/plain` body. Use `paubox.Ptr("…")` to set. |
| `HTML` | `*string` | `text/html` body. Plain HTML or base64-encoded. |

**`Attachment`**

| Field | Type | Required | Description |
|---|---|---|---|
| `FileName` | `string` | ✅ | Filename shown to the recipient (e.g. `"report.pdf"`). |
| `ContentType` | `string` | ✅ | MIME type (e.g. `"application/pdf"`). |
| `Content` | `string` | ✅ | Base64-encoded file data. |

**`SendMessageResponse`**

| Field | Type | Description |
|---|---|---|
| `SourceTrackingID` | `string` | Tracking ID for this message. Pass to `GetEmailDisposition`. |
| `Data` | `string` | Service status message (typically `"Service OK"`). |
| `CustomHeaders` | `map[string]string` | Custom headers accepted by the API. |

---

### `SendBatch`

```go
func (c *Client) SendBatch(ctx context.Context, req *SendBatchRequest) (*SendBatchResponse, error)
```

Sends multiple emails in a single API call. Paubox recommends batches of 50 or fewer. Each message is validated individually before the request is sent. `POST /bulk_messages`

**`SendBatchRequest`**

| Field | Type | Required | Description |
|---|---|---|---|
| `Messages` | `[]Message` | ✅ | Emails to send. At least one required. |

**`SendBatchResponse`**

| Field | Type | Description |
|---|---|---|
| `Messages` | `[]SendMessageResponse` | One entry per request message, in the same order. |

---

### `GetEmailDisposition`

```go
func (c *Client) GetEmailDisposition(ctx context.Context, sourceTrackingID string) (*EmailDisposition, error)
```

Retrieves delivery status and engagement metrics for a previously sent message. `GET /message_receipt`

**`EmailDisposition`**

| Field | Type | Description |
|---|---|---|
| `SourceTrackingID` | `string` | Echoes the queried tracking ID. |
| `Data.Message` | `MessageDisposition` | Per-recipient delivery detail and aggregate metrics. |

**`MessageDisposition`**

| Field | Type | Description |
|---|---|---|
| `ID` | `string` | Internal Paubox message identifier. |
| `MessageDeliveries` | `[]MessageDelivery` | One entry per recipient. |
| `TotalOpens` | `*int` | Total open events across all recipients. |
| `DistinctOpens` | `*int` | Unique recipients who opened the message. |
| `TotalClickCount` | `*int` | Aggregate link clicks. |
| `ClicksPerLink` | `[]LinkClick` | Click counts broken down by URL. |
| `Unsubscribed` | `*bool` | Whether any recipient unsubscribed. |

**`MessageDelivery`**

| Field | Type | Description |
|---|---|---|
| `Recipient` | `string` | Email address of the recipient. |
| `Status.DeliveryStatus` | `string` | See delivery status constants below. |
| `Status.DeliveryTime` | `*string` | RFC 2822 timestamp of delivery. |
| `Status.OpenedStatus` | `*string` | `"opened"` or `"not opened"`. |
| `Status.OpenedTime` | `*string` | Timestamp of the first open event. |

**Delivery status constants**

| Constant | Value |
|---|---|
| `DeliveryStatusProcessing` | `"processing"` |
| `DeliveryStatusDelivered` | `"delivered"` |
| `DeliveryStatusDeliveredViaPortal` | `"delivered via secure portal"` |
| `DeliveryStatusTLSNotOffered` | `"TLS not offered, sending via Secure Portal"` |
| `DeliveryStatusSoftBounced` | `"soft bounced"` |
| `DeliveryStatusSoftBouncedMailboxFull` | `"soft bounced - mailbox full"` |
| `DeliveryStatusHardBounced` | `"hard bounced"` |
| `DeliveryStatusInternalError` | `"Internal error. Please check back later."` |

**Open status constants**

| Constant | Value |
|---|---|
| `OpenedStatusOpened` | `"opened"` |
| `OpenedStatusNotOpened` | `"not opened"` |

---

## Dynamic Templates

Template bodies use [Handlebars](https://handlebarsjs.com/) syntax: `{{variableName}}`.

### `ListTemplates`

```go
func (c *Client) ListTemplates(ctx context.Context) (*ListTemplatesResponse, error)
```

Returns all dynamic templates in your account. `GET /dynamic_templates`

**`ListTemplatesResponse`**

| Field | Type | Description |
|---|---|---|
| `Templates` | `[]Template` | All templates in the account. |

---

### `GetTemplate`

```go
func (c *Client) GetTemplate(ctx context.Context, id int64) (*Template, error)
```

Returns a single template by its ID. `GET /dynamic_templates/{id}`

---

### `CreateTemplate`

```go
func (c *Client) CreateTemplate(ctx context.Context, req *CreateTemplateRequest) (*TemplateMutationResponse, error)
```

Uploads a new Handlebars template. Internally uses `multipart/form-data`. `POST /dynamic_templates`

> The API confirms creation with a message and **does not return the new template's ID**. To get it, call `ListTemplates` and match on `Name`.

**`CreateTemplateRequest`**

| Field | Type | Required | Description |
|---|---|---|---|
| `Name` | `string` | ✅ | Human-readable template name. |
| `Body` | `[]byte` | ✅ | Handlebars template content. |

**`TemplateMutationResponse`** (returned by `CreateTemplate` and `UpdateTemplate`)

| Field | Type | Description |
|---|---|---|
| `Message` | `string` | Confirmation message, e.g. `"Template welcome created!"`. |
| `Params.Name` | `string` | The template name the API recorded. |

---

### `UpdateTemplate`

```go
func (c *Client) UpdateTemplate(ctx context.Context, id int64, req *UpdateTemplateRequest) (*TemplateMutationResponse, error)
```

Modifies an existing template. Supply only the fields to change; omitted fields retain their current values. At least one field must be non-empty. Returns a confirmation message, not the updated template. `PATCH /dynamic_templates/{id}`

**`UpdateTemplateRequest`**

| Field | Type | Description |
|---|---|---|
| `Name` | `string` | New template name. Leave empty to keep current. |
| `Body` | `[]byte` | New Handlebars content. Leave nil to keep current. |

---

### `DeleteTemplate`

```go
func (c *Client) DeleteTemplate(ctx context.Context, id int64) (*DeleteTemplateResponse, error)
```

Permanently removes a template. `DELETE /dynamic_templates/{id}`

**`DeleteTemplateResponse`**

| Field | Type | Description |
|---|---|---|
| `Message` | `string` | Confirmation message from the API. |

---

### `SendTemplatedMessage`

```go
func (c *Client) SendTemplatedMessage(ctx context.Context, req *SendTemplatedMessageRequest) (*SendMessageResponse, error)
```

Sends an email rendered from a stored Handlebars template. `POST /templated_messages`

Returns a `*SendMessageResponse` (same as `SendMessage`).

**`SendTemplatedMessageRequest`**

| Field | Type | Required | Description |
|---|---|---|---|
| `TemplateName` | `string` | ✅ | Exact name of the template to use. |
| `TemplateValues` | `map[string]any` | | Variable values for Handlebars substitution. The SDK serialises this to the JSON-encoded string the API requires — do not pre-encode it. |
| `Message` | `TemplatedMessage` | ✅ | Routing and delivery options. |

**`TemplatedMessage`** — same fields as `Message` except `Content` is omitted (provided by the template).

---

**`Template`** (returned by all template methods)

| Field | Type | Description |
|---|---|---|
| `ID` | `int64` | Unique numeric template identifier. |
| `Name` | `string` | Human-readable name. |
| `APICustomerID` | `int64` | Account the template belongs to. |
| `Body` | `string` | Handlebars template content. Returned by `GetTemplate`; empty in `ListTemplates`. |
| `Metadata` | `map[string]any` | Arbitrary template metadata, when returned. |
| `CreatedAt` | `*time.Time` | Creation timestamp, when returned. |
| `UpdatedAt` | `*time.Time` | Last-modified timestamp, when returned. |

---

## Contacts, segments, broadcasts and automations

Contacts, contact properties, imports, segments, topics, events, broadcasts, automations, exports, the audit log, settings, versioned templates, template folders and suppressions are all part of the Paubox Email API. They live under the same `https://api.paubox.com/v1/email` base URL and are methods on the same `*Client`, so they use the API key you pass to `New` and the same `Authorization: Token token=<key>` header. A key with the `email_api` or `marketing` scope works.

Conventions shared by every method in this section:

- IDs are UUID strings. Contacts can also be addressed by email, event definitions by name, templates by alias, and suppressions by email. An id that is empty, `.` or `..` is rejected locally with a `paubox: Method:` error before any request; everything else is percent-escaped as one path segment (a space becomes `%20`).
- Creates and updates of contacts, contact properties, segments, topics, events, broadcasts and automations return `*ObjectRef` (`Object`, `ID`); `CreateContact` and `CreateSegment` add a field or two. Templates, template folders, suppressions, contact imports and exports return the whole object instead (`*EmailTemplate`, `*TemplateFolder`, `*Suppression`, `*ContactImport`, `*Export`), and `UpdateSettings` returns `*Settings`. Deletes return `*DeletedObject` (`Object`, `ID`, `Deleted`). Status changes return the new status.
- Update requests send only the fields you set. Fields the API lets you clear are `Nullable[T]`: leave one as its zero value to keep the current value, set it with `paubox.Value(v)`, or send `null` with `paubox.Null[T]()`. Fields that can't be null stay plain pointers set with `paubox.Ptr`.
- Lists return `*List[T]` (`Object`, `HasMore`, `Data []T`), newest first. Every list method takes paging through `ListParams` (`Limit *int` 1-100, `After`, `Before`). Methods with extra filters take a params struct that embeds `ListParams`. Pass `nil` for the defaults.
- Request bodies are JSON in snake_case, and timestamps decode to `time.Time` (`*time.Time` when nullable).
- Errors decode to `*PauboxError`. Most arrive as `{"statusCode","name","message"}`, with `Code` set to the name (for example `"not_found"`, `"conflict"`, `"validation_error"` or `"invalid_api_key"`) and `Title` set to the message. Authentication failures on `/templates`, `/template-folders` and `/suppressions` (a bad key or an inactive account) instead arrive as a 401 `{"errors":[{"code","title","details"}]}`, with `Code` set to the numeric code, `Title` to the title (`"Invalid Access Token"`) and `Details` to the details. See [Errors](#errors).

```go
page := &paubox.ListParams{Limit: paubox.Ptr(100)}
for {
    list, err := client.ListTopics(ctx, page)
    if err != nil {
        return err
    }
    for _, t := range list.Data {
        fmt.Println(t.ID, t.Name)
    }
    if !list.HasMore || len(list.Data) == 0 {
        break
    }
    page.After = list.Data[len(list.Data)-1].ID
}
```

### Contacts

| Method | Route |
|---|---|
| `ListContacts(ctx, *ListContactsParams) (*List[ContactSummary], error)` | `GET /contacts` (filters: `SegmentID`, `Search`, `Deleted`, `Status`) |
| `CreateContact(ctx, *CreateContactRequest) (*CreateContactResponse, error)` | `POST /contacts` |
| `GetContact(ctx, contact string) (*Contact, error)` | `GET /contacts/{contact}` |
| `UpdateContact(ctx, contact string, *UpdateContactRequest) (*ObjectRef, error)` | `PATCH /contacts/{contact}` |
| `DeleteContact(ctx, contact string) (*DeleteContactResponse, error)` | `DELETE /contacts/{contact}` (soft delete, restorable for 30 days) |
| `RestoreContact(ctx, contact string) (*ObjectRef, error)` | `POST /contacts/{contact}/restore` |
| `ListContactSegments(ctx, contact string, *ListParams) (*List[ContactSegment], error)` | `GET /contacts/{contact}/segments` |
| `AddContactToSegment(ctx, contact, segmentID string) (*ObjectRef, error)` | `POST /contacts/{contact}/segments/{segment_id}` |
| `RemoveContactFromSegment(ctx, contact, segmentID string) (*DeletedObject, error)` | `DELETE /contacts/{contact}/segments/{segment_id}` |
| `ListContactTopics(ctx, contact string, *ListParams) (*List[ContactTopic], error)` | `GET /contacts/{contact}/topics` |
| `UpdateContactTopics(ctx, contact string, *UpdateContactTopicsRequest) (*ObjectRef, error)` | `PATCH /contacts/{contact}/topics` |
| `ListContactActivity(ctx, contact string, *ListContactActivityParams) (*List[ContactActivity], error)` | `GET /contacts/{contact}/activity` |
| `GetContactEngagement(ctx, contact string) (*ContactEngagement, error)` | `GET /contacts/{contact}/engagement` |
| `ListContactConsentHistory(ctx, contact string, *ListParams) (*List[ConsentRecord], error)` | `GET /contacts/{contact}/consent-history` |

`contact` is the contact's ID or email address. `UpdateContactRequest.Properties` merges: a key set to `nil` clears that property, and keys you leave out keep their value.

```go
created, err := client.CreateContact(ctx, &paubox.CreateContactRequest{
    Email:      "jane@example.com",
    FirstName:  paubox.Ptr("Jane"),
    Properties: map[string]any{"plan": "pro"},
    Topics:     []paubox.TopicSubscription{{ID: topicID, Subscription: "opt_in"}},
})

contact, err := client.GetContact(ctx, "jane@example.com")
fmt.Println(contact.ID, contact.Properties["plan"].Value)

_, err = client.UpdateContact(ctx, contact.ID, &paubox.UpdateContactRequest{
    LastName:   paubox.Null[string](),
    Properties: map[string]any{"plan": nil},
})
```

### Contact properties

| Method | Route |
|---|---|
| `ListContactProperties(ctx, *ListParams) (*List[ContactProperty], error)` | `GET /contact-properties` |
| `CreateContactProperty(ctx, *CreateContactPropertyRequest) (*ObjectRef, error)` | `POST /contact-properties` |
| `GetContactProperty(ctx, id string) (*ContactProperty, error)` | `GET /contact-properties/{id}` |
| `UpdateContactProperty(ctx, id string, *UpdateContactPropertyRequest) (*ObjectRef, error)` | `PATCH /contact-properties/{id}` |
| `DeleteContactProperty(ctx, id string) (*DeletedObject, error)` | `DELETE /contact-properties/{id}` |

```go
_, err := client.CreateContactProperty(ctx, &paubox.CreateContactPropertyRequest{
    Key: "plan", Type: "string", Label: paubox.Ptr("Plan"), FallbackValue: "free",
})
```

### Contact imports

| Method | Route |
|---|---|
| `ListContactImports(ctx, *ListContactImportsParams) (*List[ContactImport], error)` | `GET /contacts/imports` (filter: `Status`) |
| `CreateContactImport(ctx, *CreateContactImportRequest) (*ContactImport, error)` | `POST /contacts/imports` |
| `GetContactImport(ctx, id string) (*ContactImport, error)` | `GET /contacts/imports/{id}` |
| `PreviewContactImport(ctx, id string) (*ContactImportPreview, error)` | `GET /contacts/imports/{id}/preview` |
| `StartContactImport(ctx, id string, *StartContactImportRequest) (*ContactImport, error)` | `POST /contacts/imports/{id}/start` |

Create the import with the file's exact size, then `PUT` the file to `Upload.URL` with `Upload.Headers`. Next, preview it, start it with a column map, and poll `GetContactImport` until `Status` is `completed`, `failed` or `stopped`. The SDK uses the JSON upload flow; it does not send the single-call `multipart/form-data` variant.

```go
imp, err := client.CreateContactImport(ctx, &paubox.CreateContactImportRequest{
    FileName: "contacts.csv", ContentType: "text/csv", SizeBytes: size,
})
// PUT the file to imp.Upload.URL with imp.Upload.Headers using your HTTP client.
preview, err := client.PreviewContactImport(ctx, imp.ID)
imp, err = client.StartContactImport(ctx, imp.ID, &paubox.StartContactImportRequest{
    ColumnMap:  preview.SuggestedColumnMap,
    OnConflict: "upsert",
})
```

### Segments

| Method | Route |
|---|---|
| `ListSegments(ctx, *ListSegmentsParams) (*List[Segment], error)` | `GET /segments` (filter: `Type`) |
| `CreateSegment(ctx, *CreateSegmentRequest) (*CreateSegmentResponse, error)` | `POST /segments` |
| `PreviewSegment(ctx, *PreviewSegmentRequest) (*SegmentPreview, error)` | `POST /segments/preview` |
| `GetSegmentMetrics(ctx, *SegmentMetricsParams) (*SegmentMetrics, error)` | `GET /segments/metrics` |
| `GetSegment(ctx, id string) (*Segment, error)` | `GET /segments/{id}` |
| `UpdateSegment(ctx, id string, *UpdateSegmentRequest) (*ObjectRef, error)` | `PATCH /segments/{id}` |
| `DeleteSegment(ctx, id string) (*DeletedObject, error)` | `DELETE /segments/{id}` |
| `ListSegmentContacts(ctx, id string, *ListParams) (*List[ContactSummary], error)` | `GET /segments/{id}/contacts` |
| `LinkFormToSegment(ctx, segmentID, formID string) (*ObjectRef, error)` | `POST /segments/{id}/forms` |
| `UnlinkFormFromSegment(ctx, segmentID, formID string) (*ObjectRef, error)` | `DELETE /segments/{id}/forms/{form_id}` |

A `Filter` is either a rule (`Type: "rule"`, `Field`, `Operator`, `Value`) or a group (`Type: "and"` or `"or"`, `Rules`). Leave `Filter` nil for a static segment and add contacts with `AddContactToSegment`. `LinkFormToSegment` replaces the legacy `SubscriptionListID` on Paubox Forms.

```go
seg, err := client.CreateSegment(ctx, &paubox.CreateSegmentRequest{
    Name: "Pro plan",
    Filter: &paubox.Filter{Type: "and", Rules: []paubox.Filter{
        {Type: "rule", Field: "contact.properties.plan", Operator: "eq", Value: "pro"},
        {Type: "rule", Field: "contact.unsubscribed", Operator: "eq", Value: false},
    }},
})
_, err = client.LinkFormToSegment(ctx, seg.ID, formID)
```

### Topics

| Method | Route |
|---|---|
| `ListTopics(ctx, *ListParams) (*List[Topic], error)` | `GET /topics` |
| `CreateTopic(ctx, *CreateTopicRequest) (*ObjectRef, error)` | `POST /topics` |
| `GetTopic(ctx, id string) (*Topic, error)` | `GET /topics/{id}` |
| `UpdateTopic(ctx, id string, *UpdateTopicRequest) (*ObjectRef, error)` | `PATCH /topics/{id}` |
| `DeleteTopic(ctx, id string) (*DeletedObject, error)` | `DELETE /topics/{id}` |

```go
topic, err := client.CreateTopic(ctx, &paubox.CreateTopicRequest{
    Name: "Product news", DefaultSubscription: "opt_in", Visibility: "public",
})
```

### Events

| Method | Route |
|---|---|
| `ListEvents(ctx, *ListEventsParams) (*List[EventDefinition], error)` | `GET /events` (filters: `System`, `Search`) |
| `CreateEvent(ctx, *CreateEventRequest) (*ObjectRef, error)` | `POST /events` |
| `SendEvent(ctx, *SendEventRequest) (*SendEventResponse, error)` | `POST /events/send` |
| `GetEvent(ctx, event string) (*EventDefinition, error)` | `GET /events/{id}` |
| `UpdateEvent(ctx, event string, *UpdateEventRequest) (*ObjectRef, error)` | `PATCH /events/{id}` |
| `DeleteEvent(ctx, event string) (*DeletedObject, error)` | `DELETE /events/{id}` |

`event` is the definition's ID or name. `SendEvent` takes exactly one of `ContactID`, `Email` or `SegmentID`.

```go
_, err := client.CreateEvent(ctx, &paubox.CreateEventRequest{
    Name: "plan_upgraded", Schema: map[string]string{"plan": "string", "seats": "number"},
})
_, err = client.SendEvent(ctx, &paubox.SendEventRequest{
    Event: "plan_upgraded", Email: "jane@example.com",
    Payload: map[string]any{"plan": "pro", "seats": 5},
})
```

### Broadcasts

| Method | Route |
|---|---|
| `ListBroadcasts(ctx, *ListBroadcastsParams) (*List[BroadcastSummary], error)` | `GET /broadcasts` (filter: `Status`) |
| `CreateBroadcast(ctx, *CreateBroadcastRequest) (*ObjectRef, error)` | `POST /broadcasts` (always a draft) |
| `GetBroadcastMetrics(ctx, *BroadcastMetricsParams) (*Metrics, error)` | `GET /broadcasts/metrics` |
| `GetBroadcast(ctx, id string) (*Broadcast, error)` | `GET /broadcasts/{id}` |
| `UpdateBroadcast(ctx, id string, *UpdateBroadcastRequest) (*ObjectRef, error)` | `PATCH /broadcasts/{id}` |
| `DeleteBroadcast(ctx, id string) (*DeletedObject, error)` | `DELETE /broadcasts/{id}` |
| `DuplicateBroadcast(ctx, id string) (*ObjectRef, error)` | `POST /broadcasts/{id}/duplicate` |
| `GetBroadcastAudience(ctx, id string) (*BroadcastAudience, error)` | `GET /broadcasts/{id}/audience` |
| `PreviewBroadcast(ctx, id string, *PreviewBroadcastRequest) (*RenderedEmail, error)` | `POST /broadcasts/{id}/preview` |
| `SendTestBroadcast(ctx, id string, *TestBroadcastRequest) (*TestBroadcastResult, error)` | `POST /broadcasts/{id}/test` |
| `SendBroadcast(ctx, id string, *SendBroadcastRequest) (*BroadcastStatus, error)` | `POST /broadcasts/{id}/send` |
| `CancelBroadcast(ctx, id string) (*BroadcastStatus, error)` | `POST /broadcasts/{id}/cancel` |
| `ListBroadcastRecipients(ctx, id, recipientType string, *ListBroadcastRecipientsParams) (*List[BroadcastRecipient], error)` | `GET /broadcasts/{id}/recipients?type=` (`recipientType` is required: `sent`, `delivered`, `delivery_delayed`, `opened`, `clicked`, `bounced`, `complained`, `unsubscribed`, `suppressed`, `failed` or `canceled`) |
| `ListBroadcastClickedLinks(ctx, id string, *ListParams) (*List[ClickedLink], error)` | `GET /broadcasts/{id}/clicked-links` |

Sending is always a three-step flow: create a draft, check the audience, then send. `SendBroadcastRequest.ScheduledAt` takes an RFC 3339 time or `"in <n> minutes|hours|days"`; leave it empty, or pass a nil request, to send now. Metrics params embed `MetricsParams` (`StartDate`, `EndDate`, `Timezone`, `Granularity`, `Metrics`, `Dimensions`).

```go
draft, err := client.CreateBroadcast(ctx, &paubox.CreateBroadcastRequest{
    Name: paubox.Ptr("October update"), SegmentID: seg.ID, TopicID: paubox.Ptr(topic.ID),
    From: "news@example.com", Subject: "What is new in October",
    HTML: paubox.Ptr(`<p>Hi {{contact.first_name}}</p><a href="{{{unsubscribe_url}}}">Unsubscribe</a>`),
})
audience, err := client.GetBroadcastAudience(ctx, draft.ID)
status, err := client.SendBroadcast(ctx, draft.ID, &paubox.SendBroadcastRequest{
    ScheduledAt:             "in 2 hours",
    ExpectedRecipientsCount: paubox.Ptr(audience.RecipientsCount),
})
metrics, err := client.GetBroadcastMetrics(ctx, &paubox.BroadcastMetricsParams{
    BroadcastIDs: []string{draft.ID},
})
bounced, err := client.ListBroadcastRecipients(ctx, draft.ID, "bounced", nil)
```

A draft holds either inline content or a template, never both. To switch a template-based draft to inline HTML, clear `TemplateID` in the same update:

```go
_, err = client.UpdateBroadcast(ctx, draft.ID, &paubox.UpdateBroadcastRequest{
    TemplateID: paubox.Null[string](),
    HTML:       paubox.Value("<p>Hi {{contact.first_name}}</p>"),
})
```

### Automations

| Method | Route |
|---|---|
| `ListAutomations(ctx, *ListAutomationsParams) (*List[AutomationSummary], error)` | `GET /automations` (filter: `Status`) |
| `CreateAutomation(ctx, *CreateAutomationRequest) (*ObjectRef, error)` | `POST /automations` (always disabled) |
| `GetAutomationMetrics(ctx, *AutomationMetricsParams) (*Metrics, error)` | `GET /automations/metrics` |
| `GetAutomation(ctx, id string) (*Automation, error)` | `GET /automations/{id}` |
| `UpdateAutomation(ctx, id string, *UpdateAutomationRequest) (*ObjectRef, error)` | `PATCH /automations/{id}` |
| `DeleteAutomation(ctx, id string) (*DeletedObject, error)` | `DELETE /automations/{id}` |
| `DuplicateAutomation(ctx, id string) (*ObjectRef, error)` | `POST /automations/{id}/duplicate` |
| `StopAutomation(ctx, id string, *StopAutomationRequest) (*AutomationStatus, error)` | `POST /automations/{id}/stop` |
| `ListAutomationRuns(ctx, id string, *ListAutomationRunsParams) (*List[AutomationRunSummary], error)` | `GET /automations/{id}/runs` (filters: `Status`, `ContactID`) |
| `GetAutomationRun(ctx, id, runID string) (*AutomationRun, error)` | `GET /automations/{id}/runs/{run_id}` |

An automation is a list of keyed `AutomationStep`s (`Key`, `Type`, `Config map[string]any`) joined by `AutomationConnection`s. Enable it with `UpdateAutomation` and `Status: paubox.Ptr("enabled")`.

```go
auto, err := client.CreateAutomation(ctx, &paubox.CreateAutomationRequest{
    Name: "Upgrade follow-up",
    Steps: []paubox.AutomationStep{
        {Key: "start", Type: "trigger", Config: map[string]any{"event_name": "plan_upgraded"}},
        {Key: "wait", Type: "delay", Config: map[string]any{"duration": "1 day"}},
        {Key: "follow_up", Type: "send_email", Config: map[string]any{
            "template": map[string]any{"id": templateID}, "from": "news@example.com",
        }},
    },
    Connections: []paubox.AutomationConnection{
        {From: "start", To: "wait", Type: "default"},
        {From: "wait", To: "follow_up", Type: "default"},
    },
})
_, err = client.UpdateAutomation(ctx, auto.ID, &paubox.UpdateAutomationRequest{Status: paubox.Ptr("enabled")})
```

### Exports and audit log

| Method | Route |
|---|---|
| `ListExports(ctx, *ListParams) (*List[Export], error)` | `GET /exports` |
| `CreateExport(ctx, *CreateExportRequest) (*Export, error)` | `POST /exports` |
| `GetExport(ctx, id string) (*Export, error)` | `GET /exports/{id}` |
| `ListAuditLog(ctx, *ListAuditLogParams) (*List[AuditEntry], error)` | `GET /audit-log` (filters: `ActorType`, `ActorID`, `Action`, `ResourceType`, `ResourceID`, `ResourceName`, `StartDate`, `EndDate`) |

```go
export, err := client.CreateExport(ctx, &paubox.CreateExportRequest{Type: "contacts", SegmentID: seg.ID})
// Poll until export.Status is "completed", then download *export.DownloadURL (valid 15 minutes).
export, err = client.GetExport(ctx, export.ID)
```

### Settings

| Method | Route |
|---|---|
| `GetSettings(ctx) (*Settings, error)` | `GET /settings` |
| `UpdateSettings(ctx, *UpdateSettingsRequest) (*Settings, error)` | `PATCH /settings` |

Sending a broadcast and enabling an automation both need `Business.PhysicalAddress` to be set.

`UpdateSettingsRequest` takes its own section types (`BusinessUpdate`, `SendingUpdate`, `UnsubscribePageUpdate`, `AutoPauseUpdate`), so the read-only `UnsubscribePage.LogoURL` from `GetSettings` is never sent back.

```go
_, err := client.UpdateSettings(ctx, &paubox.UpdateSettingsRequest{
    Business: &paubox.BusinessUpdate{
        CompanyName:     paubox.Value("Example Health"),
        PhysicalAddress: paubox.Value("1 Main St, San Francisco, CA 94105"),
    },
    UnsubscribePage: &paubox.UnsubscribePageUpdate{Description: paubox.Null[string]()},
})
```

### Versioned templates and template folders

These are the Email API's versioned templates, which broadcasts and automations send. They are separate from the Handlebars [dynamic templates](#dynamic-templates) above, which is why their methods are named `*EmailTemplate*`.

| Method | Route |
|---|---|
| `ListEmailTemplates(ctx, *ListEmailTemplatesParams) (*List[EmailTemplateSummary], error)` | `GET /templates` (filter: `FolderID`) |
| `CreateEmailTemplate(ctx, *CreateEmailTemplateRequest) (*EmailTemplate, error)` | `POST /templates` |
| `GetEmailTemplate(ctx, template string) (*EmailTemplate, error)` | `GET /templates/{template}` |
| `UpdateEmailTemplate(ctx, template string, *UpdateEmailTemplateRequest) (*EmailTemplate, error)` | `PATCH /templates/{template}` |
| `DeleteEmailTemplate(ctx, template string) (*DeletedObject, error)` | `DELETE /templates/{template}` |
| `PublishEmailTemplate(ctx, template string) (*EmailTemplate, error)` | `POST /templates/{template}/publish` |
| `DuplicateEmailTemplate(ctx, template string) (*EmailTemplate, error)` | `POST /templates/{template}/duplicate` |
| `RenderEmailTemplate(ctx, template string, *RenderEmailTemplateRequest) (*RenderedEmailTemplate, error)` | `POST /templates/{template}/render` |
| `RevertEmailTemplate(ctx, template, versionID string) (*EmailTemplate, error)` | `POST /templates/{template}/revert` |
| `ListEmailTemplateVersions(ctx, template string, *ListParams) (*List[EmailTemplateVersionSummary], error)` | `GET /templates/{template}/versions` |
| `GetEmailTemplateVersion(ctx, template, versionID string) (*EmailTemplateVersion, error)` | `GET /templates/{template}/versions/{version_id}` |
| `ListTemplateFolders(ctx, *ListParams) (*List[TemplateFolder], error)` | `GET /template-folders` |
| `CreateTemplateFolder(ctx, *TemplateFolderRequest) (*TemplateFolder, error)` | `POST /template-folders` |
| `GetTemplateFolder(ctx, id string) (*TemplateFolder, error)` | `GET /template-folders/{id}` |
| `UpdateTemplateFolder(ctx, id string, *TemplateFolderRequest) (*TemplateFolder, error)` | `PATCH /template-folders/{id}` |
| `DeleteTemplateFolder(ctx, id string) (*DeletedObject, error)` | `DELETE /template-folders/{id}` |

`template` is the template's ID or alias.

```go
tmpl, err := client.CreateEmailTemplate(ctx, &paubox.CreateEmailTemplateRequest{
    Name: "Welcome", Alias: paubox.Ptr("welcome"), Subject: paubox.Ptr("Welcome!"),
    HTML: "<p>Hi {{name}}</p>",
})
tmpl, err = client.PublishEmailTemplate(ctx, "welcome")
rendered, err := client.RenderEmailTemplate(ctx, "welcome", &paubox.RenderEmailTemplateRequest{
    Variables: map[string]any{"name": "Jane"},
})

// Take the template out of its folder.
tmpl, err = client.UpdateEmailTemplate(ctx, "welcome", &paubox.UpdateEmailTemplateRequest{
    FolderID: paubox.Null[string](),
})
```

### Suppressions

| Method | Route |
|---|---|
| `ListSuppressions(ctx, *ListSuppressionsParams) (*List[Suppression], error)` | `GET /suppressions` (filters: `Origin`, `Reason`) |
| `CreateSuppression(ctx, *CreateSuppressionRequest) (*Suppression, error)` | `POST /suppressions` |
| `GetSuppression(ctx, suppression string) (*Suppression, error)` | `GET /suppressions/{suppression}` |
| `DeleteSuppression(ctx, suppression string) (*DeletedObject, error)` | `DELETE /suppressions/{suppression}` |
| `AddSuppressions(ctx, emails []string) (*AddSuppressionsResponse, error)` | `POST /suppressions/batch/add` |
| `RemoveSuppressions(ctx, *RemoveSuppressionsRequest) (*RemoveSuppressionsResponse, error)` | `POST /suppressions/batch/remove` |

`suppression` is the suppression's ID or email address. The suppression list is checked on every send.

```go
_, err := client.AddSuppressions(ctx, []string{"a@example.com", "b@example.com"})
_, err = client.RemoveSuppressions(ctx, &paubox.RemoveSuppressionsRequest{Emails: []string{"a@example.com"}})
```

### Not covered

- Brands (`/brands`) aren't published at the public base URL.
- The unsubscribe page logo upload (`PUT` and `DELETE /settings/unsubscribe_page/logo`) isn't available yet.

---

## Paubox Webhooks

Webhook subscriptions use a dedicated client against the Paubox webhooks service. Endpoints authenticate with a **scoped API key** sent as `Authorization: Bearer <key>` — the same scheme as Forms, and a different one from the Email API's `Token token=`. Endpoint IDs are UUID strings.

> **Breaking change in v2.** These five methods previously existed on the Email `*Client` and targeted the legacy Email API at `/v1/email/webhook_endpoints` with **integer** IDs. They now live on `*WebhooksClient`, target the webhooks service, and take **UUID string** IDs. Move the calls to a client built with `NewWebhooks`.

### `NewWebhooks`

```go
func NewWebhooks(apiKey string, opts ...WebhooksOption) (*WebhooksClient, error)
```

Creates a new webhooks client. Unlike `NewForms`, an empty or whitespace-only key is an error — every endpoint here is authenticated, so there is no public-only mode.

```go
hooks, err := paubox.NewWebhooks("your-scoped-api-key")
```

Which events a key may subscribe to is decided by its scopes. Subscribing to an event the key is not scoped for returns `403`; an unrecognised event returns `422`.

**Available events**

| Event | Fires when |
| --- | --- |
| `forms.submission.created` | A form submission is received |
| `api_mail_log_delivered` | An Email API message is delivered |
| `api_mail_log_opened` | A delivered message is opened |
| `api_mail_log_temporary_failure` | Delivery fails temporarily |
| `api_mail_log_permanent_failure` | Delivery fails permanently |
| `email.inbound.received` | Inbound mail is received |

The four Email API events keep their legacy `api_mail_log_` names, so a receiver written
against the old Email API webhooks keeps working unchanged. Note these are the names on
the wire: `delivered` or `failed` on their own are rejected as unknown.

The SDK does not check these names. The catalog lives in the service, so an event added
later works here without upgrading the SDK.

### Webhooks options

| Option | Description |
|---|---|
| `WithWebhooksBaseURL(url string)` | Override the base URL (trailing slash trimmed). Default `https://api.paubox.com/v1/webhooks`. |
| `WithWebhooksHTTPClient(hc *http.Client)` | Replace the default HTTP client. Caller is responsible for TLS ≥ 1.2 and not setting `InsecureSkipVerify`. |
| `WithWebhooksTimeout(d time.Duration)` | Set the per-request timeout on the default HTTP client. Ignored if `WithWebhooksHTTPClient` is also used. |
| `WithWebhooksRetry(cfg RetryConfig)` | Configure retry behaviour. GET/DELETE retry on 429/5xx; POST/PATCH are not retried unless `RetryNonIdempotent` is true. |
| `WithWebhooksUserAgent(ua string)` | Prepend a custom token to the `User-Agent` header. |

---

### `ListWebhookEndpoints`

```go
func (c *WebhooksClient) ListWebhookEndpoints(ctx context.Context, params *ListWebhookEndpointsParams) (*WebhookEndpointList, error)
```

Returns the endpoints this key can act on. Endpoints carrying an event the key is not scoped for are filtered out by the service. Pass `nil` for defaults.

`PageInfo.Count` is the **total** number of matching endpoints, not the length of the returned page.

### `CreateWebhookEndpoint`

```go
func (c *WebhooksClient) CreateWebhookEndpoint(ctx context.Context, req *CreateWebhookEndpointRequest) (*CreatedWebhookEndpoint, error)
```

Subscribes a URL to one or more events. `TargetURL` must be an `https` URL resolving to a publicly routable address.

The result carries `SigningSecret`, which **the service returns only here**. Store it on receipt — it is absent from `GetWebhookEndpoint` and `ListWebhookEndpoints`, and a lost secret means replacing the endpoint.

```go
created, err := hooks.CreateWebhookEndpoint(ctx, &paubox.CreateWebhookEndpointRequest{
    TargetURL: "https://hooks.example.com/paubox",
    Events:    []string{"forms.submission.created"},
})
// created.SigningSecret — persist this now
```

Event names are **not** validated client-side: the catalog is owned by the service and grows without an SDK release.

### `GetWebhookEndpoint`

```go
func (c *WebhooksClient) GetWebhookEndpoint(ctx context.Context, id string) (*WebhookEndpoint, error)
```

A malformed UUID and another tenant's ID both return `404` with the same message — the service gives no existence oracle, so the two are not distinguishable.

### `UpdateWebhookEndpoint`

```go
func (c *WebhooksClient) UpdateWebhookEndpoint(ctx context.Context, id string, req *UpdateWebhookEndpointRequest) (*WebhookEndpoint, error)
```

Partial update — only the fields set on `req` are sent. `Status` accepts `"active"` or `"disabled"`.

```go
_, err := hooks.UpdateWebhookEndpoint(ctx, id, &paubox.UpdateWebhookEndpointRequest{
    Status: paubox.Ptr("disabled"),
})
```

### `DeleteWebhookEndpoint`

```go
func (c *WebhooksClient) DeleteWebhookEndpoint(ctx context.Context, id string) error
```

Removes an endpoint, stopping every event on it. The service answers `204` with no body.

### Webhook types

| Type | Notes |
|---|---|
| `WebhookEndpoint` | `ID` (UUID string), `TargetURL`, `Status`, `Events`, `CreatedAt`, `UpdatedAt`. Timestamps are RFC 3339 with microsecond precision and a `+00:00` offset, kept as strings. |
| `CreatedWebhookEndpoint` | Embeds `WebhookEndpoint` and adds `SigningSecret`. |
| `CreateWebhookEndpointRequest` | `TargetURL`, `Events`. |
| `UpdateWebhookEndpointRequest` | `TargetURL`, `Status`, `Events` — all pointers, all optional. |
| `WebhookEndpointList` | `Data` plus `PageInfo{Count, Items}`. |
| `ListWebhookEndpointsParams` | `Page`, `Items` — both optional pointers. |

### Webhook errors

Errors arrive as `{"message": "..."}` and are returned as `*PauboxError`, matching on the usual sentinels (`ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`). Note a duplicate `target_url` is **`422`, not `409`**.

---

## Paubox Forms

The Forms API uses a dedicated client. Protected endpoints authenticate with a **scoped API key** carrying the `forms` scope, sent as `Authorization: Bearer <key>` — a different scheme from the Email API's `Token token=` header. Form and submission IDs are UUID strings.

### `NewForms`

```go
func NewForms(apiKey string, opts ...FormsOption) (*FormsClient, error)
```

Creates a new Forms client. `apiKey` may be empty (or whitespace-only, which is treated as empty): that yields a **public-only client** on which only `GetPublicForm` and `SubmitForm` work — every protected method fails fast with an error before any request is sent.

```go
forms, err := paubox.NewForms("your-scoped-api-key")
public, err := paubox.NewForms("") // public endpoints only
```

Defaults match the Email client: 30 s timeout, TLS 1.2 minimum, same retry policy.

### Forms options

| Option | Description |
|---|---|
| `WithFormsBaseURL(url string)` | Override the Forms base URL (trailing slash trimmed). Default `https://api.paubox.com/v1/forms` — service routes are appended verbatim, assuming the production gateway forwards the remaining path unchanged. Point at e.g. `http://localhost:3000` for a local Forms service. |
| `WithFormsHTTPClient(hc *http.Client)` | Replace the default HTTP client. Caller is responsible for TLS ≥ 1.2 and not setting `InsecureSkipVerify`. |
| `WithFormsTimeout(d time.Duration)` | Set the per-request timeout on the default HTTP client. Ignored if `WithFormsHTTPClient` is also used. |
| `WithFormsRetry(cfg RetryConfig)` | Configure retry behaviour (same `RetryConfig` as the Email client). GET/DELETE retry on 429/5xx; POST/PUT are not retried unless `RetryNonIdempotent` is true. |
| `WithFormsUserAgent(ua string)` | Prepend a custom token to the `User-Agent` header. The SDK identifier is always appended. |

---

### `ListForms`

```go
func (c *FormsClient) ListForms(ctx context.Context, params *ListFormsParams) (*ListFormsResponse, error)
```

Lists forms visible to the API key's customer. `params` may be nil for the server defaults (page 1, 50 items, ordered by `created_at` descending). `GET /api/forms`

**`ListFormsParams`** (zero values are omitted from the query string)

| Field | Type | Query param | Description |
|---|---|---|---|
| `CustomerID` | `int` | `customer_id` | Filter by customer. |
| `FormID` | `string` | `form_id` | Filter to a single form. |
| `Search` | `string` | `search` | Matches title/description (LIKE). |
| `Order` | `string` | `order` | `"asc"` or `"desc"` (server default `desc`). |
| `OrderBy` | `string` | `order_by` | Allowlisted server-side: `title`, `updated_at`, `submission_count`; default `created_at`. |
| `Archived` | `*bool` | `archived` | Filter by archived state. Use `paubox.Ptr`. |
| `Active` | `*bool` | `active` | Filter by active state. Use `paubox.Ptr`. |
| `Page` | `int` | `page` | 1-based page number. |
| `Items` | `int` | `items` | Page size. Server caps at 100, default 50. |

**`ListFormsResponse`**

| Field | Type | Description |
|---|---|---|
| `Results` | `[]Form` | The current page of forms. |
| `PageInfo` | `FormPageInfo` | Pagination metadata: `Count` (`int64`, total matches), `Pages`, `Page`, `Items`. |

---

### `CreateForm`

```go
func (c *FormsClient) CreateForm(ctx context.Context, req *CreateFormRequest) (*CreateFormResponse, error)
```

Creates a new form and returns its UUID. `POST /api/forms`

**`CreateFormRequest`**

| Field | Type | Required | Description |
|---|---|---|---|
| `Title` | `string` | ✅ | Form title. |
| `CustomerID` | `int` | ✅ | Owning customer ID (> 0). |
| `FormJSON` | `json.RawMessage` | ✅ | Form-builder JSON definition. |
| `Version` | `int` | | Required by the API; the SDK defaults 0 → 1. |
| `Description` | `string` | | Form description. |
| `FormHTML` | `string` | | Rendered HTML for the form. |
| `FormCSS` | `string` | | Custom CSS. |
| `Recipient` | `string` | | Comma-separated notification recipient emails. |
| `Signable` | `bool` | | Enable signature support. |
| `SignatureConfirmationLabel` | `string` | | Label for the signature confirmation checkbox. |
| `SubscriptionListID` | `string` | | Legacy Paubox Marketing subscription list to link (see below). |
| `Type` | `string` | | Form type (e.g. `"marketing_form"`). |
| `Active` | `bool` | | Whether the form accepts submissions. |
| `SubmissionCount` | `int` | | Seeds the submission counter. |

`SubscriptionListID` links a form to a legacy Paubox Marketing subscription list. The Forms service still honours it for forms already linked that way, but new forms should be linked to a Marketing segment in the Email API with `POST https://api.paubox.com/v1/email/segments/{segment_id}/forms` (body `{"form_id": "..."}`).

**`CreateFormResponse`**

| Field | Type | Description |
|---|---|---|
| `ID` | `string` | The new form's UUID. |

---

### `GetForm`

```go
func (c *FormsClient) GetForm(ctx context.Context, id string) (*Form, error)
```

Retrieves a single form by UUID. The SDK unwraps the API's `{"data": {…}}` envelope. `GET /api/forms/{id}`

---

### `UpdateForm`

```go
func (c *FormsClient) UpdateForm(ctx context.Context, id string, req *UpdateFormRequest) (*UpdateFormResponse, error)
```

Applies a partial update. PATCH-style semantics: nil pointer fields (and a nil `FormJSON`) are omitted from the request and left unchanged on the server — use `paubox.Ptr` to set fields inline. `PUT /api/forms/{id}`

**`UpdateFormRequest`**

| Field | Type | Description |
|---|---|---|
| `Title` | `*string` | New title. |
| `Description` | `*string` | New description. |
| `FormJSON` | `json.RawMessage` | New form-builder JSON definition. |
| `VanityURL` | `*string` | New vanity URL slug. |
| `Recipient` | `*string` | New comma-separated notification recipient list. |
| `Active` | `*bool` | Toggle whether the form accepts submissions. |
| `SubscriptionListID` | `*string` | New linked legacy Paubox Marketing subscription list. |

**`UpdateFormResponse`**

| Field | Type | Description |
|---|---|---|
| `Detail` | `string` | Human-readable result message. |
| `FormID` | `string` | UUID of the updated form. |

---

### `ArchiveForm` / `UnarchiveForm`

```go
func (c *FormsClient) ArchiveForm(ctx context.Context, id string) (*FormActionResponse, error)
func (c *FormsClient) UnarchiveForm(ctx context.Context, id string) (*FormActionResponse, error)
```

Archiving also deactivates the form; unarchiving does **not** reactivate it (toggle `Active` via `UpdateForm`). `POST /api/forms/{id}/archive`, `POST /api/forms/{id}/unarchive`

**`FormActionResponse`**

| Field | Type | Description |
|---|---|---|
| `Detail` | `string` | Human-readable result message. |

---

### `CopyForm`

```go
func (c *FormsClient) CopyForm(ctx context.Context, req *CopyFormRequest) (*Form, error)
```

Duplicates an existing form under a new title and returns the new `Form` (bare object, no envelope). The copy starts with a fresh submission counter and no vanity URL. `POST /api/forms/copy`

**`CopyFormRequest`**

| Field | Type | Required | Description |
|---|---|---|---|
| `FormID` | `string` | ✅ | UUID of the form to copy. |
| `Title` | `string` | ✅ | Title for the copy. |

---

### `GetFormStats`

```go
func (c *FormsClient) GetFormStats(ctx context.Context, params *FormStatsParams) (*FormStats, error)
```

Retrieves aggregate form statistics. `params` may be nil, scoping the stats to the API key's customer; set `FormStatsParams.CustomerID` to query another customer. `GET /api/forms/stats`

**`FormStats`**

| Field | Type | Description |
|---|---|---|
| `ActiveFormCount` | `int64` | Number of active forms. |
| `TotalSubmissionCount` | `int64` | All-time submission count. |
| `SubmissionsLast7Days` | `int64` | Submissions over the last 7 days. |

---

### `GetPublicForm` (public — no API key required)

```go
func (c *FormsClient) GetPublicForm(ctx context.Context, formID string) (*Form, error)
```

Retrieves the public definition of an active form. Works on a keyless client. Returns 404 (`ErrNotFound`) when the form is inactive, archived, or deleted. `GET /public/form_data/{formID}`

---

### `SubmitForm` (public — no API key required)

```go
func (c *FormsClient) SubmitForm(ctx context.Context, formID string, req *SubmitFormRequest) error
```

Submits a filled-out form. Works on a keyless client. A successful submission returns nil (the service responds 201 with an empty body). `POST /api/forms/{formID}/submissions`

**`SubmitFormRequest`**

| Field | Type | Required | Description |
|---|---|---|---|
| `FormData` | `map[string]any` | ✅ | Submitted field values keyed by the form's slugified field names. Sent as a real JSON object — do not pre-encode. |
| `Attachments` | `[]FormSubmissionAttachment` | | Optional file attachments. |

**`FormSubmissionAttachment`**

| Field | Type | Required | Description |
|---|---|---|---|
| `Name` | `string` | ✅ | Filename. |
| `Content` | `[]byte` | ✅ | Raw file bytes. The SDK base64-encodes them on the wire. |

---

### `ListFormSubmissions`

```go
func (c *FormsClient) ListFormSubmissions(ctx context.Context, formID string, params *ListFormSubmissionsParams) (*ListFormSubmissionsResponse, error)
```

Lists a form's submissions. `params` may be nil for the server defaults. `GET /api/forms/{formID}/submissions`

**`ListFormSubmissionsParams`** (zero values are omitted from the query string)

| Field | Type | Query param | Description |
|---|---|---|---|
| `SubmissionID` | `string` | `submission_id` | Filter to one submission. |
| `OrderBy` | `string` | `order_by` | Allowlisted server-side: `submitter_email`; default `created_at`. |
| `Order` | `string` | `order` | `"asc"` or `"desc"`. |
| `Page` | `int` | `page` | 1-based page number. |
| `Items` | `int` | `items` | Page size. Server caps at 100. |

**`ListFormSubmissionsResponse`**

| Field | Type | Description |
|---|---|---|
| `Data` | `[]FormSubmission` | The current page of submissions. |
| `Total` | `int64` | Total number of matching submissions. |
| `Page` | `int` | Current (1-based) page number. |
| `Items` | `int` | Page size used. |

**`FormSubmission`**

| Field | Type | Description |
|---|---|---|
| `ID` | `string` | Submission UUID. |
| `FormID` | `string` | UUID of the submitted form. |
| `FormData` | `string` | **JSON-encoded string** of the submitted fields (the server re-serializes the payload). Unmarshal it yourself to access individual fields. |
| `StorageType` | `string` | Where the payload is stored. |
| `StorageURL` | `*string` | Storage location URL, when present. |
| `SubmitterEmail` | `*string` | Submitter's email, when captured. |
| `Recipients` | `*string` | Comma-separated notification recipients used, when present. |
| `Attachment` | `*string` | Stored attachment reference, when present. |
| `AttachmentName` | `*string` | Attachment filename, when present. |
| `AttachmentURL` | `*string` | Attachment download URL, when present. |
| `AttachmentType` | `*string` | Attachment content type, when present. |
| `CreatedAt` | `time.Time` | When the submission was received. |

---

### Submission exports

```go
func (c *FormsClient) ExportFormSubmissionsCSV(ctx context.Context, formID string) ([]byte, error)
func (c *FormsClient) ExportFormSubmissionCSV(ctx context.Context, formID, submissionID string) ([]byte, error)
func (c *FormsClient) ExportFormSubmissionPDF(ctx context.Context, formID, submissionID string) ([]byte, error)
```

Return the raw exported file bytes. The bytes may contain PHI — handle and store them accordingly.

| Method | Endpoint |
|---|---|
| `ExportFormSubmissionsCSV` | `GET /api/forms/{formID}/submissions/submission-csv` |
| `ExportFormSubmissionCSV` | `GET /api/forms/{formID}/submissions/submission-csv/{submissionID}` |
| `ExportFormSubmissionPDF` | `GET /api/forms/{formID}/submissions/{submissionID}/submission-pdf` |

---

**`Form`** (returned by `GetForm`, `CopyForm`, `GetPublicForm`, and in `ListFormsResponse.Results`)

| Field | Type | Description |
|---|---|---|
| `ID` | `string` | Form UUID. |
| `Title` | `string` | Display title. |
| `Description` | `*string` | Optional description. |
| `FormHTML` | `*string` | Rendered HTML, when present. |
| `FormJSON` | `json.RawMessage` | Arbitrary form-builder JSON definition. |
| `FormCSS` | `*string` | Custom CSS, when present. |
| `VanityURL` | `*string` | Vanity URL slug, when set. |
| `Version` | `int` | Form definition version. |
| `Active` | `bool` | Whether the form accepts submissions. |
| `CustomerID` | `int` | Owning Paubox customer ID. |
| `OldFormID` | `*int` | Legacy form ID, when migrated. |
| `CreatedAt` / `UpdatedAt` | `time.Time` | Creation / last-update timestamps. |
| `Recipient` | `*string` | Comma-separated notification recipients, when configured. |
| `Signable` | `bool` | Whether the form supports signatures. |
| `SignatureConfirmationLabel` | `*string` | Signature confirmation checkbox label, when configured. |
| `SubmissionCount` | `int` | Number of submissions received. |
| `Type` | `*string` | Form type (e.g. `"marketing_form"`), when set. |
| `SubscriptionListID` | `*string` | Linked legacy Paubox Marketing subscription list, when set. |
| `Deleted` | `bool` | Whether the form is soft-deleted. |
| `Archived` | `bool` | Whether the form is archived. |

---

## Errors

All API errors — from both the Email `Client` and the `FormsClient` — are returned as `*PauboxError`. Use `errors.Is` with sentinels to match by HTTP status, or `errors.As` to access the full detail. The services use different error envelopes on the wire: `{"errors":[…]}` for the original Email endpoints, `{"statusCode","name","message"}` for [contacts, segments, broadcasts and the rest of that section](#contacts-segments-broadcasts-and-automations), and `{"message":"…"}` for Forms. `/templates`, `/template-folders` and `/suppressions` use both: `{"statusCode","name","message"}` for most errors, but `{"errors":[…]}` with status 401 when the key is bad or the account is inactive. The SDK normalises all of them into the same type.

```go
var apiErr *paubox.PauboxError
if errors.As(err, &apiErr) {
    fmt.Printf("HTTP %d: %s — %s (request-id: %s)\n",
        apiErr.StatusCode, apiErr.Title, apiErr.Details, apiErr.RequestID)
}

if errors.Is(err, paubox.ErrUnauthorized) {
    // rotate API key
}
```

**`PauboxError` fields**

| Field | Type | Description |
|---|---|---|
| `StatusCode` | `int` | HTTP status code. |
| `Code` | `string` | Application-level error code from the API. For `{"statusCode","name","message"}` errors this is the `name`, e.g. `"not_found"`, `"conflict"` or `"validation_error"`; switch on it rather than on `Title`. For `{"errors":[…]}` errors it is the first error's numeric `code` as a string, e.g. `"401"`. |
| `Title` | `string` | Short error summary: the `message` for `{"statusCode","name","message"}` errors, the first error's `title` for `{"errors":[…]}`. |
| `Details` | `string` | Extended error description: the first error's `details` for `{"errors":[…]}`; empty for `{"statusCode","name","message"}`. |
| `RequestID` | `string` | `X-Request-Id` header value. Include when contacting support. |
| `Raw` | `[]byte` | Unmodified response body for debugging. Never logged by the SDK. |

**Sentinel errors**

| Sentinel | HTTP status |
|---|---|
| `ErrBadRequest` | 400 |
| `ErrUnauthorized` | 401 |
| `ErrForbidden` | 403 |
| `ErrNotFound` | 404 |
| `ErrRateLimit` | 429 |
| `ErrServerError` | 500 |

---

## Utilities

### `Ptr`

```go
func Ptr[T any](v T) *T
```

Returns a pointer to `v`. Convenience helper for setting optional pointer-typed fields inline:

```go
Content: paubox.MessageContent{
    PlainText: paubox.Ptr("Hello!"),
    HTML:      paubox.Ptr("<p>Hello!</p>"),
}
```

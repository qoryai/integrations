package contracts

import "encoding/json"

// The codes of an [ApplicationRefusal] that this contract adds to those of every signed
// request. The code unavailable, status 503, has no constant.
const (
	// ApplicationNotFound, status 404, refuses a call when the workspace, the process or
	// the work item does not exist, and a start when the application may not start the
	// process: one answer for all.
	ApplicationNotFound = "not_found"
	// ApplicationInputInvalid, status 400, refuses a start whose input breaks its schema or
	// is over a limit.
	ApplicationInputInvalid = "input_invalid"
	// ApplicationEditInvalid, status 400, refuses an answer with an edit of an output that
	// cannot be edited, or whose content breaks the schema of the output or is over 1 MiB.
	ApplicationEditInvalid = "edit_invalid"
	// ApplicationPersonUnknown, status 403, refuses a start without a person, and a call
	// whose person is no active member of the organisation or cannot open the workspace.
	ApplicationPersonUnknown = "person_unknown"
	// ApplicationForbidden, status 403, refuses [ApplicationRequestChanges] after a member
	// took back the permission to start the process: it would start a new run.
	ApplicationForbidden = "forbidden"
	// ApplicationLimitReached, status 409, refuses a start when none of the day is left.
	ApplicationLimitReached = "limit_reached"
	// ApplicationWorkItemClosed, status 409, refuses an answer or a close of a work item
	// that is done or closed. After a close, it means that there is nothing left to do.
	ApplicationWorkItemClosed = "work_item_closed"
	// ApplicationChanged, status 409, refuses an answer when the state is no longer the one
	// of Seen, or the work item does not wait for the application.
	ApplicationChanged = "changed"
)

// ApplicationProcesses is the body of the signed 200 answer to GET
// /v1/application/processes, application/v1 processes.schema.json: what the application
// may start. A nil Processes is written as the empty list.
type ApplicationProcesses struct {
	Version   int                  `json:"version,case:strict"`
	Processes []ApplicationProcess `json:"processes,case:strict"`
}

// MarshalJSON writes p, with a nil Processes as the empty list, which the schema accepts,
// in place of null, which fails the schema.
func (p ApplicationProcesses) MarshalJSON() ([]byte, error) {
	type plain ApplicationProcesses
	if p.Processes == nil {
		p.Processes = []ApplicationProcess{}
	}
	return json.Marshal(plain(p))
}

// ApplicationProcess is a process that the application may start in a workspace. The same
// process id can be in several workspaces.
type ApplicationProcess struct {
	Organisation ApplicationNamed `json:"organisation,case:strict"`
	Workspace    ApplicationNamed `json:"workspace,case:strict"`
	Process      ApplicationNamed `json:"process,case:strict"`
	Input        ApplicationInput `json:"input,case:strict"`
	Limit        ApplicationLimit `json:"limit,case:strict"`
}

// ApplicationNamed is the id of an organisation, a workspace, a process or a stage, and its
// name for display.
type ApplicationNamed struct {
	ID   string `json:"id,case:strict"`
	Name string `json:"name,case:strict"`
}

// ApplicationInput is the input that a start of an [ApplicationProcess] needs. JSONSchema is
// the JSON Schema that Input of the [ApplicationStart] follows. Title is for people, and Type
// is not.
type ApplicationInput struct {
	Type       string          `json:"type,case:strict"`
	Title      string          `json:"title,case:strict"`
	JSONSchema json.RawMessage `json:"json_schema,case:strict"`
}

// ApplicationLimit is how many work items the application may start a day with an
// [ApplicationProcess], and how many are left until ResetsAt, the next midnight in UTC.
type ApplicationLimit struct {
	PerDay   int64  `json:"per_day,case:strict"`
	Left     int64  `json:"left,case:strict"`
	ResetsAt string `json:"resets_at,case:strict"`
}

// ApplicationStart is the body of the signed POST /v1/application/work-items, application/v1
// start.schema.json: the application starts a work item. Reference is the application's name
// for the task: a start with a Reference used before returns the work item that exists.
// Person is the person's id in Qory: a start without it is refused with
// [ApplicationPersonUnknown].
type ApplicationStart struct {
	Version   int             `json:"version,case:strict"`
	Time      string          `json:"time,case:strict"`
	Workspace string          `json:"workspace,case:strict"`
	Process   string          `json:"process,case:strict"`
	Reference string          `json:"reference,case:strict"`
	Title     string          `json:"title,case:strict"`
	URL       string          `json:"url,case:strict"`
	Input     json.RawMessage `json:"input,case:strict"`
	Person    string          `json:"person,omitempty,case:strict"`
}

// ApplicationStartAnswer is the body of the signed answer to POST /v1/application/work-items,
// application/v1 start-answer.schema.json: 201 for a work item that the request started, 200
// for the one that has the same reference.
type ApplicationStartAnswer struct {
	Version  int                        `json:"version,case:strict"`
	WorkItem ApplicationStartedWorkItem `json:"work_item,case:strict"`
}

// ApplicationStartedWorkItem is the work item of an [ApplicationStartAnswer]. URL is its page
// in Qory Apiary.
type ApplicationStartedWorkItem struct {
	ID     string `json:"id,case:strict"`
	Number int64  `json:"number,case:strict"`
	URL    string `json:"url,case:strict"`
}

// The states of a work item in an [ApplicationChange] and an [ApplicationWorkItem]. A reader
// accepts another one.
const (
	// ApplicationWorking: the work goes on in Qory.
	ApplicationWorking = "working"
	// ApplicationWaiting: the work item waits at the application's gate for an answer.
	ApplicationWaiting = "waiting"
	// ApplicationStopped: a problem that a member solves in Qory Apiary.
	ApplicationStopped = "stopped"
	// ApplicationDone: the process ended, and the outputs are the result.
	ApplicationDone = "done"
	// ApplicationClosed: the work item was closed before its process ended.
	ApplicationClosed = "closed"
)

// ApplicationChanges is the body of the signed 200 answer to GET
// /v1/application/work-items/changes, application/v1 changes.schema.json: the entries after
// the cursor of the request, oldest first. Cursor is after of the next request. A nil Entries
// is written as the empty list.
type ApplicationChanges struct {
	Version int                 `json:"version,case:strict"`
	Entries []ApplicationChange `json:"entries,case:strict"`
	Cursor  string              `json:"cursor,case:strict"`
}

// MarshalJSON writes c, with a nil Entries as the empty list, which the schema accepts, in
// place of null, which fails the schema.
func (c ApplicationChanges) MarshalJSON() ([]byte, error) {
	type plain ApplicationChanges
	if c.Entries == nil {
		c.Entries = []ApplicationChange{}
	}
	return json.Marshal(plain(c))
}

// ApplicationChange is one entry of [ApplicationChanges]: the work item is in State since At.
// The newest entry of a work item has its state. Organisation is the organisation's id.
type ApplicationChange struct {
	Organisation string `json:"organisation,case:strict"`
	WorkItemID   string `json:"work_item_id,case:strict"`
	Reference    string `json:"reference,case:strict"`
	State        string `json:"state,case:strict"`
	At           string `json:"at,case:strict"`
}

// ApplicationWorkItem is the body of the signed 200 answer to GET
// /v1/application/work-items/<work_item_id>, application/v1 work-item.schema.json. URL is the
// work item's page in Qory Apiary. Stage is nil when the work item is in no stage. A nil
// Outputs is written as the empty list.
type ApplicationWorkItem struct {
	Version      int                 `json:"version,case:strict"`
	Organisation string              `json:"organisation,case:strict"`
	WorkItemID   string              `json:"work_item_id,case:strict"`
	Reference    string              `json:"reference,case:strict"`
	State        string              `json:"state,case:strict"`
	At           string              `json:"at,case:strict"`
	Title        string              `json:"title,case:strict"`
	URL          string              `json:"url,case:strict"`
	Stage        *ApplicationNamed   `json:"stage,omitempty,case:strict"`
	Outputs      []ApplicationOutput `json:"outputs,case:strict"`
	// Seen is a mark of what the application's gate shows, set exactly in the state
	// [ApplicationWaiting]. The application sends it back in [ApplicationAnswer], unchanged.
	Seen string `json:"seen,omitempty,case:strict"`
}

// MarshalJSON writes w, with a nil Outputs as the empty list, which the schema accepts, in
// place of null, which fails the schema.
func (w ApplicationWorkItem) MarshalJSON() ([]byte, error) {
	type plain ApplicationWorkItem
	if w.Outputs == nil {
		w.Outputs = []ApplicationOutput{}
	}
	return json.Marshal(plain(w))
}

// ApplicationOutput is the newest version of an output of an [ApplicationWorkItem]. VersionID
// and Filename of a file are in the address of the call that reads the file, GET
// /v1/application/work-items/<work_item_id>/artifacts/<version_id>/files/<filename>. Title is
// for people. Name and Type are not.
type ApplicationOutput struct {
	Name      string             `json:"name,case:strict"`
	Type      string             `json:"type,case:strict"`
	Title     string             `json:"title,case:strict"`
	VersionID string             `json:"version_id,case:strict"`
	Files     []MemberOutputFile `json:"files,case:strict"`
}

// The values of [ApplicationAnswer] Decision.
const (
	// ApplicationApprove: the work item goes on.
	ApplicationApprove = "approve"
	// ApplicationRequestChanges: the stage starts again and reads Comment.
	ApplicationRequestChanges = "request_changes"
)

// ApplicationAnswer is the body of the signed POST
// /v1/application/work-items/<work_item_id>/answer, application/v1 answer.schema.json: the
// decision of a person at the application's gate. Seen is Seen of the [ApplicationWorkItem],
// and Person is the person's id in Qory. Success is a signed 204 with no body, also for the
// answer that counted, sent again with the same Seen, Person and Decision.
type ApplicationAnswer struct {
	Version  int    `json:"version,case:strict"`
	Time     string `json:"time,case:strict"`
	Seen     string `json:"seen,case:strict"`
	Person   string `json:"person,case:strict"`
	Decision string `json:"decision,case:strict"`
	// Comment is what to change, set exactly with [ApplicationRequestChanges].
	Comment string `json:"comment,omitempty,case:strict"`
	// Edits are the outputs that the person changed, only with [ApplicationApprove].
	Edits []ApplicationEdit `json:"edits,omitempty,case:strict"`
}

// ApplicationEdit is an output that the person changed, one that has one file of text or
// JSON. Name is Name of the [ApplicationOutput], and Content is the whole new content of the
// file.
type ApplicationEdit struct {
	Name    string `json:"name,case:strict"`
	Content string `json:"content,case:strict"`
}

// ApplicationClose is the body of the signed POST
// /v1/application/work-items/<work_item_id>/close, application/v1 close.schema.json: the
// application no longer needs the work item. Success is a signed 204 with no body. Person is
// the person's id in Qory, and empty when no person closed the task.
type ApplicationClose struct {
	Version int    `json:"version,case:strict"`
	Time    string `json:"time,case:strict"`
	Person  string `json:"person,omitempty,case:strict"`
}

// ApplicationSigningKeys is the body of the unsigned 200 answer to GET
// /.well-known/qory-signing-keys, application/v1 signing-keys.schema.json: the public keys
// under which Qory Apiary signs its answers to an application.
type ApplicationSigningKeys struct {
	Keys []ApplicationSigningKey `json:"keys,case:strict"`
}

// ApplicationSigningKey is an Ed25519 public key as a JSON Web Key. X is the public key, and
// KID is its fingerprint.
type ApplicationSigningKey struct {
	KTY string `json:"kty,case:strict"`
	CRV string `json:"crv,case:strict"`
	Alg string `json:"alg,omitempty,case:strict"`
	Use string `json:"use,omitempty,case:strict"`
	KID string `json:"kid,case:strict"`
	X   string `json:"x,case:strict"`
}

// ApplicationRefusal is the body of a refusal of each signed call of the application
// contract, application/v1 refusal.schema.json.
type ApplicationRefusal struct {
	Error string `json:"error,case:strict"`
	// At is the first place that breaks the schema, a JSON Pointer into Input or into Content
	// of the edit, and "" for the whole of it. It is set only with [ApplicationInputInvalid]
	// and [ApplicationEditInvalid], and nil when there is no place.
	At *string `json:"at,omitempty,case:strict"`
	// Output is Name of the [ApplicationEdit] that is refused, with [ApplicationEditInvalid].
	Output string `json:"output,omitempty,case:strict"`
	// ResetsAt is when the application can start again, with [ApplicationLimitReached].
	ResetsAt string `json:"resets_at,omitempty,case:strict"`
}

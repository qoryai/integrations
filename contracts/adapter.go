package contracts

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"
)

// Version is the document format of integration/v1 and provisioner/v1: every request
// body of both contracts contains it, and so do the change feed's answer, the claim
// answer, the connect pass's payload and the setup pass's payload.
// It is 1 for as long as those contracts are v1. For integration/v1, a change that
// breaks a reader is a new contract, integration/v2, not a new Version inside v1.
const Version = 1

// Revision is the integration contract's revision, which X-Qory-Contract-Version
// contains as a decimal integer. It counts additions alone: each addition to
// integration/v1 raises it. Additions made before revision 1 is released are part of
// revision 1. A change that breaks a reader is a new contract, integration/v2, not a
// new revision.
const Revision = 1

// ConnectDomain is the first line of the message a connect pass's signature covers: the
// domain line, a line feed, then the payload bytes.
const ConnectDomain = "qory-connect-ed25519-v1"

// SetupDomain is the first line of the message a setup pass's signature covers: the
// domain line, a line feed, then the payload bytes. It keeps a connect pass from
// verifying as a setup pass, and a setup pass from verifying as a connect pass.
const SetupDomain = "qory-setup-ed25519-v1"

// ConnectReturnDomain is the first line of the message a connect return's signature
// covers: the domain line, a line feed, then the payload bytes. It keeps the
// signature from verifying as a request's signature, a connect pass's or a setup
// pass's.
const ConnectReturnDomain = "qory-connect-return-ed25519-v1"

// CallDomain is the first line of the message a call's signature covers, [Call.Message]:
// Qory Apiary signs a call to the adapter with its server key over it. It keeps a call's
// signature from verifying as a request's, an answer's, a pass's or a connect return's.
const CallDomain = "qory-call-ed25519-v1"

// CallAnswerDomain is the first line of the message the signature of an answer to a call
// covers, [CallAnswer.Message]: the adapter signs it with its access key. It keeps that
// signature from verifying as a request's, an answer's, a call's or a connect return's.
const CallAnswerDomain = "qory-call-answer-ed25519-v1"

// HeaderAdapterID is the header of a call that contains the adapter id Qory Apiary
// enrolled the adapter as, na_ and 16 characters.
const HeaderAdapterID = "X-Qory-Adapter-Id"

// ErrCallMethod is the error of a call whose method is not POST, the one method a call
// has.
var ErrCallMethod = errors.New("a call is a POST, and no other method")

// Call is one call of Qory Apiary to the adapter, as its signature covers it. The message
// is six lines joined by a line feed, with none after the last: [CallDomain], the adapter
// id, the instance id, the method in upper case, the call's path as given in its schema,
// such as resolve, and the raw body.
type Call struct {
	AdapterID  string
	InstanceID string
	Method     string
	Path       string
	Body       []byte
}

// Message returns the bytes the call's signature covers, or [ErrCallMethod] for a method
// other than POST.
func (c Call) Message() ([]byte, error) {
	method := strings.ToUpper(c.Method)
	if method != http.MethodPost {
		return nil, ErrCallMethod
	}
	var b bytes.Buffer
	b.WriteString(CallDomain + "\n" + c.AdapterID + "\n" + c.InstanceID + "\n" + method + "\n" + c.Path + "\n")
	b.Write(c.Body)
	return b.Bytes(), nil
}

// CallAnswer is the adapter's answer to a call, as its signature covers it: four lines
// joined by a line feed, with none after the last: [CallAnswerDomain], the status as three
// decimal digits, the call's X-Qory-Signature-Ed25519 exactly as sent, and the lower-case
// hex SHA-256 of the body. The third line binds the answer to the call it answers.
type CallAnswer struct {
	Status        int
	CallSignature string
	Body          []byte
}

// Message returns the four lines the answer's signature covers.
func (a CallAnswer) Message() []byte {
	sum := sha256.Sum256(a.Body)
	return []byte(CallAnswerDomain + "\n" + fmt.Sprintf("%03d", a.Status) + "\n" + a.CallSignature + "\n" +
		hex.EncodeToString(sum[:]))
}

// ConnectPassMaxLength is the most characters a connect pass has, whole.
const ConnectPassMaxLength = 1024

// SetupPassMaxLength is the most characters a setup pass has, whole, as many as a
// connect pass has.
const SetupPassMaxLength = 1024

// MaxRequest is the most bytes a request's body has; Qory Apiary refuses a larger
// one, 413.
const MaxRequest = 1 << 20

// TimeLayout is how every time of the adapter's requests and answers is written: RFC
// 3339 in UTC with whole seconds.
const TimeLayout = "2006-01-02T15:04:05Z"

// FormatTime writes a moment in the form the documents use, [TimeLayout], in UTC.
func FormatTime(t time.Time) string { return t.UTC().Format(TimeLayout) }

// Adapter is the body of POST /v1/adapter, adapter.schema.json, which an adapter sends
// each time it starts, and again once it is set up at its source. SetupURL is set only
// while the adapter is not set up at its source; empty, the start-up has no setup_url,
// and Qory Apiary shows no setup step. CallURL is the base address at which Qory Apiary
// calls the adapter, whose path ends with /; empty, the start-up has no call_url, and
// Qory Apiary makes no call to the adapter. Description is the document `<program>
// describe` prints for the adapter's program, description.schema.json, sent whole: the
// same JSON document, which json.Marshal writes compacted and with <, > and & escaped. A
// nil Description marshals as null, which adapter.schema.json refuses.
type Adapter struct {
	Version     int             `json:"version,case:strict"`
	Time        string          `json:"time,case:strict"`
	ConnectURL  string          `json:"connect_url,case:strict"`
	SetupURL    string          `json:"setup_url,omitempty,case:strict"`
	CallURL     string          `json:"call_url,omitempty,case:strict"`
	Sync        Sync            `json:"sync,case:strict"`
	Description json.RawMessage `json:"description,case:strict"`
	// MustUnderstand lists the members of the body that Qory Apiary must understand, as
	// JSON Pointers counted from the body: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// Sync is how often an adapter pulls changes from the source, in seconds, and whether
// it sends the source's changes as they happen.
type Sync struct {
	DefaultInterval int  `json:"default_interval,case:strict"`
	MinimumInterval int  `json:"minimum_interval,case:strict"`
	SendsChanges    bool `json:"sends_changes,case:strict"`
}

// SourceCollections is the body of POST /v1/source-collections,
// source-collections.schema.json: one part of the listing of the collections the
// adapter reaches through the connection ConnectionID. A nil Collections marshals as an
// empty list.
type SourceCollections struct {
	Version      int          `json:"version,case:strict"`
	Time         string       `json:"time,case:strict"`
	ConnectionID string       `json:"connection_id,case:strict"`
	Collections  []Collection `json:"collections,case:strict"`
	Listing      Listing      `json:"listing,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// MarshalJSON writes the document, a nil Collections as an empty list.
func (s SourceCollections) MarshalJSON() ([]byte, error) {
	type plain SourceCollections
	if s.Collections == nil {
		s.Collections = []Collection{}
	}
	return json.Marshal(plain(s))
}

// Collection is a place at the source that items are listed from. GrantRef is the
// grant_ref of the grant under the same connection that covers the collection, as the
// adapter reports it in a [Grant]. EnvironmentRef is an id of the collection's
// environment definition, as the adapter reads it: it changes whenever that definition
// changes; empty, the collection has none. For a git repository it is the git object id
// of the tree .devcontainer at the head of the default branch, or of the blob
// .devcontainer.json when there is no such tree; for any other collection it is
// whatever id the adapter uses. DefaultRef is the ref that the collection's change
// requests merge into when they name no base: for a repository, its default branch;
// empty, none is known. Qory Apiary never lets a run write to a change request
// whose write path equals it. Items points to false while the collection
// has no items; nil, the collection has items whenever its source does.
type Collection struct {
	Ref            string  `json:"ref,case:strict"`
	URL            string  `json:"url,case:strict"`
	Title          string  `json:"title,case:strict"`
	GrantRef       string  `json:"grant_ref,case:strict"`
	Target         *Target `json:"target,omitempty,case:strict"`
	EnvironmentRef string  `json:"environment_ref,omitempty,case:strict"`
	DefaultRef     string  `json:"default_ref,omitempty,case:strict"`
	Items          *bool   `json:"items,omitempty,case:strict"`
}

// Target is where a change would go: the Collection, the ref of one of the adapter's
// collections, and its Address, nil when the place has none.
type Target struct {
	Collection string         `json:"collection,case:strict"`
	Address    *TargetAddress `json:"address,omitempty,case:strict"`
}

// Destination is one place that a workspace works on. Target is the place as the
// adapter wrote it, and ID is Qory Apiary's id of that place: tg_ and 16 characters.
// $defs.destination in the definitions schema defines it.
type Destination struct {
	ID     string `json:"id,case:strict"`
	Target Target `json:"target,case:strict"`
}

// TargetAddress is the address of a place on a system: a host name and a path on it.
type TargetAddress struct {
	System string `json:"system,case:strict"`
	Path   string `json:"path,case:strict"`
}

// Listing is one part of a listing of the source.
type Listing struct {
	ID        string `json:"id,case:strict"`
	Part      int    `json:"part,case:strict"`
	StartedAt string `json:"started_at,case:strict"`
	Complete  bool   `json:"complete,case:strict"`
}

// SourceItems is the body of POST /v1/source-items, source-items.schema.json: items of
// one collection, an event of 1 to 100 items when Listing is nil, and a listing's part
// of 0 to 100 otherwise. A nil Items marshals as an empty list.
type SourceItems struct {
	Version       int      `json:"version,case:strict"`
	Time          string   `json:"time,case:strict"`
	CollectionRef string   `json:"collection_ref,case:strict"`
	Items         []Item   `json:"items,case:strict"`
	Listing       *Listing `json:"listing,omitempty,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// MarshalJSON writes the document, a nil Items as an empty list.
func (s SourceItems) MarshalJSON() ([]byte, error) {
	type plain SourceItems
	if s.Items == nil {
		s.Items = []Item{}
	}
	return json.Marshal(plain(s))
}

// ChangesSeen is the body of POST /v1/changes-seen, changes-seen.schema.json: the change
// requests of one collection that the adapter of the change's system sees, an event of 1
// to 100 changes when Listing is nil, and a listing's part of 0 to 100 otherwise. The
// adapter decides no link to a work item. The newest Time for a ref of a collection
// replaces what Qory Apiary holds for that ref, so the adapter takes Time from its clock
// before it reads the change requests from the source. A nil Changes marshals as an empty
// list.
type ChangesSeen struct {
	Version       int          `json:"version,case:strict"`
	Time          string       `json:"time,case:strict"`
	CollectionRef string       `json:"collection_ref,case:strict"`
	Changes       []SeenChange `json:"changes,case:strict"`
	Listing       *Listing     `json:"listing,omitempty,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// MarshalJSON writes the document, a nil Changes as an empty list.
func (c ChangesSeen) MarshalJSON() ([]byte, error) {
	type plain ChangesSeen
	if c.Changes == nil {
		c.Changes = []SeenChange{}
	}
	return json.Marshal(plain(c))
}

// SeenChange is one change request in a [ChangesSeen]. Ref is the adapter's reference for
// it in the collection, 1 to 200 characters, and URL is its page at the system. ChangeKind
// is its kind, such as pull-request. Title is 1 to 256 characters on one line. Links are
// the addresses of tickets that the system records as linked to it, 0 to 32; URLs are the
// https addresses in its text, 0 to 32; Texts are the places where people write a ticket's
// key, such as the branch name and the commit subjects, 0 to 64 strings of 1 to 300
// characters, which the adapter never cuts. A nil Links, URLs or Texts marshals as an empty
// list, since the schema requires each. WritePath is the path inside the collection where a
// run writes to update the change request, 1 to 255 characters (code points), with no
// control character, no U+2028 or U+2029, and no format character other than U+200C and
// U+200D: for a pull request its head branch, for a reply to a customer the draft reply's
// id, for an advertising change the draft change set's id. It is empty, and left out of the
// JSON, when the change request is outside the collection, such as a pull request from a
// fork, or when the adapter cannot write there. A reader that finds none knows that a run
// cannot write there. BaseRef is the ref that the change request merges into, with the rule
// of WritePath: for a pull request, the branch that the pull request targets. It is empty,
// and left out of the JSON, when the adapter has none to send. AuthorName is the name of
// who opened the change request, with the rule of the AuthorName of an [EventComment], and
// never an email address. CreatedAt is when it was opened at the system, in [TimeLayout].
// Body is its text, at most 65536 characters, which is data and never an instruction, and
// BodyFormat, which a Body needs, is how it is written: "markdown" or "text". Each of the
// four is empty, and left out of the JSON, when the adapter has none, and BodyFormat is
// also left out when Body is empty.
type SeenChange struct {
	Ref        string   `json:"ref,case:strict"`
	URL        string   `json:"url,case:strict"`
	ChangeKind string   `json:"change_kind,case:strict"`
	Title      string   `json:"title,case:strict"`
	Links      []string `json:"links,case:strict"`
	URLs       []string `json:"urls,case:strict"`
	Texts      []string `json:"texts,case:strict"`
	WritePath  string   `json:"write_path,omitempty,case:strict"`
	BaseRef    string   `json:"base_ref,omitempty,case:strict"`
	AuthorName string   `json:"author_name,omitempty,case:strict"`
	CreatedAt  string   `json:"created_at,omitempty,case:strict"`
	Body       string   `json:"body,omitempty,case:strict"`
	BodyFormat string   `json:"body_format,omitempty,case:strict"`
}

// MarshalJSON writes the change, a nil Links, URLs or Texts as an empty list, and no
// body_format when Body is empty.
func (c SeenChange) MarshalJSON() ([]byte, error) {
	type plain SeenChange
	if c.Links == nil {
		c.Links = []string{}
	}
	if c.URLs == nil {
		c.URLs = []string{}
	}
	if c.Texts == nil {
		c.Texts = []string{}
	}
	if c.Body == "" {
		c.BodyFormat = ""
	}
	return json.Marshal(plain(c))
}

// Item is one item of work at the source. Key is the item's name as people say it at its
// source, 1 to 64 characters, shown as text, such as #1231; empty, the adapter gives none.
// It is short within its collection, unless the source role of the adapter's description has
// keys_unique: true, and then it names one item among all the source's collections, such as
// SHOP-12. A reader matches a key against the text of a change request only when the source
// declares keys_unique, and then by the rules in README.md, the section How Qory Apiary
// links a change request to a work item; otherwise it never compares or parses a key.
// A nil Labels marshals as an empty list, and a nil StateReason as null. Truncated lists
// the fields the adapter cut to fit the contract's limits: "title", "body" or "filed_by.name", cut
// at a code-point boundary, or "labels", some cut to 100 characters or those past the
// 100th left out; nil, the adapter cut none.
type Item struct {
	Ref          string   `json:"ref,case:strict"`
	URL          string   `json:"url,case:strict"`
	Key          string   `json:"key,omitempty,case:strict"`
	Type         string   `json:"type,omitempty,case:strict"`
	Title        string   `json:"title,case:strict"`
	Body         string   `json:"body,case:strict"`
	BodyFormat   string   `json:"body_format,case:strict"`
	FiledBy      Person   `json:"filed_by,case:strict"`
	Labels       []string `json:"labels,case:strict"`
	State        string   `json:"state,case:strict"`
	StateReason  *string  `json:"state_reason,case:strict"`
	CommentCount int      `json:"comment_count,case:strict"`
	CreatedAt    string   `json:"created_at,case:strict"`
	UpdatedAt    string   `json:"updated_at,case:strict"`
	Target       *Target  `json:"target,omitempty,case:strict"`
	Truncated    []string `json:"truncated,omitempty,case:strict"`
}

// MarshalJSON writes the item, a nil Labels as an empty list.
func (i Item) MarshalJSON() ([]byte, error) {
	type plain Item
	if i.Labels == nil {
		i.Labels = []string{}
	}
	return json.Marshal(plain(i))
}

// Person is who wrote something at the source: a display name, and Kind "person" or
// "automation".
type Person struct {
	Name string `json:"name,case:strict"`
	Kind string `json:"kind,case:strict"`
}

// SourceItemComments is the body of POST /v1/source-items/comments,
// source-item-comments.schema.json: comments of one item, 1 to 100, or 0 to 100 with
// Complete. A nil Comments marshals as an empty list.
type SourceItemComments struct {
	Version  int               `json:"version,case:strict"`
	Time     string            `json:"time,case:strict"`
	ItemRef  string            `json:"item_ref,case:strict"`
	Comments []Comment         `json:"comments,case:strict"`
	Complete *CommentsComplete `json:"complete,omitempty,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// MarshalJSON writes the document, a nil Comments as an empty list.
func (s SourceItemComments) MarshalJSON() ([]byte, error) {
	type plain SourceItemComments
	if s.Comments == nil {
		s.Comments = []Comment{}
	}
	return json.Marshal(plain(s))
}

// Comment is one comment on an item; Deleted marks one deleted at the source.
// Truncated lists the text fields the adapter cut at a code-point boundary to fit the
// contract's limit, "body" or "author.name"; nil, the adapter cut none. CommentID is set
// only on the comment the adapter posted for the comment entry with CommentID;
// Qory Apiary matches the sent comment to the comment it stored by that id. Empty, the
// comment has no comment_id member.
type Comment struct {
	Ref        string   `json:"ref,case:strict"`
	URL        string   `json:"url,case:strict"`
	CommentID  string   `json:"comment_id,omitempty,case:strict"`
	Author     Person   `json:"author,case:strict"`
	Body       string   `json:"body,case:strict"`
	BodyFormat string   `json:"body_format,case:strict"`
	CreatedAt  string   `json:"created_at,case:strict"`
	UpdatedAt  string   `json:"updated_at,case:strict"`
	Deleted    bool     `json:"deleted,omitempty,case:strict"`
	Truncated  []string `json:"truncated,omitempty,case:strict"`
}

// CommentsComplete is present when a request's comments are all of the item's
// comments, read from Since.
type CommentsComplete struct {
	Since string `json:"since,case:strict"`
}

// SourcesDisconnect is the body of POST /v1/sources/disconnect,
// sources-disconnect.schema.json: the adapter no longer reaches the collection
// CollectionRef through the connection ConnectionID.
type SourcesDisconnect struct {
	Version       int    `json:"version,case:strict"`
	Time          string `json:"time,case:strict"`
	ConnectionID  string `json:"connection_id,case:strict"`
	CollectionRef string `json:"collection_ref,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// ConnectionsDisconnect is the body of POST /v1/connections/disconnect,
// connections-disconnect.schema.json: the source no longer grants the connection
// ConnectionID access.
type ConnectionsDisconnect struct {
	Version      int    `json:"version,case:strict"`
	Time         string `json:"time,case:strict"`
	ConnectionID string `json:"connection_id,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// Changes is the body of the answer to GET /v1/work-items/changes, changes.schema.json:
// the entries of the adapter's change feed after a cursor. A nil Changes marshals as an
// empty list.
type Changes struct {
	Version  int      `json:"version,case:strict"`
	Revision int      `json:"revision,case:strict"`
	Cursor   string   `json:"cursor,case:strict"`
	Changes  []Change `json:"changes,case:strict"`
}

// MarshalJSON writes the document, a nil Changes as an empty list.
func (c Changes) MarshalJSON() ([]byte, error) {
	type plain Changes
	if c.Changes == nil {
		c.Changes = []Change{}
	}
	return json.Marshal(plain(c))
}

// The kinds of a change feed's entries.
const (
	ChangeWorkItem   = "work_item"
	ChangeComment    = "comment"
	ChangeCollection = "collection"
	ChangeGrant      = "grant"
	ChangeSync       = "sync"
	// ChangeRequest is the kind of an entry for a change request that a run stored, for
	// one target.
	ChangeRequest = "change_request"
)

// Change is one entry of the change feed, of the kind set in Kind. A work_item entry has
// WorkItemID, Ref, Status "taken_in" or "undone", and URL; a comment entry is a
// comment a person wrote in Qory Apiary, which the adapter posts on the item Ref, and has
// CommentID, Ref, AuthorName and Body; a collection entry has CollectionRef and Status
// "linked" or "unlinked"; a grant entry has ConnectionID, GrantRef and Status "linked" or
// "unlinked"; a sync entry has Interval, nil for the adapter's declared default; a
// change_request entry, written for each target of each change request version that a run
// stores, has ChangeRequestID, ChangeKind, Target, Ref (the item's ref, empty when the work
// item came from no item), Title, Text, Previous (nil on the first entry of the first
// version, and on an entry that follows a change request that was accepted or closed), Data,
// the part that the artifact type of ChangeKind defines, which marshals as {} when nil,
// Verification (nil when Qory Apiary has no outcome to report), and HandedOver.
// HandedOver is false when the change request is still being worked on and
// true when it is handed over for people to review, and it marshals when it is false.
//
// Qory Apiary may write the entry of a version again, later in the feed, when only
// HandedOver or Verification changed, and only after it has the reply or the failure
// report of the entry before it. While it waits, a fact that changes more than once is
// written once, with its newest value, and not at all when that value equals the last one
// written. The entry written again has the same ChangeRequestID, Target, Title, Text and
// Data, and its Previous has the Title of the entry before it and the newest Address that
// the adapter reported for this change request, from any earlier entry.
//
// A change_request entry marshals with the members of its kind alone. A reader skips
// and acknowledges an entry whose Kind its revision does not define, and applies nothing
// of it.
//
// AuthorName is plain text, and Qory Apiary sends it as it is, with no escaping. The
// adapter writes it as plain text: it escapes each character or sequence that the format
// of the source's comments would read as markup, as a mention, or as a link. For a source
// whose comments are Markdown, that includes an @ at the start of a word, a code fence,
// leading spaces, the start of an HTML comment, and a sequence that the source turns into
// a link, such as a reference to another item (ABC-123, #123) or a commit id. The escaped
// name, the other 22 characters of the first line, the two line breaks after it, and the
// mark with any line break before it are at most 536 characters together: the room that
// Body, at most 65000 characters, leaves of the 65536 characters of a comment.
type Change struct {
	Kind          string `json:"kind,case:strict"`
	WorkItemID    string `json:"work_item_id,omitempty,case:strict"`
	Ref           string `json:"ref,omitempty,case:strict"`
	CollectionRef string `json:"collection_ref,omitempty,case:strict"`
	ConnectionID  string `json:"connection_id,omitempty,case:strict"`
	GrantRef      string `json:"grant_ref,omitempty,case:strict"`
	Status        string `json:"status,omitempty,case:strict"`
	URL           string `json:"url,omitempty,case:strict"`
	Interval      *int   `json:"interval,omitempty,case:strict"`
	CommentID     string `json:"comment_id,omitempty,case:strict"`
	AuthorName    string `json:"author_name,omitempty,case:strict"`
	Body          string `json:"body,omitempty,case:strict"`

	ChangeRequestID string          `json:"change_request_id,omitempty,case:strict"`
	ChangeKind      string          `json:"change_kind,omitempty,case:strict"`
	Target          *Target         `json:"target,omitempty,case:strict"`
	Title           string          `json:"title,omitempty,case:strict"`
	Text            string          `json:"text,omitempty,case:strict"`
	Previous        *ChangePrevious `json:"previous,omitempty,case:strict"`
	Data            json.RawMessage `json:"data,omitempty,case:strict"`

	// HandedOver is a member of a change_request entry only. It is false when the change
	// request is still being worked on, and true when it is handed over for people to
	// review. The adapter applies the fact by the rules of its system, and the contract
	// names no state of any system. A change_request entry marshals it when it is false
	// too, because the schema requires it.
	HandedOver bool `json:"handed_over,case:strict"`

	// Verification is a member of a change_request entry only. It is nil when Qory Apiary
	// has no outcome to report, and the adapter then leaves the outcome in its comment as
	// it is.
	Verification *ChangeVerification `json:"verification,omitempty,case:strict"`

	// MustUnderstand lists the members of the entry that the adapter must understand, as
	// JSON Pointers counted from the entry: see [CheckChangeMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// ChangeAddress is where a change is at its target: URL, the address of the change, and
// Ref, the reference that the target gives it, such as #34 for a pull request, the number as
// the system shows it, empty when the target gives none.
type ChangeAddress struct {
	URL string `json:"url,case:strict"`
	Ref string `json:"ref,omitempty,case:strict"`
}

// ChangePrevious is the entry before a change_request entry for a target, as the entry
// has it: the previous version of the change request or, for an entry written again, the
// entry that it repeats. Title is that of the entry before this one, and is empty when that
// entry had none. Address is the newest address that the adapter reported for this change
// request, from any earlier entry, and is nil when the adapter reported none for it. A
// Change marshals Previous only when it has a member, since the schema refuses an empty
// previous. A Change has no Previous on an entry that follows a change request that was
// accepted or closed: the adapter makes a new change request at the target.
type ChangePrevious struct {
	Title   string         `json:"title,omitempty,case:strict"`
	Address *ChangeAddress `json:"address,omitempty,case:strict"`
}

// The states of a [VerifiedCriterion].
const (
	CriterionMet    = "met"
	CriterionNotMet = "not_met"
)

// The kinds of a [CriterionProof]. ProofRecord is any proof other than a picture or a film,
// such as the page of the verification in Qory Apiary.
const (
	ProofPicture = "picture"
	ProofFilm    = "film"
	ProofRecord  = "record"
)

// ChangeVerification is the outcome of checking a change request against the acceptance
// criteria of its work item. Version is the exact version of the target that was checked,
// such as a commit for a repository. URL is the work item's page in Qory Apiary, https, or
// http to a loopback address only. Criteria has at least one entry. LookAt is what a person
// looks at before they accept the work, at most 6 sentences on one line each; it is left out
// when nil and marshals as [] when empty.
//
// The adapter keeps one comment with the outcome in Verification on the change request at
// the target, and edits that comment when the outcome changes. An entry without Verification
// leaves the outcome in the comment as it is. When the change request at the target has
// changed since Version, also by a person, the comment says that newer changes have not been
// verified. The adapter never reports this comment back as a work item event.
type ChangeVerification struct {
	Version  string              `json:"version,case:strict"`
	URL      string              `json:"url,case:strict"`
	Criteria []VerifiedCriterion `json:"criteria,case:strict"`
	LookAt   []string            `json:"look_at,omitzero,case:strict"`
}

// VerifiedCriterion is one acceptance criterion: its Text, plain text that may have line
// breaks, its State, [CriterionMet] or [CriterionNotMet], and its Proof, possibly none:
// the adapter then writes no link for the criterion. A nil Proof marshals as an empty list.
type VerifiedCriterion struct {
	Text  string           `json:"text,case:strict"`
	State string           `json:"state,case:strict"`
	Proof []CriterionProof `json:"proof,case:strict"`
}

// MarshalJSON writes the criterion, a nil Proof as an empty list.
func (c VerifiedCriterion) MarshalJSON() ([]byte, error) {
	type plain VerifiedCriterion
	if c.Proof == nil {
		c.Proof = []CriterionProof{}
	}
	return json.Marshal(plain(c))
}

// CriterionProof is the address of what shows the result of a criterion, by the rule of the
// URL of a [ChangeVerification], and its Kind, [ProofPicture], [ProofFilm] or [ProofRecord].
type CriterionProof struct {
	URL  string `json:"url,case:strict"`
	Kind string `json:"kind,case:strict"`
}

// The members of each kind of entry, as the schema defines them. MarshalJSON writes them,
// and [CheckChangeMustUnderstand] resolves a pointer through them.
type (
	workItemEntry struct {
		Kind           string   `json:"kind,case:strict"`
		WorkItemID     string   `json:"work_item_id,case:strict"`
		Ref            string   `json:"ref,case:strict"`
		Status         string   `json:"status,case:strict"`
		URL            string   `json:"url,case:strict"`
		MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
	}
	commentEntry struct {
		Kind           string   `json:"kind,case:strict"`
		CommentID      string   `json:"comment_id,case:strict"`
		Ref            string   `json:"ref,case:strict"`
		AuthorName     string   `json:"author_name,case:strict"`
		Body           string   `json:"body,case:strict"`
		MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
	}
	collectionEntry struct {
		Kind           string   `json:"kind,case:strict"`
		CollectionRef  string   `json:"collection_ref,case:strict"`
		Status         string   `json:"status,case:strict"`
		MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
	}
	grantEntry struct {
		Kind           string   `json:"kind,case:strict"`
		ConnectionID   string   `json:"connection_id,case:strict"`
		GrantRef       string   `json:"grant_ref,case:strict"`
		Status         string   `json:"status,case:strict"`
		MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
	}
	syncEntry struct {
		Kind           string   `json:"kind,case:strict"`
		Interval       *int     `json:"interval,case:strict"`
		MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
	}
	changeRequestEntry struct {
		Kind            string              `json:"kind,case:strict"`
		ChangeRequestID string              `json:"change_request_id,case:strict"`
		ChangeKind      string              `json:"change_kind,case:strict"`
		Target          *Target             `json:"target,case:strict"`
		Ref             string              `json:"ref,omitempty,case:strict"`
		Title           string              `json:"title,case:strict"`
		Text            string              `json:"text,case:strict"`
		HandedOver      bool                `json:"handed_over,case:strict"`
		Previous        *ChangePrevious     `json:"previous,omitempty,case:strict"`
		Verification    *ChangeVerification `json:"verification,omitempty,case:strict"`
		Data            json.RawMessage     `json:"data,case:strict"`
		MustUnderstand  []string            `json:"must_understand,omitempty,case:strict"`
	}
)

// entryTypes are the types of the entries of each kind that the feed defines.
var entryTypes = map[string]reflect.Type{
	ChangeWorkItem:   reflect.TypeFor[workItemEntry](),
	ChangeComment:    reflect.TypeFor[commentEntry](),
	ChangeCollection: reflect.TypeFor[collectionEntry](),
	ChangeGrant:      reflect.TypeFor[grantEntry](),
	ChangeSync:       reflect.TypeFor[syncEntry](),
	ChangeRequest:    reflect.TypeFor[changeRequestEntry](),
}

// CheckChangeMustUnderstand reports whether an adapter that implements this revision of
// the contract can apply the feed entry, the JSON object entry.
//
// It returns nil when the entry has no must_understand. It also returns nil when the entry
// lists only pointers to members that the kind of the entry defines, as
// [CheckMustUnderstand] reads them. It returns an error when the entry lists a pointer to a
// member that its kind does not define. It also returns an error when this revision does
// not define the kind.
//
// Every pointer below data passes, because the artifact type of change_kind defines data.
// The adapter checks that pointer against the artifact type.
//
// An adapter that gets an error skips the entry and acknowledges it: it moves its cursor
// past the entry. For a change_request entry, the adapter reports the entry failed, with
// Reason "refused" and the text of the error as Detail. That text starts with what to do.
// It has no control character and at most 1000 characters, because it writes the pointer
// escaped and cut.
func CheckChangeMustUnderstand(entry []byte) error {
	var head struct {
		Kind string `json:"kind,case:strict"`
	}
	if err := json.Unmarshal(entry, &head); err != nil {
		return fmt.Errorf("read the entry as a JSON object: %w", err)
	}
	t, ok := entryTypes[head.Kind]
	if !ok {
		return fmt.Errorf("skip the entry and acknowledge it: this revision of the contract defines no kind %q", head.Kind)
	}
	p, err := unmetPointer(entry, reflect.New(t).Interface())
	if err != nil {
		return err
	}
	if p != "" {
		// The text is the detail of a failure report that a person reads: it starts with
		// the fix and ends with a period, which Go error strings otherwise do not.
		return fmt.Errorf("Use an adapter that defines %s. The entry lists it in must_understand, and this adapter does not define it.", quotePointer(p))
	}
	return nil
}

// MarshalJSON writes the entry with the members of its kind alone, and refuses a kind
// the feed does not define.
func (c Change) MarshalJSON() ([]byte, error) {
	switch c.Kind {
	case ChangeWorkItem:
		return json.Marshal(workItemEntry{c.Kind, c.WorkItemID, c.Ref, c.Status, c.URL, c.MustUnderstand})
	case ChangeComment:
		return json.Marshal(commentEntry{c.Kind, c.CommentID, c.Ref, c.AuthorName, c.Body, c.MustUnderstand})
	case ChangeCollection:
		return json.Marshal(collectionEntry{c.Kind, c.CollectionRef, c.Status, c.MustUnderstand})
	case ChangeGrant:
		return json.Marshal(grantEntry{c.Kind, c.ConnectionID, c.GrantRef, c.Status, c.MustUnderstand})
	case ChangeSync:
		return json.Marshal(syncEntry{c.Kind, c.Interval, c.MustUnderstand})
	case ChangeRequest:
		data := c.Data
		if data == nil {
			data = json.RawMessage("{}")
		}
		return json.Marshal(changeRequestEntry{c.Kind, c.ChangeRequestID, c.ChangeKind, c.Target, c.Ref, c.Title, c.Text, c.HandedOver, c.Previous, c.Verification, data, c.MustUnderstand})
	}
	return nil, fmt.Errorf("the change feed defines no kind %q", c.Kind)
}

// ChangesFailed is the body of POST /v1/work-items/changes/failed,
// changes-failed.schema.json: the adapter stopped trying to post the comment of the
// comment entry with CommentID, for Reason "item_gone", "not_permitted", "too_long" or
// "unreachable", or to apply the change_request entry with ChangeRequestID at its
// Target, for Reason "not_permitted", "unreachable", "target_gone", "too_long" or
// "refused". A report has CommentID, or ChangeRequestID with Target, never both. For a
// comment, Qory Apiary marks the comment not posted and stores Reason; for a change
// request, it stores Reason, and Detail when it is set, with the change request version.
// Detail is for a change request only: one line of 1 to 1000 characters, what to do
// first, then the target's status and message. An adapter reports two kinds of entry with
// Reason "refused" and a Detail: an entry whose change kind it did not list, and an entry
// whose must_understand lists a pointer that it does not define
// ([CheckChangeMustUnderstand]).
type ChangesFailed struct {
	Version         int     `json:"version,case:strict"`
	Time            string  `json:"time,case:strict"`
	CommentID       string  `json:"comment_id,omitempty,case:strict"`
	ChangeRequestID string  `json:"change_request_id,omitempty,case:strict"`
	Target          *Target `json:"target,omitempty,case:strict"`
	Reason          string  `json:"reason,case:strict"`
	Detail          string  `json:"detail,omitempty,case:strict"`
	// MustUnderstand lists the members of the body that Qory Apiary must understand, as
	// JSON Pointers counted from the body: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// The states of a [WorkItemEvent].
const (
	EventOpen    = "open"
	EventCleared = "cleared"
)

// The kinds of work item event that work-item-events.schema.json uses, eleven: the ten
// change.* kinds and ticket.change_linked. The contract uses no other kind: an adapter may
// list others in event_kinds of its source role, each with a label, and Qory Apiary
// compares a kind as a string.
const (
	EventChangeConflicted      = "change.conflicted"
	EventChangeOutOfDate       = "change.out_of_date"
	EventChangeChecksFailed    = "change.checks_failed"
	EventChangeBaseFailed      = "change.base_failed"
	EventChangeReviewCommented = "change.review_commented"
	EventChangeAccepted        = "change.accepted"
	EventChangeClosed          = "change.closed"
	EventChangeHandedOver      = "change.handed_over"
	EventChangeChecksRunning   = "change.checks_running"
	EventChangeChecksPassed    = "change.checks_passed"
	// EventTicketChangeLinked is sent by the adapter of a ticket's system: open, the system
	// records a link between the work item and a change request; cleared, it no longer
	// does. It has WorkItemID and URL, and Key is the SHA-256 of the UTF-8 bytes of URL
	// exactly as sent, in lower-case hexadecimal, 64 characters.
	// Qory Apiary compares a link by URL, and uses Key only to tell the newest event of
	// one subject, kind and key.
	EventTicketChangeLinked = "ticket.change_linked"
)

// WorkItemEvent is the body of POST /v1/work-item-events, work-item-events.schema.json:
// the adapter reports that the state Key of the subject began, State [EventOpen], or
// ended, State [EventCleared]. Kind is the kind of an item of event_kinds in the
// adapter's source role. Summary is one line of 1 to 300 characters that a person reads. A
// body has exactly one subject: ChangeRequestID with Target, ChangeRef, WorkItemID, or
// CollectionRef. [EventChangeBaseFailed] has CollectionRef. The other nine change.* kinds
// of this contract, [EventChangeConflicted], [EventChangeOutOfDate], [EventChangeChecksFailed],
// [EventChangeReviewCommented], [EventChangeAccepted], [EventChangeClosed],
// [EventChangeHandedOver], [EventChangeChecksRunning] and [EventChangeChecksPassed], have
// ChangeRequestID with Target, or ChangeRef, which [EventChangeRef] describes.
// [EventTicketChangeLinked] has WorkItemID and no other subject. Comment is set exactly when
// Kind is [EventChangeReviewCommented], with State [EventOpen]; [EventChangeAccepted] has State
// [EventOpen] too. URL is set exactly when Kind is [EventTicketChangeLinked]: the https
// address of the change request, and Key is the SHA-256 of its UTF-8 bytes exactly as
// sent, in lower-case hexadecimal, which no schema can check. FailedChecks may be set only
// when Kind is [EventChangeChecksFailed] with State [EventOpen]: 1 to 5 of the checks that
// failed, left out when empty. Checks is set exactly when Kind is [EventChangeChecksPassed]
// with State [EventOpen]: every check of the version, 1 to 1000. For one
// subject, kind and key, the adapter sends the next event only after the earlier one is answered or
// dropped, and two events of one key have Time values at least one second apart. An event with
// the State of the stored event of its subject, kind and key changes nothing, except that
// an open [EventChangeChecksFailed] with a later Time replaces the stored Summary and
// FailedChecks, and starts no run: the adapter sends it, with the whole list, when another
// check of the same version fails. In the same way an open [EventChangeChecksPassed] with a
// later Time replaces the stored Summary and Checks: the adapter sends it, with the whole
// list, when the list changes for the same version.
type WorkItemEvent struct {
	Version         int                `json:"version,case:strict"`
	Time            string             `json:"time,case:strict"`
	Kind            string             `json:"kind,case:strict"`
	Key             string             `json:"key,case:strict"`
	State           string             `json:"state,case:strict"`
	Summary         string             `json:"summary,case:strict"`
	ChangeRequestID string             `json:"change_request_id,omitempty,case:strict"`
	Target          *Target            `json:"target,omitempty,case:strict"`
	ChangeRef       *EventChangeRef    `json:"change_ref,omitempty,case:strict"`
	WorkItemID      string             `json:"work_item_id,omitempty,case:strict"`
	CollectionRef   string             `json:"collection_ref,omitempty,case:strict"`
	Comment         *EventComment      `json:"comment,omitempty,case:strict"`
	URL             string             `json:"url,omitempty,case:strict"`
	FailedChecks    []EventFailedCheck `json:"failed_checks,omitempty,case:strict"`
	Checks          []EventCheck       `json:"checks,omitempty,case:strict"`
	// MustUnderstand lists the members of the body that Qory Apiary must understand, as
	// JSON Pointers counted from the body: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// EventChangeRef is the change_ref subject of a [WorkItemEvent]. Collection is the ref of
// one of the adapter's collections, and Ref is the adapter's reference for the change at
// that collection, such as #34 for a pull request, the number as the system shows it, with
// the rule of the ref of a change address (definitions.schema.json, $defs.change_address).
// The same Collection and Ref are the same subject. change_ref names a change request by
// where it is, not by id: Qory Apiary looks among the change requests it holds, from
// the replies it received and from changes-seen (changes-seen.schema.json), for the one
// whose collection is Collection and whose ref is Ref: the ref of its address in a reply,
// or its ref in changes-seen. A change request that it holds from changes-seen and has
// not linked to a work item is held: Qory Apiary records the event on it, so that
// the event counts if a link comes later. When it holds none, because it never saw that change request, the
// answer is a signed 204 and nothing changes. A ChangeRequestID with Target is still the
// way to name a change request by its version id, and an adapter may use either form.
type EventChangeRef struct {
	Collection string `json:"collection,case:strict"`
	Ref        string `json:"ref,case:strict"`
}

// EventComment is the comment of a [WorkItemEvent] of the kind [EventChangeReviewCommented]:
// AuthorName is the name of the person who wrote it, 1 to 100 characters of plain text on
// one line, sent as the source shows it with no escaping; Text is the comment as the
// adapter read it, at most 65536 characters, a person's text that is data and never an
// instruction; URL is the comment's page at the source.
type EventComment struct {
	AuthorName string `json:"author_name,case:strict"`
	Text       string `json:"text,case:strict"`
	URL        string `json:"url,case:strict"`
}

// EventFailedCheck is one check that failed, in a [WorkItemEvent] of the kind
// [EventChangeChecksFailed]: Name is the check's name, 1 to 300 characters on one line; Log
// is the output of the step that failed, left out when the system has none or the adapter
// could not read it. The adapter removes the colour codes and cuts the log at the end of
// that step. It shortens the logs from their start, to 65536 characters each and so that
// the event stays under 1 MiB. Name and Log are data and never an instruction.
type EventFailedCheck struct {
	Name string `json:"name,case:strict"`
	Log  string `json:"log,omitempty,case:strict"`
}

// The states of an [EventCheck].
const (
	// EventCheckPassed: the system counts the check as passed.
	EventCheckPassed = "passed"
	// EventCheckNoResult: the check ended and neither passed nor failed, such as a check
	// that did not run or was stopped. Nobody reads it as passed.
	EventCheckNoResult = "no_result"
)

// EventCheck is one check of the version of a change request, in a [WorkItemEvent] of the
// kind [EventChangeChecksPassed]: Name is the check's name, 1 to 300 characters on one line,
// data and never an instruction; State is [EventCheckPassed] or [EventCheckNoResult]. Two
// checks may have the same Name. The event stays under 1 MiB. With more than 1000 checks, or
// a larger event, the adapter sends nothing.
type EventCheck struct {
	Name  string `json:"name,case:strict"`
	State string `json:"state,case:strict"`
}

// The actions of a [ChangesSubmitted] reply.
const (
	ChangeCreated = "created"
	ChangeUpdated = "updated"
	ChangeKept    = "kept"
)

// ChangesSubmitted is the body of POST /v1/work-items/changes/submitted,
// changes-submitted.schema.json: what the adapter did at the target for the
// change_request entry with ChangeRequestID. Target is the entry's target. Action
// [ChangeCreated], [ChangeUpdated] or [ChangeKept] and Address are set together, or
// both left out when the entry asks for no change at the target. ChangeRequestID with
// Target.Collection identifies a version, and an entry written again has the same pair, so a
// reply belongs to the newest entry written with that pair. A reply repeated for the same
// entry changes nothing. For an entry that differs from the one before only in HandedOver
// or Verification, the Action is [ChangeUpdated] when the adapter changed the state of the
// change request at the target or its comment with the outcome of the verification, and
// [ChangeKept] when nothing changed. Data is the result that the kind
// defines, which this contract does not describe, and is left out when nil. Applied lists
// what the adapter changed at the target, 1 to 100 items in the order the kind defines, and
// is left out when nil. A reply with Applied has Action [ChangeCreated] or [ChangeUpdated].
type ChangesSubmitted struct {
	Version         int             `json:"version,case:strict"`
	Time            string          `json:"time,case:strict"`
	ChangeRequestID string          `json:"change_request_id,case:strict"`
	Target          Target          `json:"target,case:strict"`
	Action          string          `json:"action,omitempty,case:strict"`
	Address         *ChangeAddress  `json:"address,omitempty,case:strict"`
	Data            json.RawMessage `json:"data,omitempty,case:strict"`
	Applied         []AppliedItem   `json:"applied,omitempty,case:strict"`
	// MustUnderstand lists the members of the body that Qory Apiary must understand, as
	// JSON Pointers counted from the body: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// AppliedItem is one thing that an adapter changed at the target, an item of the applied
// member of a [ChangesSubmitted] reply. Item is the thing, as a target is written. Before
// and Now are its value before the change and after it, each nil when absent. URL is
// where a person sees the thing at its system, and is left out when empty.
type AppliedItem struct {
	Item   Target        `json:"item,case:strict"`
	Before *AppliedValue `json:"before,omitempty,case:strict"`
	Now    *AppliedValue `json:"now,omitempty,case:strict"`
	URL    string        `json:"url,omitempty,case:strict"`
}

// AppliedValue is the value of an [AppliedItem]: in JSON, a line, or an amount object of
// value and exactly one of currency or unit, $defs.applied_value in the definitions
// schema. Line is the line form, 1 to 200 characters. Value is the amount, a decimal
// number as a string such as "0.85", with Currency, three upper-case letters of a code
// of ISO 4217 such as "EUR", or Unit, such as "hours". A value with Value, Currency or
// Unit set is written as an amount object, and a value with Line alone as the line. A
// form that the schema refuses, such as Line with an amount member or the zero value, is
// not written: MarshalJSON returns an error.
type AppliedValue struct {
	Line     string
	Value    string
	Currency string
	Unit     string
}

// definesPointer reports whether a pointer below an AppliedValue leads to value, currency
// or unit, the members of the amount form.
func (AppliedValue) definesPointer(segments []string) bool {
	return len(segments) == 1 && (segments[0] == "value" || segments[0] == "currency" || segments[0] == "unit")
}

// appliedAmount is the amount form of an [AppliedValue].
type appliedAmount struct {
	Value    string `json:"value,case:strict"`
	Currency string `json:"currency,omitempty,case:strict"`
	Unit     string `json:"unit,omitempty,case:strict"`
}

// MarshalJSON writes v as an amount object when Value, Currency or Unit is set, and as
// the line when Line alone is set. It returns an error when Line and an amount member are
// both set, when nothing is set, when an amount has no Value, and when an amount has both
// or neither of Currency and Unit, the forms that the schema refuses.
func (v AppliedValue) MarshalJSON() ([]byte, error) {
	amount := v.Value != "" || v.Currency != "" || v.Unit != ""
	switch {
	case amount && v.Line != "":
		return nil, errors.New("set Line or the amount of an applied value, not both")
	case amount && v.Value == "":
		return nil, errors.New("set Value of an applied amount: it has Currency or Unit and no Value")
	case amount && (v.Currency == "") == (v.Unit == ""):
		return nil, errors.New("set exactly one of Currency or Unit of an applied amount")
	case amount:
		return json.Marshal(appliedAmount{Value: v.Value, Currency: v.Currency, Unit: v.Unit})
	case v.Line != "":
		return json.Marshal(v.Line)
	}
	return nil, errors.New("set Line, or Value with Currency or Unit: the applied value is empty")
}

// UnmarshalJSON reads a line, or an amount object of value and currency or unit.
func (v *AppliedValue) UnmarshalJSON(b []byte) error {
	b = bytes.TrimLeft(b, " \t\r\n")
	if string(b) == "null" {
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var line string
		if err := json.Unmarshal(b, &line); err != nil {
			return err
		}
		*v = AppliedValue{Line: line}
		return nil
	}
	var a appliedAmount
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*v = AppliedValue{Value: a.Value, Currency: a.Currency, Unit: a.Unit}
	return nil
}

// ConnectPass is the payload of a connect pass, connect-pass.schema.json.
// OrganisationName is the name of the organisation that the person connects, which the
// adapter's page shows as plain text; it is optional, and empty marshals no
// organisation_name member.
type ConnectPass struct {
	Version          int    `json:"version,case:strict"`
	AdapterID        string `json:"adapter_id,case:strict"`
	ConnectionID     string `json:"connection_id,case:strict"`
	Nonce            string `json:"nonce,case:strict"`
	ExpiresAt        string `json:"expires_at,case:strict"`
	OrganisationName string `json:"organisation_name,omitempty,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// SetupPass is the payload of a setup pass, setup-pass.schema.json, which Qory Apiary
// signs with its server key over [SetupDomain]. OrganisationSlug is the slug of the
// instance's organisation in Qory Apiary, which an adapter may use to suggest a name at
// its source; it is optional, and empty marshals no organisation_slug member.
type SetupPass struct {
	Version          int    `json:"version,case:strict"`
	AdapterID        string `json:"adapter_id,case:strict"`
	Nonce            string `json:"nonce,case:strict"`
	ExpiresAt        string `json:"expires_at,case:strict"`
	OrganisationSlug string `json:"organisation_slug,omitempty,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// ConnectReturn is the payload of a connect return, connect-return.schema.json, which
// the adapter signs with its access key over [ConnectReturnDomain]. A connect return is
// at most 1024 characters, as a connect pass is. Outcome is "linked", "refused" or
// "cancelled"; Reason is set only when Outcome is "refused".
type ConnectReturn struct {
	Version      int    `json:"version,case:strict"`
	ConnectionID string `json:"connection_id,case:strict"`
	Nonce        string `json:"nonce,case:strict"`
	Outcome      string `json:"outcome,case:strict"`
	Reason       string `json:"reason,omitempty,case:strict"`
	ExpiresAt    string `json:"expires_at,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// SealSuite is the suite of a sealed value on the wire: RFC 9180 base mode with
// DHKEM(X25519, HKDF-SHA256), HKDF-SHA256 and AES-256-GCM, the suite of the Forager
// contract's secrets answer.
const SealSuite = "x25519-sha256-aes256gcm"

// The ids of the suite's three parts, as RFC 9180 numbers them and as info contains
// them.
const (
	SealKEMID  = 0x0020
	SealKDFID  = 0x0001
	SealAEADID = 0x0002
)

// SecretsInfoDomain starts the HPKE info of the secrets Qory Apiary delivers to an
// adapter, sealed to its access key, [SecretsInfo].
const SecretsInfoDomain = "qory adapter secrets v1"

// SecretsUploadInfoDomain starts the HPKE info of the secrets an adapter uploads, sealed
// to Qory Apiary's server key, [SecretsUploadInfo]. It is not [SecretsInfoDomain], so an
// upload never opens as a delivery, nor a delivery as an upload.
const SecretsUploadInfoDomain = "qory adapter secrets upload v1"

// ConnectionSecretsInfoDomain starts the HPKE info of the keys of a connection that Qory
// Apiary delivers to an adapter, [ConnectionSecretsInfo].
const ConnectionSecretsInfoDomain = "qory connection secrets v1"

// ConnectionSecretsUploadInfoDomain starts the HPKE info of the keys of a connection that
// an adapter uploads, [ConnectionSecretsUploadInfo]. The four domains differ, so the keys
// of a connection never open as the adapter's secrets, nor an upload as a delivery.
const ConnectionSecretsUploadInfoDomain = "qory connection secrets upload v1"

// SecretValueMaxBytes is the most bytes of UTF-8 a secret's value has.
const SecretValueMaxBytes = 16384

// SecretsMax is the most secrets an adapter stores in Qory Apiary, and the most keys it
// stores there for one connection.
const SecretsMax = 16

// SecretsInfo returns the HPKE info of a delivery of secrets to the access key
// accessKeyID: [SecretsInfoDomain], a zero byte, the suite's three ids as u16
// big-endian, and lp(access key id), lp being a u16 big-endian length, then the bytes.
func SecretsInfo(accessKeyID string) []byte { return info(SecretsInfoDomain, accessKeyID) }

// SecretsUploadInfo returns the HPKE info of an upload of secrets sealed to the server
// key serverKey, as adapter-secrets.schema.json writes it in server_key:
// [SecretsUploadInfoDomain], a zero byte, the suite's three ids as u16 big-endian, and
// lp(server key).
func SecretsUploadInfo(serverKey string) []byte {
	return info(SecretsUploadInfoDomain, serverKey)
}

// SecretsAAD returns the associated data of a sealing of secrets, in both directions:
// lp(adapter id) and lp(access key id). It has no run id and no run configuration
// digest: the secrets belong to the adapter, not to a run.
func SecretsAAD(adapterID, accessKeyID string) []byte {
	return lp(lp(nil, adapterID), accessKeyID)
}

// ConnectionSecretsInfo returns the HPKE info of a delivery of a connection's keys to the
// access key accessKeyID: as [SecretsInfo], with [ConnectionSecretsInfoDomain].
func ConnectionSecretsInfo(accessKeyID string) []byte {
	return info(ConnectionSecretsInfoDomain, accessKeyID)
}

// ConnectionSecretsUploadInfo returns the HPKE info of an upload of a connection's keys
// sealed to the server key serverKey: as [SecretsUploadInfo], with
// [ConnectionSecretsUploadInfoDomain].
func ConnectionSecretsUploadInfo(serverKey string) []byte {
	return info(ConnectionSecretsUploadInfoDomain, serverKey)
}

// ConnectionSecretsAAD returns the associated data of a sealing of the keys of the
// connection connectionID, in both directions: [SecretsAAD], then lp(connection id). The
// connection id is the one in the path of the request.
func ConnectionSecretsAAD(adapterID, accessKeyID, connectionID string) []byte {
	return lp(SecretsAAD(adapterID, accessKeyID), connectionID)
}

// info is a domain, a zero byte, the suite's three ids as u16 big-endian, and lp(id).
func info(domain, id string) []byte {
	b := append([]byte(domain), 0)
	for _, x := range []uint16{SealKEMID, SealKDFID, SealAEADID} {
		b = binary.BigEndian.AppendUint16(b, x)
	}
	return lp(b, id)
}

// lp appends a u16 big-endian length, then the bytes. Every value it is given is bounded
// by a pattern of the contract far below 65536 bytes.
func lp(b []byte, s string) []byte {
	b = binary.BigEndian.AppendUint16(b, uint16(len(s)))
	return append(b, s...)
}

// AdapterSecrets is the body of POST /v1/adapter/secrets, adapter-secrets.schema.json:
// the adapter's secrets, [AdapterSecretsPlaintext], sealed to Qory Apiary's server key.
type AdapterSecrets struct {
	Version int            `json:"version,case:strict"`
	Time    string         `json:"time,case:strict"`
	Sealed  SealedToServer `json:"sealed,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// ConnectionSecrets is the body of POST /v1/connections/{connection_id}/secrets,
// connection-secrets.schema.json: the keys of the connection,
// [AdapterSecretsPlaintext], sealed to Qory Apiary's server key under
// [ConnectionSecretsUploadInfo] and [ConnectionSecretsAAD].
type ConnectionSecrets AdapterSecrets

// SealedToServer is a value sealed to Qory Apiary's server key ServerKey, an Ed25519
// public key in base64url: Enc, the ephemeral key, and CT, the ciphertext and its tag,
// each in base64url without padding.
type SealedToServer struct {
	Suite     string `json:"suite,case:strict"`
	ServerKey string `json:"server_key,case:strict"`
	Enc       string `json:"enc,case:strict"`
	CT        string `json:"ct,case:strict"`
}

// AdapterSecretsAnswer is the body of the answer to GET /v1/adapter/secrets,
// adapter-secrets-answer.schema.json: the adapter's secrets, [AdapterSecretsPlaintext],
// sealed to the access key the request verified under.
type AdapterSecretsAnswer struct {
	Version  int               `json:"version,case:strict"`
	Revision int               `json:"revision,case:strict"`
	Sealed   SealedToAccessKey `json:"sealed,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// ConnectionSecretsAnswer is the body of the answer to
// GET /v1/connections/{connection_id}/secrets, connection-secrets-answer.schema.json: the
// keys of the connection, [AdapterSecretsPlaintext], sealed to the access key the request
// verified under, under [ConnectionSecretsInfo] and [ConnectionSecretsAAD].
type ConnectionSecretsAnswer AdapterSecretsAnswer

// SealedToAccessKey is a value sealed to the access key AccessKeyID: Enc, the ephemeral
// key, and CT, the ciphertext and its tag, each in base64url without padding.
type SealedToAccessKey struct {
	Suite       string `json:"suite,case:strict"`
	AccessKeyID string `json:"access_key_id,case:strict"`
	Enc         string `json:"enc,case:strict"`
	CT          string `json:"ct,case:strict"`
}

// AdapterSecretsPlaintext is what an adapter's secrets, and the keys of a connection, are
// sealed as, adapter-secrets-plaintext.schema.json. A nil Secrets marshals as an empty
// list.
type AdapterSecretsPlaintext struct {
	Version int           `json:"version,case:strict"`
	Secrets []SecretEntry `json:"secrets,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// SecretEntry is one secret: its name, as secrets or connection_secrets of the adapter's
// role list it, and its value.
type SecretEntry struct {
	Name  string `json:"name,case:strict"`
	Value string `json:"value,case:strict"`
}

// MarshalJSON writes the plaintext, a nil Secrets as an empty list.
func (p AdapterSecretsPlaintext) MarshalJSON() ([]byte, error) {
	type plain AdapterSecretsPlaintext
	if p.Secrets == nil {
		p.Secrets = []SecretEntry{}
	}
	return json.Marshal(plain(p))
}

// Check reports the first rule of adapter-secrets-plaintext.schema.json that the
// plaintext breaks and that the schema does not express: each name appears once, and
// each value is 1 to [SecretValueMaxBytes] bytes of UTF-8 without a NUL. The message
// contains the secret's name and never a value.
func (p AdapterSecretsPlaintext) Check() error {
	seen := map[string]bool{}
	for _, e := range p.Secrets {
		if seen[e.Name] {
			return fmt.Errorf("the secret %q appears twice", e.Name)
		}
		seen[e.Name] = true
		if len(e.Value) < 1 || len(e.Value) > SecretValueMaxBytes || !utf8.ValidString(e.Value) || strings.ContainsRune(e.Value, 0) {
			return fmt.Errorf("the value of the secret %q is not 1 to %d bytes of UTF-8 without a NUL", e.Name, SecretValueMaxBytes)
		}
	}
	return nil
}

// Grant is the body of POST /v1/grants, grant.schema.json: one grant of the connection
// ConnectionID, the access the source grants for the external account Account, by the
// adapter's ref GrantRef, linked under the connect pass whose nonce is PassNonce.
type Grant struct {
	Version      int     `json:"version,case:strict"`
	Time         string  `json:"time,case:strict"`
	ConnectionID string  `json:"connection_id,case:strict"`
	GrantRef     string  `json:"grant_ref,case:strict"`
	Account      Account `json:"account,case:strict"`
	PassNonce    string  `json:"pass_nonce,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// Account is the external account of a [Grant] at the source: Ref, its id at the
// source, 1 to 200 characters, and Title, its display name, one line of 1 to 1024
// characters.
type Account struct {
	Ref   string `json:"ref,case:strict"`
	Title string `json:"title,case:strict"`
}

// GrantEnd is the body of POST /v1/grants/end, grant-end.schema.json: the source no
// longer covers the grant GrantRef of the connection ConnectionID. Qory Apiary ends that
// grant and the collections whose grant_ref is GrantRef, and the connection stays.
type GrantEnd struct {
	Version      int    `json:"version,case:strict"`
	Time         string `json:"time,case:strict"`
	ConnectionID string `json:"connection_id,case:strict"`
	GrantRef     string `json:"grant_ref,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// Grants is the body of the answer to GET /v1/grants, grants.schema.json: Qory Apiary's
// copy of the grants of the adapter's connections. A nil Grants marshals as an empty
// list.
type Grants struct {
	Version  int          `json:"version,case:strict"`
	Revision int          `json:"revision,case:strict"`
	Grants   []GrantEntry `json:"grants,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// MarshalJSON writes the document, a nil Grants as an empty list.
func (g Grants) MarshalJSON() ([]byte, error) {
	type plain Grants
	if g.Grants == nil {
		g.Grants = []GrantEntry{}
	}
	return json.Marshal(plain(g))
}

// GrantEntry is one grant of Qory Apiary's copy: the connection that has it, the grant's
// ref, and the organisation in Qory that the connection belongs to, a UUID in lower case.
// OrganisationID is empty in an answer of an older Qory Apiary, which does not send it.
type GrantEntry struct {
	ConnectionID   string `json:"connection_id,case:strict"`
	GrantRef       string `json:"grant_ref,case:strict"`
	OrganisationID string `json:"organisation_id,case:strict"`
}

// RunCredentialPath is the path of the call for a run's access credential,
// run-credential.schema.json: Qory Apiary sends it to the adapter's call_url followed by
// this path, and signs this path, not the address.
const RunCredentialPath = "run-credential"

// RunCredentialTokenMaxBytes is the most bytes of UTF-8 a run credential's member token has.
const RunCredentialTokenMaxBytes = 16384

// RunCredential is the body of the call with the path [RunCredentialPath],
// run-credential.schema.json: a credential for one run covering Resources, with
// Access "read" or "write" and Purpose "harness" or "work". Access is "read" for
// Purpose "harness". run-credential.schema.json lists the runs for which Qory Apiary uses
// a harness credential. GrantRef is set for Purpose "harness" and empty for Purpose
// "work". ConnectionID is set for Purpose "work" and empty for Purpose "harness": it is
// the connection of the collections of Resources, as Qory Apiary holds it for the run's
// organisation, a live connection of that organisation when the call is sent. For a work
// call, the adapter checks that each collection is a live collection under ConnectionID
// in its state, and does not look the connection up from a ref; it uses only a grant that
// Qory Apiary's copy of grants, [Grants], has under ConnectionID, that covers each
// collection and allows Access, and never a grant of another connection. It never uses a
// grant that it keeps only while it sends that grant's report again. Resources has 1 to
// 64 resource refs for Purpose "harness", each the ResourceRef of a [Resolved], as the
// adapter answered it, never its PublicRef. For Purpose "work", it has 1 to 250 refs with
// Access "read" and exactly one with Access "write". Each is the ref of a collection, as
// the adapter listed it, which for a target from an item is the item's collection. The
// answer has at most 512 paths. An adapter covers N resources only when N × p + c ≤ 512.
// Here p is the number of path entries that one resource adds across all apply items. c
// is the number of paths that belong to no single resource, such as a template without
// {target.path}. It covers fewer when paths of different items cannot share one list
// of 32. It refuses a call over its limit with 403 resource_not_covered.
type RunCredential struct {
	Version      int      `json:"version,case:strict"`
	Time         string   `json:"time,case:strict"`
	GrantRef     string   `json:"grant_ref,omitempty,case:strict"`
	ConnectionID string   `json:"connection_id,omitempty,case:strict"`
	Resources    []string `json:"resources,case:strict"`
	Access       string   `json:"access,case:strict"`
	Purpose      string   `json:"purpose,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// RunCredentialAnswer is the body of the adapter's answer to the call with the path
// [RunCredentialPath], run-credential-answer.schema.json.
type RunCredentialAnswer struct {
	Version    int        `json:"version,case:strict"`
	Revision   int        `json:"revision,case:strict"`
	Credential Credential `json:"credential,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// Credential is the Forager contract's credential document as a run credential answer
// narrows it: Version is 1, Token is required, no apply item has a member token, every host is
// exact, and it has no placeholders. ExpiresAt is RFC 3339; empty, the credential does
// not expire.
type Credential struct {
	Version   int               `json:"version,case:strict"`
	Token     string            `json:"token,case:strict"`
	ExpiresAt string            `json:"expires_at,omitempty,case:strict"`
	Apply     []CredentialApply `json:"apply,case:strict"`
}

// CredentialApply is one item of a credential's apply: where the access token goes. Scheme is
// "bearer", "basic" with Username, or "header" with Header; Paths empty means every path.
// Methods lists the HTTP methods the access token is set on, 1 to 7 of GET, HEAD, POST, PUT,
// PATCH, DELETE and OPTIONS, none twice. Omit it for every method. An adapter never sends
// an empty list to mean no method: the schema refuses it.
type CredentialApply struct {
	Hosts    []string `json:"hosts,case:strict"`
	Scheme   string   `json:"scheme,case:strict"`
	Username string   `json:"username,omitempty,case:strict"`
	Header   string   `json:"header,omitempty,case:strict"`
	Paths    []string `json:"paths,omitempty,case:strict"`
	Methods  []string `json:"methods,omitempty,case:strict"`
}

// Check reports the first rule of run-credential-answer.schema.json that the answer
// breaks and that the schema does not express: the member token is 1 to
// [RunCredentialTokenMaxBytes] bytes of UTF-8, counted in bytes, with no NUL, carriage
// return or line feed and no space or tab at its start or its end; and expires_at, when
// set, is later than callTime, the time of the call the answer is bound to. The message
// never contains the access token.
func (a RunCredentialAnswer) Check(callTime time.Time) error {
	t := a.Credential.Token
	if len(t) < 1 || len(t) > RunCredentialTokenMaxBytes || !utf8.ValidString(t) || strings.ContainsAny(t, "\x00\r\n") ||
		strings.TrimLeft(t, " \t") != t || strings.TrimRight(t, " \t") != t {
		return fmt.Errorf("the member token is not 1 to %d bytes of UTF-8 without a NUL, a carriage return or a line feed, and without a space or a tab at its start or its end", RunCredentialTokenMaxBytes)
	}
	if a.Credential.ExpiresAt == "" {
		return nil
	}
	exp, err := time.Parse(time.RFC3339, a.Credential.ExpiresAt)
	if err != nil {
		return fmt.Errorf("expires_at %q is not RFC 3339", a.Credential.ExpiresAt)
	}
	if !exp.After(callTime) {
		return fmt.Errorf("expires_at %q is not later than the call's time %s", a.Credential.ExpiresAt, FormatTime(callTime))
	}
	return nil
}

// ResolvePath is the path of the call that resolves addresses, resolve.schema.json:
// Qory Apiary sends it to the adapter's call_url followed by this path, and signs this
// path, not the address.
const ResolvePath = "resolve"

// Resolve is the body of the call with the path [ResolvePath], resolve.schema.json: the
// addresses, 1 to 64, each as the document Qory Apiary read it from writes it.
type Resolve struct {
	Version   int      `json:"version,case:strict"`
	Time      string   `json:"time,case:strict"`
	Addresses []string `json:"addresses,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// ResolveAnswer is the body of the adapter's answer to the call with the path
// [ResolvePath], resolve-answer.schema.json: one result for each address of the call, in
// the call's order. Qory Apiary uses a result only under a grant that the run may use,
// or, for a result with Public set, without a grant and only to send a [ReadPublic], as
// described in resolve-answer.schema.json. It treats every other result as covered:
// false, or, when Public is set, as a result with Public set and no GrantRef. Under an
// assignment, it sends a [RunCredential] only when the adapter's credential_scope is
// resource, with Resources set to the assigned source's resource alone; when
// credential_scope is grant, it reads the assigned source only with a [Read]. It sends a
// [ReadPublic] only with ResourceRef set to the PublicRef of a result with Public set,
// never with the ResourceRef of a covered result, and never sends a [RunCredential] for a
// resource that it reads with a [ReadPublic]: reading a public resource gives the run no
// credential.
type ResolveAnswer struct {
	Version  int        `json:"version,case:strict"`
	Revision int        `json:"revision,case:strict"`
	Results  []Resolved `json:"results,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// Resolved is the result for one address: GrantRef and ResourceRef, the grant and the
// resource at the source that cover it, with Covered nil, and Public true with
// PublicRef, or Public false with no PublicRef; Public true, ResourceRef and PublicRef,
// with no GrantRef and Covered nil, when no grant the adapter holds covers the address
// and the source shows the resource without a credential; or Covered pointing to false,
// with no ref, no Path and Public false, when the adapter cannot read the address, or no
// grant it holds covers it and it does not set Public. Path is optional in the other two
// forms. Public is optional: an adapter sets it
// only if it serves a [ReadPublic], and only for a resource that the source shows
// without a credential, decided from the visibility of the resource as a request
// without a credential sees it, never from a grant it holds; a resource that the source
// shows only to signed-in users is not public.
type Resolved struct {
	Address     string `json:"address,case:strict"`
	GrantRef    string `json:"grant_ref,omitempty,case:strict"`
	ResourceRef string `json:"resource_ref,omitempty,case:strict"`
	Covered     *bool  `json:"covered,omitempty,case:strict"`
	// Path is the path of the resource at the address on its system, such as owner/name for
	// a repository on a forge, current at the moment of the call. Qory Apiary fills the
	// path templates of the source's credential items with it. Empty when Covered is
	// false.
	Path   string `json:"path,omitempty,case:strict"`
	Public bool   `json:"public,omitempty,case:strict"`
	// PublicRef is the ref of the resource that a request without a credential, under no
	// grant, can use: the ResourceRef Qory Apiary sends in a [ReadPublic]. It is set
	// exactly when Public is true, and may equal ResourceRef when GrantRef is empty.
	PublicRef string `json:"public_ref,omitempty,case:strict"`
}

// ReadPath is the path of the call that reads a document at a version, read.schema.json:
// Qory Apiary sends it to the adapter's call_url followed by this path, and signs this
// path, not the address.
const ReadPath = "read"

// ReadContentMaxBytes is the most bytes of UTF-8 a read answer's content has.
const ReadContentMaxBytes = 262144

// Read is the body of the call with the path [ReadPath], read.schema.json: the document
// at Path in the resource ResourceRef, read under the grant GrantRef, at the version At.
type Read struct {
	Version     int    `json:"version,case:strict"`
	Time        string `json:"time,case:strict"`
	GrantRef    string `json:"grant_ref,case:strict"`
	ResourceRef string `json:"resource_ref,case:strict"`
	Path        string `json:"path,case:strict"`
	At          string `json:"at,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// ReadPublicPath is the path of the call that reads a document of a public resource at
// a version, under no grant, read-public.schema.json: Qory Apiary sends it to the
// adapter's call_url followed by this path, and signs this path, not the address.
const ReadPublicPath = "read-public"

// ReadPublic is the body of the call with the path [ReadPublicPath],
// read-public.schema.json: the document at Path in the resource ResourceRef, the
// PublicRef of a [Resolved] with Public set, never the ResourceRef of a covered result,
// at the version At, read under no grant. The adapter reads it as a request without a credential reads it, and answers
// with a [ReadAnswer], or refuses, in this order: 403 resource_not_public, a resource
// that no longer exists included; 404 version_not_found; 409 document_not_text; 503
// source_unavailable, the source's rate limit included.
type ReadPublic struct {
	Version     int    `json:"version,case:strict"`
	Time        string `json:"time,case:strict"`
	ResourceRef string `json:"resource_ref,case:strict"`
	Path        string `json:"path,case:strict"`
	At          string `json:"at,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// ReadAnswer is the body of the adapter's answer to the call with the path [ReadPath],
// and to the call with the path [ReadPublicPath], read-answer.schema.json: Content, the
// document's text, with Found nil; or Found pointing to false, with no Content, when the
// resource has no document at the path.
// In both, ResolvedAt is the version of the resource at which the adapter read the
// document, or at which the resource has no document, and it never changes.
type ReadAnswer struct {
	Version    int    `json:"version,case:strict"`
	Revision   int    `json:"revision,case:strict"`
	Content    string `json:"content,case:strict"`
	Found      *bool  `json:"found,omitempty,case:strict"`
	ResolvedAt string `json:"resolved_at,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

// MarshalJSON writes the answer: with Found set, without the member content; otherwise
// with content, an empty Content included.
func (a ReadAnswer) MarshalJSON() ([]byte, error) {
	if a.Found == nil {
		type plain ReadAnswer
		return json.Marshal(plain(a))
	}
	return json.Marshal(struct {
		Version        int      `json:"version,case:strict"`
		Revision       int      `json:"revision,case:strict"`
		Found          *bool    `json:"found,case:strict"`
		ResolvedAt     string   `json:"resolved_at,case:strict"`
		MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
	}{a.Version, a.Revision, a.Found, a.ResolvedAt, a.MustUnderstand})
}

// Check reports the first rule of read-answer.schema.json that the answer breaks and
// that the schema does not express for a decoded value: with Found set, Found is false
// and Content is empty; with Found nil, the content is UTF-8 of at most
// [ReadContentMaxBytes] bytes without a NUL, counted in bytes, where the schema counts
// characters.
func (a ReadAnswer) Check() error {
	if a.Found != nil {
		if *a.Found || a.Content != "" {
			return errors.New("found is set, and it is not false or content is not empty")
		}
		return nil
	}
	if len(a.Content) > ReadContentMaxBytes || !utf8.ValidString(a.Content) || strings.ContainsRune(a.Content, 0) {
		return fmt.Errorf("the content is not UTF-8 of at most %d bytes without a NUL", ReadContentMaxBytes)
	}
	return nil
}

// Refusal is the body of Qory Apiary's refusal of an adapter's request, and of an
// adapter's refusal of a call of Qory Apiary, refusal.schema.json.
type Refusal struct {
	Error string `json:"error,case:strict"`
	// MustUnderstand lists the members of the document that the reader must understand, as
	// JSON Pointers counted from the document: see [CheckMustUnderstand].
	MustUnderstand []string `json:"must_understand,omitempty,case:strict"`
}

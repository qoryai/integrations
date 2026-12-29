package contracts

import "encoding/json"

// The codes of a [MemberRefusal] that only this contract has, each with status 409.
const (
	// MemberNoMail refuses POST /v1/login/code when Qory Apiary has no mail set up,
	// whatever the address.
	MemberNoMail = "no_mail"
	// MemberSeveralWorkspaces refuses a take when several workspaces that the member
	// reaches fit.
	MemberSeveralWorkspaces = "several_workspaces"
	// MemberSeveralTickets refuses a take when its key fits several tickets that the
	// member reaches.
	MemberSeveralTickets = "several_tickets"
	// MemberCannotTakeIn refuses a take when the ticket cannot be taken in.
	MemberCannotTakeIn = "cannot_take_in"
	// MemberWorkItemClosed refuses a take or a decide of a work item that is closed,
	// finished or undone.
	MemberWorkItemClosed = "work_item_closed"
	// MemberEnforced refuses a take when the workspace or the target is set to Enforce.
	MemberEnforced = "enforced"
	// MemberWorkItemTaken refuses a take, a decide or a hand back when another member has
	// the work item.
	MemberWorkItemTaken = "work_item_taken"
	// MemberRunActive refuses a take while a run of the work item is on a machine.
	MemberRunActive = "run_active"
	// MemberChanged refuses a decide when the state is no longer the one of Seen, or the
	// act is not in Acts: an approval, or one that the member may no longer do. Nothing is
	// done.
	MemberChanged = "changed"
	// MemberNotTaken refuses a decide when nobody has the work item.
	MemberNotTaken = "not_taken"
)

// MemberLoginCode is the body of POST /v1/login/code, member/v1 login-code.schema.json,
// unsigned: a member who logs in from the terminal asks for a code by email.
type MemberLoginCode struct {
	Version int    `json:"version,case:strict"`
	Email   string `json:"email,case:strict"`
}

// MemberLoginCodeAnswer is the body of the 200 answer to POST /v1/login/code, member/v1
// login-code-answer.schema.json, the same for every address. The emailed code works only
// together with Attempt.
type MemberLoginCodeAnswer struct {
	Version int    `json:"version,case:strict"`
	Attempt string `json:"attempt,case:strict"`
}

// MemberLogin is the body of POST /v1/login, member/v1 login.schema.json, unsigned. It
// has either Password, or Attempt and Code. Password and Code are secret: write neither
// to a log or an error.
type MemberLogin struct {
	Version  int    `json:"version,case:strict"`
	Email    string `json:"email,case:strict"`
	Computer string `json:"computer,case:strict"`
	Password string `json:"password,omitempty,case:strict"`
	Attempt  string `json:"attempt,omitempty,case:strict"`
	Code     string `json:"code,omitempty,case:strict"`
}

// MemberLoginAnswer is the body of the 201 answer to POST /v1/login, member/v1
// login-answer.schema.json. EnrolmentCode is the code with which qory enrols the member
// key. It is secret: write it to no log and no error. Member is untrusted text to show as
// data.
type MemberLoginAnswer struct {
	Version       int    `json:"version,case:strict"`
	EnrolmentCode string `json:"enrolment_code,case:strict"`
	Member        string `json:"member,case:strict"`
}

// Member is the body of the signed 200 answer to GET /v1/member, member/v1
// member.schema.json: whose member key signed the request, and the name of that key.
// Member is untrusted text to show as data.
type Member struct {
	Version  int    `json:"version,case:strict"`
	Member   string `json:"member,case:strict"`
	Computer string `json:"computer,case:strict"`
}

// MemberTake is the body of the signed POST /v1/work-items/take, member/v1
// take.schema.json: a member takes a work item into a program on the member's computer.
// Exactly one of WorkItemNumber and Ticket is set.
type MemberTake struct {
	Version        int    `json:"version,case:strict"`
	Time           string `json:"time,case:strict"`
	WorkItemNumber int64  `json:"work_item_number,omitempty,case:strict"`
	// Ticket is the key or the address of the ticket, as the member typed it.
	Ticket string `json:"ticket,omitempty,case:strict"`
	// Workspace is <organisation>/<workspace>, and empty when the member named none.
	Workspace string `json:"workspace,omitempty,case:strict"`
	// Address is the place that the member works in, such as the repository of the
	// checkout, and nil when qory reads none.
	Address *TargetAddress `json:"address,omitempty,case:strict"`
	Runtime string         `json:"runtime,case:strict"`
	// CancelRun is RunID of the refusal [MemberRunActive], when the member agreed to
	// cancel that run. qory sends it with each take until the answer has no
	// WaitsFor. Any other value cancels nothing.
	CancelRun string `json:"cancel_run,omitempty,case:strict"`
}

// The values of [MemberTakeAnswer] WaitsFor.
const (
	// MemberWaitsForRun: the run on a machine that the member cancelled is still stopping.
	MemberWaitsForRun = "run"
	// MemberWaitsForHarness: Qory Apiary is still reading the harness.
	MemberWaitsForHarness = "harness"
	// MemberWaitsForBase: the checks of the base fail.
	MemberWaitsForBase = "base"
	// MemberWaitsForWritePlace: a run of another work item holds the place that the
	// run writes to.
	MemberWaitsForWritePlace = "write_place"
)

// MemberTakeAnswer is the body of the signed 200 answer to POST /v1/work-items/take,
// member/v1 take-answer.schema.json: the work item that the member has, and its run or the
// decision that waits for the member. At most one of WaitsFor, Run and Decision is set.
// With WaitsFor, qory sends take again until the answer has none. With none of the three,
// nothing is due, and State of Stage says why.
type MemberTakeAnswer struct {
	Version   int            `json:"version,case:strict"`
	Workspace string         `json:"workspace,case:strict"`
	WorkItem  MemberWorkItem `json:"work_item,case:strict"`
	Since     string         `json:"since,case:strict"`
	Stage     MemberStage    `json:"stage,case:strict"`
	WaitsFor  string         `json:"waits_for,omitempty,case:strict"`
	Run       *MemberRun     `json:"run,omitempty,case:strict"`
	// Decision is what waits for the member when no run is live.
	Decision *MemberDecision `json:"decision,omitempty,case:strict"`
}

// MemberWorkItem is the work item of a [MemberTakeAnswer].
type MemberWorkItem struct {
	ID     string `json:"id,case:strict"`
	Number int64  `json:"number,case:strict"`
	URL    string `json:"url,case:strict"`
}

// MemberStage is the stage of the work item of a [MemberTakeAnswer]. For a work item in
// no stage, each pointer is nil.
type MemberStage struct {
	ID             *string `json:"id,case:strict"`
	Name           *string `json:"name,case:strict"`
	Slug           *string `json:"slug,case:strict"`
	Round          *int    `json:"round,case:strict"`
	Rounds         *int    `json:"rounds,case:strict"`
	State          *string `json:"state,case:strict"`
	CriteriaLocked bool    `json:"criteria_locked,case:strict"`
}

// MemberRun is the live run of a [MemberTakeAnswer]. RunID is the UUID in the addresses of
// the run's calls. Session is the number of the next session. NextSession is the newest
// next-session answer of the run, and nil when there was no request. A nil PushedCommits
// is written as the empty list.
type MemberRun struct {
	RunID         string               `json:"run_id,case:strict"`
	Documents     Documents            `json:"documents,case:strict"`
	Session       int                  `json:"session,case:strict"`
	NextSession   *NextSessionAnswer   `json:"next_session,omitempty,case:strict"`
	PushedCommits []MemberPushedCommit `json:"pushed_commits,case:strict"`
}

// MarshalJSON writes r, with a nil PushedCommits as the empty list, which the schema
// accepts, in place of null, which fails the schema.
func (r MemberRun) MarshalJSON() ([]byte, error) {
	type plain MemberRun
	if r.PushedCommits == nil {
		r.PushedCommits = []MemberPushedCommit{}
	}
	return json.Marshal(plain(r))
}

// MemberPushedCommit is a commit that the run of a [MemberRun] reported.
type MemberPushedCommit struct {
	Collection string `json:"collection,case:strict"`
	WritePath  string `json:"write_path,case:strict"`
	System     string `json:"system,case:strict"`
	Path       string `json:"path,case:strict"`
	Commit     string `json:"commit,case:strict"`
	RunID      string `json:"run_id,case:strict"`
	Cancelled  bool   `json:"cancelled,case:strict"`
	At         string `json:"at,case:strict"`
}

// The values of [MemberDecision] Kind. A reader accepts another one, and shows the words
// and the acts of the decision.
const (
	// MemberDecisionAnswers: the stage waits for answers to its open questions.
	MemberDecisionAnswers = "answers"
	// MemberDecisionApproval: the stage waits for a yes to its outputs, which the member
	// gives on the work item's page.
	MemberDecisionApproval = "approval"
	// MemberDecisionStopped: the stage stopped, and a person says how it goes on.
	MemberDecisionStopped = "stopped"
)

// MemberDecision is the decision of a [MemberTakeAnswer]: what the member needs to decide,
// and what the member may do now. The texts of Questions, Notices, Reason, Findings
// and WaitingComments, Mark and the file names of Outputs, Label and Starts of Acts, and
// OnPage are untrusted text to show as data.
type MemberDecision struct {
	Kind string `json:"kind,case:strict"`
	// Seen is a mark of the state that this decision shows, all but the notices of the kind
	// [MemberNoticeChangedSince]. Of a change request it covers only which one it is and
	// whether it is open, accepted or closed: its checks and its base change by themselves.
	// qory sends it back in [MemberDecide], unchanged.
	Seen string `json:"seen,case:strict"`
	// Questions are the open questions that the member may answer here. At an approval or a
	// stopped stage they are questions of another process of the work item.
	Questions []MemberQuestion `json:"questions,omitempty,case:strict"`
	// Outputs are the versions that an approval covers.
	Outputs []MemberOutput `json:"outputs,omitempty,case:strict"`
	// Notices are what else the work item's page shows for this decision, in the order of
	// the page.
	Notices []MemberNotice `json:"notices,omitempty,case:strict"`
	// Reason is why the stage stopped, in the words of the work item's page. Findings are,
	// for a stopped stage, every open finding, blocking or not, that is closed when the
	// member accepts the stage as it is, and at an approval the findings that are left
	// unfixed.
	Reason   string    `json:"reason,omitempty,case:strict"`
	Findings []Finding `json:"findings,omitempty,case:strict"`
	// WaitingComments are the comments from outside Qory Apiary that no run works on until
	// the member runs the stage again.
	WaitingComments []MemberWaitingComment `json:"waiting_comments,omitempty,case:strict"`
	// Acts are what this member may do now in the program: what asks for more work or ends
	// it. A nil Acts is written as the empty list.
	Acts []MemberAct `json:"acts,case:strict"`
	// OnPage are the labels of the acts that this member may do now only on the work item's
	// page: what lets work pass a stage, such as "Approve". qory shows them with URL of the
	// work item.
	OnPage []string `json:"on_page,omitempty,case:strict"`
}

// MarshalJSON writes d, with a nil Acts as the empty list, which the schema accepts, in
// place of null, which fails the schema.
func (d MemberDecision) MarshalJSON() ([]byte, error) {
	type plain MemberDecision
	if d.Acts == nil {
		d.Acts = []MemberAct{}
	}
	return json.Marshal(plain(d))
}

// MemberQuestion is an open question of a [MemberDecision]. Options are at most 4, and none
// when the member writes the answer: a nil Options is written as the empty list. Follows
// are the ids of earlier questions that this one follows from.
type MemberQuestion struct {
	ID       string              `json:"id,case:strict"`
	Question string              `json:"question,case:strict"`
	Context  string              `json:"context,omitempty,case:strict"`
	About    MemberQuestionAbout `json:"about,case:strict"`
	Options  []MemberOption      `json:"options,case:strict"`
	Follows  []string            `json:"follows,omitempty,case:strict"`
}

// MarshalJSON writes q, with a nil Options as the empty list, which the schema accepts, in
// place of null, which fails the schema.
func (q MemberQuestion) MarshalJSON() ([]byte, error) {
	type plain MemberQuestion
	if q.Options == nil {
		q.Options = []MemberOption{}
	}
	return json.Marshal(plain(q))
}

// MemberQuestionAbout is what a [MemberQuestion] is about: the work item itself, with
// WorkItem true, or the output with Type and Name. Item is the id of one entry of that
// output, and empty when the question is about no entry.
type MemberQuestionAbout struct {
	WorkItem bool   `json:"work_item,omitempty,case:strict"`
	Type     string `json:"type,omitempty,case:strict"`
	Name     string `json:"name,omitempty,case:strict"`
	Item     string `json:"item,omitempty,case:strict"`
}

// MemberOption is an answer that the member can pick for a [MemberQuestion]. Proposal is
// the wording that the run proposes for an output.
type MemberOption struct {
	Title       string `json:"title,case:strict"`
	Explanation string `json:"explanation,case:strict"`
	Recommended bool   `json:"recommended,omitempty,case:strict"`
	Proposal    string `json:"proposal,omitempty,case:strict"`
}

// MemberOutput is one version of an output that an approval covers. VersionID and Filename
// of a file are in the address of the call that reads the file,
// GET /v1/work-items/<work_item_id>/artifacts/<version_id>/files/<filename>. Title is
// the output's name for people. Name and Type are not for people.
type MemberOutput struct {
	Title     string             `json:"title,case:strict"`
	Name      string             `json:"name,case:strict"`
	Type      string             `json:"type,case:strict"`
	VersionID string             `json:"version_id,case:strict"`
	Files     []MemberOutputFile `json:"files,case:strict"`
	// Change is [MemberOutputNew] or [MemberOutputChanged], what happened to the output since
	// the last approval by a person, and empty when nothing changed or no person approved
	// before.
	Change string `json:"change,omitempty,case:strict"`
	// Mark is the page's words when a person asked for the change. It is empty when the page
	// has none, also for an output that changed.
	Mark string `json:"mark,omitempty,case:strict"`
	// Earlier is the version that a person approved before, set exactly with
	// [MemberOutputChanged].
	Earlier *MemberEarlierVersion `json:"earlier,omitempty,case:strict"`
}

// MemberEarlierVersion is the version of a [MemberOutput] that a person approved before.
// The call that reads a file of the output serves it too.
type MemberEarlierVersion struct {
	VersionID string             `json:"version_id,case:strict"`
	Files     []MemberOutputFile `json:"files,case:strict"`
}

// MemberOutputFile is a file of a [MemberOutput] or a [MemberEarlierVersion]. Size is in bytes.
type MemberOutputFile struct {
	Filename string `json:"filename,case:strict"`
	Size     int64  `json:"size,case:strict"`
}

// MemberWaitingComment is a comment of a [MemberDecision] that a person wrote outside Qory
// Apiary. URL is the comment's page. Line is set only with File.
type MemberWaitingComment struct {
	AuthorName string `json:"author_name,case:strict"`
	Text       string `json:"text,case:strict"`
	URL        string `json:"url,case:strict"`
	File       string `json:"file,omitempty,case:strict"`
	Line       int    `json:"line,omitempty,case:strict"`
}

// The values of [MemberOutput] Change.
const (
	// MemberOutputNew: the last approval by a person did not have the output.
	MemberOutputNew = "new"
	// MemberOutputChanged: the last approval by a person had another version of the output.
	MemberOutputChanged = "changed"
)

// The values of [MemberNotice] Kind. A reader accepts another one, and shows its text.
const (
	// MemberNoticeQoryChanged: one thing that a run changed by itself since the last
	// approval by a person, with its reason.
	MemberNoticeQoryChanged = "qory_changed"
	// MemberNoticeMissingOutput: an output that is missing.
	MemberNoticeMissingOutput = "missing_output"
	// MemberNoticeUnreadComments: comments that an approval leaves unread.
	MemberNoticeUnreadComments = "unread_comments"
	// MemberNoticeApprovalBlocked: why the page does not offer Approve, or who can approve.
	MemberNoticeApprovalBlocked = "approval_blocked"
	// MemberNoticeChangeRequest: a change request of the stage, with its state. Where
	// change requests can pass the stage, it passes without an approval by a person once all
	// of them are accepted, such as merged, unless a blocking finding is open, a required
	// output is missing or a run is still going.
	MemberNoticeChangeRequest = "change_request"
	// MemberNoticeProposed: the track that a run proposed, with its reason when it gave
	// one. A track sets which stages the work item goes through after the approval.
	MemberNoticeProposed = "proposed"
	// MemberNoticeLookAt: a point to look at before the work is accepted. The sensitive
	// areas that the work touches are together one notice.
	MemberNoticeLookAt = "look_at"
	// MemberNoticeChangedSince: what changed since the member last looked at the work
	// item's page. Seen does not cover it.
	MemberNoticeChangedSince = "changed_since"
)

// MemberNotice is one line that the work item's page shows for a [MemberDecision]. Text is
// the page's words.
type MemberNotice struct {
	Kind string `json:"kind,case:strict"`
	Text string `json:"text,case:strict"`
}

// The values of [MemberAct] Answers and Comment.
const (
	// MemberActNone: the act does not take it.
	MemberActNone = "none"
	// MemberActOptional: the member may give it.
	MemberActOptional = "optional"
	// MemberActRequired: a decide without it is refused. For Answers, one answer is enough.
	MemberActRequired = "required"
)

// MemberAct is one act that the member may do now in the program. Label is the words of
// its button, in which the words of Qory Apiary come first, before words from outside.
// Starts is the page's words for what it starts, empty when it starts nothing. An act
// takes both answers and a comment only where one run reads both. When Answers and
// Comment are both [MemberActOptional], a decide with neither is refused.
type MemberAct struct {
	ID      string `json:"id,case:strict"`
	Label   string `json:"label,case:strict"`
	Starts  string `json:"starts,omitempty,case:strict"`
	Answers string `json:"answers,case:strict"`
	Comment string `json:"comment,case:strict"`
}

// MemberDecide is the body of the signed POST /v1/work-items/<work_item_id>/decide,
// member/v1 decide.schema.json: the act that the member picked in the program's dialog,
// never what a file or the agent says. Seen is Seen of the [MemberDecision], and Act is
// ID of the [MemberAct] that the member picked. Success is a signed 204 with no body, and
// qory then sends take again. A repeat of a decide that worked is refused with
// [MemberChanged], or with [MemberWorkItemClosed] when the act closed the work item: qory
// sends take again too.
type MemberDecide struct {
	Version int            `json:"version,case:strict"`
	Time    string         `json:"time,case:strict"`
	Runtime string         `json:"runtime,case:strict"`
	Seen    string         `json:"seen,case:strict"`
	Act     string         `json:"act,case:strict"`
	Answers []MemberAnswer `json:"answers,omitempty,case:strict"`
	// Comment is one text for the whole round.
	Comment string `json:"comment,omitempty,case:strict"`
}

// MemberAnswer is the answer to the [MemberQuestion] with that ID. Option is the title of
// the option that the member picked, or nil when the member wrote the answer in Note.
type MemberAnswer struct {
	ID     string  `json:"id,case:strict"`
	Option *string `json:"option,case:strict"`
	Note   string  `json:"note,omitempty,case:strict"`
}

// MemberHandBack is the body of the signed POST /v1/work-items/<work_item_id>/hand-back,
// member/v1 hand-back.schema.json: the member gives the work item back. Success is a
// signed 204 with no body, also when nobody has the work item.
type MemberHandBack struct {
	Version int    `json:"version,case:strict"`
	Time    string `json:"time,case:strict"`
}

// MemberRefusal is the body of a refusal of each call of the member contract, member/v1
// refusal.schema.json. Each member other than Error is set exactly with the codes that its
// comment lists.
type MemberRefusal struct {
	Error string `json:"error,case:strict"`
	// Workspaces are the workspaces that fit and that the member reaches, with
	// [MemberSeveralWorkspaces].
	Workspaces []string `json:"workspaces,omitempty,case:strict"`
	// Tickets are the addresses of the tickets that fit and that the member reaches, with
	// [MemberSeveralTickets].
	Tickets []string `json:"tickets,omitempty,case:strict"`
	// Reason is why the ticket cannot be taken in, a code, with [MemberCannotTakeIn].
	Reason string `json:"reason,omitempty,case:strict"`
	// Member is the member who has the work item, untrusted text to show as data, and
	// Since is when that member took it, both with [MemberWorkItemTaken].
	Member string `json:"member,omitempty,case:strict"`
	Since  string `json:"since,omitempty,case:strict"`
	// RunID is the run of the machine, a UUID, with [MemberRunActive].
	// Workspace is the workspace of the work item, as "organisation/workspace", also with
	// [MemberRunActive].
	RunID     string `json:"run_id,omitempty,case:strict"`
	Workspace string `json:"workspace,omitempty,case:strict"`
	// Scope is "workspace" or "target", what is set to Enforce, with [MemberEnforced].
	// Target is the name of the target, untrusted text to show as data, with Scope
	// "target".
	Scope  string `json:"scope,omitempty,case:strict"`
	Target string `json:"target,omitempty,case:strict"`
}

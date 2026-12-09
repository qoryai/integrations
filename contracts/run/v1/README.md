# Run contract, v1

What the control plane tells qory about a run, and what qory reports back. The files in
this directory are the schemas and the fixtures that a writer and a reader are tested
against. The folder `fixtures/check` has documents that the schema accepts and that the
`Check` method of their Go type refuses, because the schema cannot express the rule they
break: `Documents.Check`, `Findings.Check`, `FindingsPost.Check` and
`FindingsPostAnswer.Check`.

| Schema | Document |
|---|---|
| `documents.schema.json` | the run's documents, which the machine receives with the run key |
| `next-session-request.schema.json` | the request that qory sends before the first session and after a session ends |
| `next-session-answer.schema.json` | the next session of the run, or the end of the run |
| `next-session-refusal.schema.json` | the control plane's coded refusal of the request |
| `outcome.schema.json` | how the run ended |
| `findings.schema.json` | the findings of the run's work item, with their events, and the base of each target and name |
| `findings-post.schema.json` | the batch of events that qory writes about the findings |
| `findings-post-answer.schema.json` | the id of each new finding, and the open blocking findings of each stage |
| `findings-refusal.schema.json` | Qory Apiary's coded refusal of a findings request, or of a verdict |

## Settings of the workspace type

`type_settings` in the run documents and in the next-session answer contains the settings
that belong to the type of the workspace. This contract lists none of its members. The
process of the workspace type registers the schema of `type_settings`, and the schema of
the software factory requires `full_suite` in it.

## Build in a run

A run whose documents have `build` builds the environment image of its target in the run
and reports the result with Forager's `dev.qory.run.built`. Forager's contract defines
that event, not this one.

## Session numbers

A workflow session after session 1 starts only after a next-session answer with `next`
set to `session`. qory can run an agent hook as a session between two workflow sessions.
The hook session takes the next Forager session number, and qory sends no next-session
request for it, so the `session` numbers in the requests from 1 up can have gaps. The `session`
numbers in the answers are the control plane's sequence numbers and have none.

## Session 0

For every run of a work item that has a change request, and for every run whose run
documents have `change_requests`, the control plane sets `shared_run` to `true` in the run
documents, and qory sends the next-session request with `session` 0
before session 1. The request asks which session runs first. `state` and `reason` are `null`
when `session` is 0, and only then. The answer is the next-session answer, and its schema
does not change. The control plane sets no `shared_run`, or sets it to `false`, for an
Explore run and for a run with no change request and no `change_requests` in its run
documents.

- When the answer to the session-0 request sets a first session whose `workflow` is not the
  `workflow` of the run documents, the `workflow` of the run documents does not run, and the
  `session` of the answer is session 1.
- An answer to the session-0 request that is the end means that no session ran.
- A request with `session` 0 after the run reported a session gets 409 `session_mismatch`,
  unless it repeats a session-0 request that was answered. Then it gets the answer that was
  stored.

## The change request and the base in the request

The request can say what the merge of the base into the change request did, the merge that
qory made before session 1 or after the session. This section and its three members are
about the working folder `.`. For the other folders, see
[Change requests in other folders](#change-requests-in-other-folders).

- `draft_version` is the version of the change request that the session worked on. For a
  repository, it is the head commit at the end of the session, before the merge. It is for
  a session that ended, so a request with `session` 0 has none.
- `base` is the result of the merge: `current` when the change request already has the base,
  `merged` when qory merged the base into the change request, and `conflicted` when the merge
  stopped on a conflict and qory leaves it in progress.
- `base_version` is the version of the base that qory merged, or tried to merge. When
  `base` is `merged`, the control plane replaces the stored base of the findings with it
  (the entry of `bases` that has no `name`), so checks of scope and freeze measure from
  the new merge base, and `POST findings` no longer answers 409 `base_changed`. A
  `merged` request with no `base_version` replaces nothing. The control plane refuses a
  `base_version` that does not fit the stored base of the target's kind with 400
  `invalid_request`: for a repository, the base follows the grammar of `target_version` in
  `documents.schema.json`.
- For a target that is not a repository, qory leaves out `draft_version`, `base` and
  `base_version`.
- When the request has `session` 0 and the run documents have `base_held` `true`, or when the
  answer that started the session that ended has `base_held` `true`, qory made no merge, in
  any folder, and leaves out `base` and `base_version` of the request and of each entry of
  `change_requests`. `draft_version` stays for a session that ended. See
  [Holding the base merge](#holding-the-base-merge).

## Change requests in other folders

A run can work on change requests in several folders: the working folder `.`, and for each
other change request in the run documents the folder `.qory/change-requests/<name>`. The
working folder `.` is the folder where the run works. qory merges the base into each folder
separately. `draft_version`, `base` and `base_version` of the request are for the working
folder. The request may have `change_requests`, which says what the merge did in each other
folder.

- `change_requests` is a list of 1 to 16 entries. qory leaves it out when the run has no other
  folder: absent means none, and an empty list is refused, so there is one way to say none.
- An entry has `name`, required, and optionally `draft_version`, `base` and `base_version`.
- `name` is the folder's name, as qory gives it in the `qory.change_requests` member of the
  run's inputs: 1 to 64 characters, lower-case letters, digits and `-`, not starting with
  `-`. The control plane reads no meaning into it beyond telling the folders apart.
- `draft_version`, `base` and `base_version` of an entry have the limits and the left-out
  cases of the members of the request with the same names, for that folder. An entry leaves
  out `base` and `base_version` when qory made no merge in the folder, and when `base_held`
  holds the merge, as the request does. An entry of a request with `session` 0 has no
  `draft_version`. For a target that is not a repository, an entry has none of the three.
- No two entries have the same `name`. The schema cannot check that: a reader refuses a
  request that breaks it.
- qory lists `/change_requests` in `must_understand` whenever it sends `change_requests`,
  because a control plane that dropped the list would not see what the merge did in the
  other folders. A control plane that does not define the list refuses the request with 400
  `invalid_request`, by the rule in
  [Members a reader does not define](#members-a-reader-does-not-define). The schema cannot
  check that qory lists it.
- When `base` of an entry is `merged`, the control plane replaces the stored base of the
  findings of that folder with its `base_version`: the entry of `bases` with the same
  `name`. See [Findings](#findings).
- `must_understand` accepts `/change_requests`, `/change_requests/N`, and the members `name`,
  `draft_version`, `base` and `base_version` of an entry, where N is the entry's index.

An example, for a run with two other folders, after session 2: the merge in the first folder
brought in the base, and the second folder had it already.

```json
{
  "session": 2,
  "state": "succeeded",
  "reason": null,
  "draft_version": "0123456789abcdef0123456789abcdef01234567",
  "base": "current",
  "change_requests": [
    {
      "name": "r-1001-34-5d41402a",
      "draft_version": "fedcba9876543210fedcba9876543210fedcba98",
      "base": "merged",
      "base_version": "89abcdef0123456789abcdef0123456789abcdef"
    },
    {
      "name": "r-1001-35-7c6a180b",
      "draft_version": "0123456789abcdef0123456789abcdef01234567",
      "base": "current"
    }
  ],
  "must_understand": ["/change_requests"]
}
```

## Holding the base merge

qory merges the base into the change request before session 1 and after each workflow
session. The control plane can tell qory to make no merge: `base_held`, an optional boolean.
For example, the control plane sets it to `true` while the checks of the base fail. It
matters for a run whose run documents have `shared_run` `true`: a run with no `shared_run`
has no change request, no `change_requests` in its run documents and no answers.

- `base_held` is a member of the run documents and of a next-session answer that has `next`
  `session`. The answer that has `next` `end` has no `base_held`: an answer with `next`
  `end` and `base_held` is refused, as any answer with the members of both shapes is.
- With `true`, qory makes no merge, in the working folder and in every other folder. `false`
  and absent mean the same: qory merges the base as before.
- Each merge follows one `base_held`:
  - The merge before session 1 follows `base_held` of the run documents. It runs before qory
    sends the session-0 request.
  - The merge after a session follows `base_held` of the answer that started that session.
    The answer to the session-0 request starts session 1, whether or not its `workflow` is
    the `workflow` of the run documents.
  - The merge after a session is also the merge before the next session, because qory sends
    the next-session request after it.

  To hold the merge before session 1 and after it, the run documents and the answer to the
  session-0 request both set `base_held`.
- When qory makes no merge, it sends the next-session request without `base` and
  `base_version`, and each entry of `change_requests` without `base` and `base_version`. The
  request and each entry have `draft_version` for a session that ended.
- Each answer sets `base_held` anew: an answer without `base_held` means qory merges after
  its session, whatever the earlier answers set. `base_held` is the fact when the control
  plane answered. qory does not ask again at the end of the session.
- `must_understand` of the run documents and of the answer accepts `/base_held`.

## Change requests of a run

The run documents may have `change_requests`: the change requests that the run may write to,
besides what it delivers. It is a list of 1 to 16 items. A run that has none leaves the
member out: absent means none, and an empty list is refused, so there is one way to say
none. Each item has four required members and one optional member:

| Member | |
|---|---|
| `collection` | the ref of the collection that has the change request, with the rule of `target.collection` |
| `ref` | the change request's ref in that collection, 1 to 200 characters, the `ref` that a change in `POST /v1/changes-seen` and the `change_ref` of a work item event have |
| `write_path` | the path inside the collection where the run writes to update the change request, with the rule of `$defs.write_path` in the integration contract's `definitions.schema.json`: 1 to 255 characters (code points), with no control character, no U+2028 or U+2029, and no format character other than U+200C and U+200D. The control plane takes it from the `write_path` of the change in changes seen. For a pull request it is the head branch. |
| `why` | `source` when the work item came from this change request, `named` when a member named it for this run |
| `base_ref` | optional: the ref that the change request merges into, with the rule of `write_path`. The control plane takes it from the `base_ref` of the change in changes seen, and leaves it out when the change has none. For a pull request it is the branch that the pull request targets. qory merges the base into the change request before session 1 and after sessions, as `base_held` describes. When `base_ref` is absent, the base is the default of the collection. |

- qory writes only to the `write_path` of a listed item. It opens or updates no
  `change_request` entry for it.
- No two items have the same `collection` and `ref`. The schema cannot check that: a reader
  calls `Documents.Check` after it decodes the documents, and refuses documents that break it.
  The control plane writes no two such items.
- A run that lists change requests has `access` `write`, which the control plane sets. The
  schema does not check it.
- The control plane lists `/change_requests` in `must_understand` whenever it sets
  `change_requests`. A qory that does not define the list refuses documents that list it, by
  the rule in [Members a reader does not define](#members-a-reader-does-not-define). The
  schema cannot check that the control plane lists it.
- The control plane lists `/change_requests/N/base_ref` in `must_understand` whenever it sets
  `base_ref` for item N, because a qory that does not define the member would merge the wrong
  base. The schema cannot check that.
- `must_understand` accepts `/change_requests`, `/change_requests/N`, and the members
  `collection`, `ref`, `write_path`, `why` and `base_ref` of an item, where N is the item's
  index.

An example, for a run that works on a pull request that a person opened: the pull request is
`#34` in the collection `R_1001`, its head branch is `shop-12-delivery-date`, and it targets
the branch `release-2`.

```json
"change_requests": [
  {
    "collection": "R_1001",
    "ref": "#34",
    "write_path": "shop-12-delivery-date",
    "why": "source",
    "base_ref": "release-2"
  }
],
"must_understand": ["/change_requests", "/change_requests/0/base_ref"]
```

## The work item of a next session

For a run whose subject is a work item, `inputs.work_item.id` of each next-session answer
that has a next session is the id of that work item. qory stops the run and asks the person
to report the run to their Qory Apiary admin, when the answer has another id or has no
`inputs.work_item`.

## Members a reader does not define

A reader ignores a member that the schema of a document does not define, at any depth.
The rule covers the run documents, the next-session answer, the next-session request and
the three findings documents `findings`, `findings-post` and `findings-post-answer`. The
findings refusal has no `must_understand`.
It applies at the top level, and in `subject`, `build`, `run_settings`, each entry of `deliver`,
each item of `change_requests` of the run documents, each entry of `change_requests` of the
next-session request, `harness`, `model_choice` and each other object inside them.

- `must_understand` lists the members that the reader must understand. Each is a JSON
  Pointer ([RFC 6901](https://www.rfc-editor.org/rfc/rfc6901)) counted from the document,
  such as `/run_settings/runtime` or `/subject/kind`. Write a pointer once.
- A reader refuses a document whose `must_understand` lists a pointer to a member that
  it does not define. The schema accepts a pointer to a member that the schema defines.
- Another schema defines the members below `inputs`, below `type_settings` and below
  `harness.harness.extensions`. The schema accepts any pointer there. No Go reader
  refuses a pointer such as `/inputs/zz` or `/type_settings/zz`, because both are free
  maps of the run.
- The control plane refuses a request whose `must_understand` lists a pointer that it does
  not define, with 400 `invalid_request`. A batch's `dev.qory.run.exited` can have an
  outcome whose `must_understand` lists a pointer that the outcome schema does not
  define. The control plane answers that batch with `400 invalid_request`, as Forager
  defines for a body its contract refuses. This contract defines no body for that
  refusal.
- The outcome has the members `state`, `reason` and `exit_code` of Forager's
  `dev.qory.run.exited`. A reader of the data of that event ignores a member that
  Forager's schema does not define, unless the data's `must_understand` lists it. The
  outcome schema accepts a member that it does not define. The control plane reads `state`,
  `reason` and `exit_code` from the event.
- A reader refuses a bad value of a member that it defines.
- `minProperties` counts members, defined or not. A harness selection with only an
  undefined member reads as empty. `exclude: {"zz": 1}` leaves nothing out. `only: {"zz": 1}`
  takes nothing, because `only` leaves out everything it does not list.
  Go writes such a selection back as `{}`, which the schema refuses, because
  `minProperties` is 1.

Examples:

- A run document has a top-level member that an older qory does not define. The older
  qory ignores the member and runs as before.
- A run document has `/subject/language`, a member of the `subject` that an older machine
  does not define. The older machine ignores it.
- The run document lists `/subject/language` in `must_understand`. The older qory refuses
  the run documents, and the run ends with `run_documents_invalid`.

A control plane's tests check its documents against a closed copy of the schema. The
closed copy refuses a member that the schema does not define, so a misspelled member
fails the test. It covers each object of the schema and of the integration contract that
it reaches by reference. `contracts.CompileRunClosed` returns the closed copy of
`documents.schema.json`, `findings.schema.json`, `findings-post.schema.json`,
`findings-post-answer.schema.json`, `next-session-answer.schema.json`,
`next-session-request.schema.json` or `outcome.schema.json`.

`contracts.CheckMustUnderstand` applies the rule to a document that a reader decodes into
a Go type. It resolves each pointer through the `json` tags of the type.

## Next-session refusals

`next-session-refusal.schema.json` has nine codes. An unsigned 401 or 415 from Qory
Apiary is outside them, because the gateway always signs its requests and sends JSON.

`session_mismatch` (409) covers a `session` lower than the newest session that the run
reported. It also covers a request with `session` 0 after the run reported a session,
unless that request repeats a session-0 request that was answered. Then it gets the answer
that was stored.

## Findings

A finding is one problem that a reviewer, a check, a criterion, a scenario or a hook
raised about a target of the run's work item. Qory Apiary keeps the findings and mints
their ids. qory reads them with `GET /v1/runs/<id>/findings` and writes them with
`POST /v1/runs/<id>/findings`.

- A finding has a `state`: `open`, `fixed`, `dismissed` or `accepted`. Its `stage` is the
  stage that owns it. Only an open finding with `severity` `blocking` refuses the verdict
  `passed` of its stage. A finding of another stage, and a `non-blocking` finding, never
  does. A `needs-approval` finding never refuses the verdict `passed`: a person accepts it
  when they approve the stage, and the stage waits for that approval while the finding is
  open.
- An event is one line of the history of a finding. Events are only added. The `round` of
  an event is the `stage_round` of the work item when the event was written, and the
  `stage` is the stage that counts the round.
- qory writes `raised`, `repeated`, `replied_fixed`, `replied_disputed`, `closed_fixed`,
  `closed_dismissed` and `repeated_after_person_close`, and `reopened` when a reviewer
  repeats a finding that a run closed or a check fails again after `closed_fixed`. A person writes `dismissed_by_person`, `accepted`,
  `sent_back` and `reopened`. The run API does not write a person's events. Each event of
  a POST has `by`: the role of the session whose report the event comes from, such as
  `code-reviewer`, or the name of the check, such as `suite`. For a criterion, `by` is
  `locked-checks`, and for a scenario it is `demo-evidence`. Qory Apiary copies `by` to
  the `name` of the actor of the event that it writes. The actor of a person has no
  `name`.
- A finding that a person closed with `dismissed_by_person` or `accepted` cannot be
  reopened through the run API. A run that repeats it adds `repeated_after_person_close`,
  and the finding stays closed. `sent_back` keeps a finding open.
- A take in is one start of the work item in Qory Apiary. Taking the work item in again
  starts a new take in, and `findings` and `bases` are those of the current one.
- The work item snapshot is the answer to `GET /v1/runs/<id>/work-item`: the work item as
  the run reads it. This contract has no schema for the snapshot. Its `work_item` has
  `take_in`, an object with one member, `number`: the number of the take in that the work
  item is in when the run reads the snapshot, an integer from 1. Qory Apiary writes `take_in` on
  every read of the snapshot, and qory reads it. `take_in` is an object, so that a later
  member, such as an id, can be added without a breaking change.
- The base of a target is the commit where the work branch of the take in was cut from the
  target's history. A take in that continues the branch of an earlier take in keeps that
  branch's cut, so the review after Verify shows what the branch adds that the target does
  not yet have, both take ins included. Qory Apiary stores it for each take in and each
  target and name from the first POST that has it. The same base again is accepted and
  changes nothing. A next-session request that reports `base` `merged` with a
  `base_version` replaces the stored base of the working folder, the entry with no `name`.
  The next item says the other folders. A POST with any other base that differs from the
  stored base is refused with 409 `base_changed`. A target with no earlier version has no
  entry in `bases`.
- A change request in a folder other than the working folder `.` has a base in `bases`:
  an entry with the same `target` and a `name`, the folder's name as qory gives it in the
  `qory.change_requests` member of the run's inputs (1 to 64 characters, lower-case
  letters, digits and `-`, not starting with `-`). An entry for the working folder has no
  `name`. No two entries have the same `target` and `name`. A `base_version`
  of an entry of `change_requests` in a next-session request replaces the stored base of the
  entry with that `name`, and the `base_version` of the request replaces the one that has
  no `name`. A writer lists `/bases/N/name` in `must_understand` whenever it sets `name`
  for entry N, so a reader that does not define it refuses the document instead of
  merging the bases of two folders. The schema cannot check that a writer lists it. For
  two folders of one repository:

  ```json
  "bases": [
    {
      "target": {"collection": "R_1001", "address": {"system": "code.example.com", "path": "acme/shop"}},
      "base": "0123456789abcdef0123456789abcdef01234567"
    },
    {
      "target": {"collection": "R_1001", "address": {"system": "code.example.com", "path": "acme/shop"}},
      "name": "r-1001-34-5d41402a",
      "base": "fedcba9876543210fedcba9876543210fedcba98"
    }
  ]
  ```
- `events` may be empty only when `bases` has at least one entry. For such a POST, Qory
  Apiary stores the bases and writes no event. A POST with no event and no base is
  invalid, and Qory Apiary refuses it with 400 `invalid_request`, with `bases` in `names`:
  add a base.

`POST` answers with `findings-post-answer.schema.json`. For a POST with no event,
`created` is empty. A stage with no open blocking finding has the count 0 in
`open_blocking`, or is not listed. qory sends a verdict `passed` for a stage only then.

### Findings refusals

`findings-refusal.schema.json` has four codes: `invalid_request` (400, with `names`),
`not_found` (404), `base_changed` (409) and `open_blocking_findings` (409). The other
members are as in Forager's link refusal. Qory Apiary answers a verdict `passed` of a stage
with `open_blocking_findings` while the stage owns an open blocking finding, at
`POST /v1/runs/<id>/verdict`. `stage` is the stage, and `findings` has the ids of up to 50
of the findings, and `message` is required. A verdict `changes-requested` or `escalate`
is not refused for this cause. The `message` has two lines. For two ids, they are:

```
Send changes-requested in place of passed: build has 2 open blocking findings.
  The open blocking findings are f1, f2.
```

For one id, they are:

```
Send changes-requested in place of passed: build has 1 open blocking finding.
  The open blocking finding is f1.
```

The schema cannot check that no two events of a batch have the same `ref`, that no two
findings have the same id, that no list of bases repeats a target and name, or that no list
of created ids or stages repeats an entry. `FindingsPost.Check`, `Findings.Check` and
`FindingsPostAnswer.Check` check them.

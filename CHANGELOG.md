# Changelog

Every release of the integration contract and its module, newest first, in the shape of
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The version numbers follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html); before 1.0 a minor release may
change what an existing reader or program relies on, and notes it under Upgrading.

## [Unreleased]

### Upgrading

- Read `by` of `instruction` in `explore/v1/inputs.schema.json` as optional, and `destinations`
  as a list that may be empty. Both happen only in inputs with `application`.
- Accept dots in `domain` when you read the run documents or the explore inputs, such as
  `qory.marketing`. A reader that checks it against the form without dots refuses such a run.
- Write `organisation_id` in each entry of the answer to `GET /v1/grants`. The member is
  required, so an answer without it breaks `grants.schema.json`. An adapter that decodes the
  answer into the Go type `Grants` reads it with an empty `OrganisationID` until Qory Apiary
  sends the member. An adapter that validates the answer against the schema needs a Qory
  Apiary that sends it.
- Refuse a next-session answer without `time_limit_minutes`, and a next-session or findings
  refusal without `from`, for a run on a machine. The schemas now accept both, for a run that
  a member has, so they no longer check it. In Go, a `NextSessionAnswer` with
  `TimeLimitMinutes` 0 and a `FindingsRefusal` with an empty `From` leave the member out.
- Start the `plan` of a workflow in `harness` with a letter, as qory's harness section does.
  A `plan` such as `1-build-plan` now fails `documents.schema.json`.
- Read `write_place` in the run documents, and write the run's changes to `write_place.ref`.
  Qory Apiary sets `write_place` on every run of a work item that has a target and lists
  `/write_place` in `must_understand`, so a qory that does not define it refuses the
  documents. Release qory first. Read `ref` of a `change_requests` item as optional for
  `why` `grouped`, and call `Documents.Check` for the new rules on a place. In Go,
  `RunChangeRequest.Ref` is left out of the JSON when it is empty.
- Send `started_by` with the `trigger` values `event` and `process`: `event` needs
  `started_by.event`, and `process` needs `started_by.run` and `started_by.process`. Run
  documents with either value and no such `started_by` break `documents.schema.json`.
- Copy `documents.schema.json`, and Forager's `enrolment.schema.json` that it refers to, with
  `findings.schema.json`. The `stage` of the findings refers to `$defs/stage_id` of
  `documents.schema.json`, and `started_by.run` refers to Forager's `enrolment.schema.json`, so
  a reader that copies only some schemas needs both.
- Write and read the `stage` of findings, of their events, of `open_blocking` and of the
  `open_blocking_findings` refusal as a stage id, `st_` and 10 characters, such as
  `st_8w3k0q9t2v`. A stage name such as `build` now breaks `findings.schema.json`. qory sends
  `process.stage` of the run documents as the `stage` of each finding that it raises.
- Write `handed_over` on every `change_request` entry of the change feed. The member is
  required, so Qory Apiary breaks `changes.schema.json` when it writes an entry without
  it. An adapter that does not read it keeps working and leaves the change request as it
  is. A version of Qory Apiary that stores one reply for each version id and
  `target.collection` must now record the reply of an entry written again, and an adapter
  replies for each entry. In Go, `Change.HandedOver` is a `bool` that a `change_request`
  entry writes when it is `false` too.
- Accept `session` 0, and a `null` `state`, in the next-session request. Before this
  release the request had `session` from 1 and a `state` of `succeeded`, `failed` or
  `cancelled`, so Qory Apiary refused `session` 0 with 400 `invalid_request`. It now
  answers a `session` 0 request, which asks which session runs first, and `state` and
  `reason` are `null` exactly then. A reader that decodes `state` as a string must accept
  `null`. In Go, `NextSessionRequest.State` is a `*string`, as `Reason` is, so a program
  that sets `State` passes the address of a string.
- Send and read the build of the environment image in `build` of the run documents. The
  top-level members `image_destination`, `environment_destination`, `environment_image`
  and `largest_prebuilt_image_bytes`, the step `prebuild`, `$defs/prebuild_inputs` and
  the Go fields `Documents.ImageDestination`, `Documents.EnvironmentDestination`,
  `Documents.EnvironmentImage` and `Documents.LargestPrebuiltImageBytes` are gone, and
  `step` has the one value `workflow`. A reader ignores a top-level `image_destination`
  as it ignores any member that the schema does not define. No release had them:
  `contracts/run/v1` is not in a tag.
- Read the `text` of a `change_request` entry as Markdown with no rule on its lines. The
  entry refused a line that starts with `<!-- qory:start -->` or `<!-- qory:end -->`.
  A `reply` whose `text` has such a line passes `changes.schema.json`. A kind that needs
  marker lines defines the rule: the artifact type of the kind and the adapter that
  applies it. The submit program contract keeps its marker lines.
- Take the draft names of the Go package from the submit program, not from the change
  request reply. `DraftOpen`, `DraftStateDraft`, `DraftStateOpen`, `DraftStateClosed`,
  `DraftStateMerged`, `DraftOpened`, `DraftUpdated`, `DraftKept` and `SubmittedDraft`
  are in `submit_program.go`, with the same values. The submit program uses all of them,
  and `SubmitResult.Draft` is a `*SubmittedDraft`. No Go name of the change request
  reply is a draft name.
- Take the rules of the `pull-request` kind from the artifact type of the kind and from the
  adapter that applies it, not from the README of the integration contract. The README had a
  section on the kind. It covered the members of `data`, how an adapter finds a change
  request by its branch, the block between the marker lines, the title rule and the members
  of the reply. The section is gone. The README keeps the rules of every change request, and
  the submit program section. No release had the section.
- Rename `$defs/draft_title` in `definitions.schema.json` to `$defs/change_title`. It is
  the title of a change request of any kind. It keeps the rule that `draft_title` had: 1
  to 256 characters on one line, the character rule of a prose line, and at least one
  character that is not a space. A schema with a `$ref` to `draft_title` no longer
  compiles, so change each such `$ref`. No release had `draft_title`. The key
  `draft_title` of the submit program result stays, and has the rule of `change_title`.
- Change each reader and writer of the run documents from `submit` to `deliver`. No
  release had `submit`. `deliver` is a list of `{type, send}` entries, both members
  required, in place of the one object `{type, send}`. It has at most 16 entries, and at
  least 1 when it is present. `type` has the grammar of `submit.type`, and `send` has
  the values of `submit.send`. A run without `deliver` delivers nothing. `deliver` is
  present only on a run with `workflow` and with `access` `write`. No two entries have
  the same `type`. The schema cannot check that,
  so a reader calls `Documents.Check` after it decodes the documents. A reader ignores
  a `submit` member, because the schema does not define it. The closed copy that
  `CompileRunClosed` builds for a writer's test refuses it, and a reader refuses a
  `must_understand` that lists `/submit`. In Go, `Submit` and `Documents.Submit` are
  `Deliver` and `Documents.Deliver`, a `[]Deliver` with `Type` and `Send`, and
  `MaxDeliver` is 16. The submit program contract and its Go names stay.
- Read `read_targets` from the run documents when a run reads places beside its `target`.
  `read_targets` is a list of `{collection, address}` targets, in the form of `target`,
  with 0 to 20 entries, and `[]` is valid. The run only reads a place in `read_targets`:
  it changes, pushes and delivers nothing to it. `target` stays the one place where a run
  changes, and `access` applies to `target` only. `read_targets` is present with or
  without `target`. No two entries have the
  same `collection`, and no entry has the `collection` of `target`. The schema cannot
  check that, so a reader calls `Documents.Check` after it decodes the documents. An entry
  has no version: `target_version` applies to `target` only. In Go,
  `Documents.ReadTargets` is a `[]Target`, and `MaxReadTargets` is 20. The folder
  `fixtures/check` of the run contract has run documents that the schema accepts and
  `Documents.Check` refuses.
- Write and read `destinations` in the explore inputs. It is required, and it has 1 to 250
  entries. Each entry is a destination: `id`, Qory Apiary's id of a place, and `target`,
  the place as the adapter wrote it. An `id` is `tg_` and 16 characters, each a digit or a
  lower-case letter other than `i`, `l`, `o` and `u`. `target` of the inputs stays
  optional. No two entries are equal, and Qory Apiary drops the oldest comments, never a
  destination, to keep the inputs within their bound. Before this release the inputs had
  no list of destinations, and a writer without `destinations` fails the schema.
  `$defs/destination` in `definitions.schema.json` defines an entry. A document that an
  adapter writes keeps `target` with no `id`. In Go, `Destination` has `ID` and `Target`.
- Accept 1 to 250 `resources` in a `run-credential` call with `purpose` `work` and
  `access` `read`. Before this release a work call had exactly 1, and an adapter refused
  more with `400`. A work call with `access` `write` still has exactly 1, and a `harness`
  call has 1 to 64. All resources of a call are collections of one connection, the
  `connection_id` of the call. The answer is one credential. In an `apply` item of the
  answer, `paths` lists each template filled with the path of each resource. The answer
  has at most 16 `apply` items of 1 to 32 paths, 512 paths together, as the Forager
  contract limits it. An adapter covers N resources only when N × p + c ≤ 512. Here p is
  the number of path entries that one resource adds across all `apply` items. c is the
  number of paths that belong to no single resource, such as a template without
  `{target.path}`. It covers fewer when paths of different items cannot share one list of
  32. It refuses a call over its limit with `403 resource_not_covered`.
- Fill the source `apply` templates of a run with no target, such as Explore, for each
  resource of the `run-credential` call. Qory Apiary fills the templates of an item one
  after another, each for every resource. It splits the filled paths into items of at most
  32 paths. Before that, it drops a covered path among paths that share host, scheme,
  username, header and methods. A path of an item is dropped only when, on every host of
  the item, a path of the group of that host covers it. If it is covered on some hosts
  of the item and not on others, the adapter refuses the call with
  `403 resource_not_covered`. Of two equal paths, Qory Apiary keeps the first: the one of
  the earlier item in the description, then the earlier path in one item. Two items on one
  host that differ in scheme, username or header may not have equal, covered or
  overlapping paths. The adapter refuses such a call with `403 resource_not_covered`. The
  read access of the run covers every destination of the workspace from the start and does
  not grow during the session.
- The `address_path` definition of `definitions.schema.json` refuses `{` and `}` in the
  `address.path` of every target, and in `run.target` of `diagnostics.schema.json`.
  Before this release it accepted them. Qory Apiary fills a path template with that path,
  and Forager's `credential_paths` allows `{` and `}` only as the whole segment `{}`.
- Qory Apiary refuses a target path with a segment `.`, a backslash or a `%` before it
  fills a template. It refuses a first `/`, a final `/` and a segment that starts with `;`
  or `.;` too. Before this release it refused only `..`, `//`, `*`, `?`, `#` and a space
  character. Forager's `UnclearPath` refuses a filled path with a `.` segment, a
  backslash, `//`, or `%2f`, `%5c`, `%2e` or `%25` in any case. It also refuses a segment
  that is not empty when its part before the first `;` or `%3b`, in any case, is empty. It
  refuses the segment too when that part is a single dot or two dots. The refusals of `..`
  and `%` cover `..;x` and `%3b`.
- Handle the refusal `409 connection_held` of a grant report, and the reason
  `connection_held` of a connect return. Qory Apiary refuses a report with it when the
  connection has a grant that has not ended and the report has another `grant_ref`. A
  report with the same `grant_ref` replaces that grant. The text for the person is
  "Disconnect the account that is connected first, then connect again. A connection has
  one account." Before this release a connection had a list of grants, one for each
  external account. A connection has at most one grant that has not ended. The adapter
  treats `connection_held` as final, as `grant_taken`. Qory Apiary checks a report for
  `pass_unknown`, then `grant_taken`, then `connection_held`. `grant_taken` stays for a
  grant that another connection has.
- Read `full_suite` from `type_settings`, in the run documents and in the answer to the
  next-session call. `full_suite` at the top level is no member of either, so a reader
  ignores it, and the closed copy that `CompileRunClosed` builds for a writer's test
  refuses it. In Go, `Documents.FullSuite` and
  `NextSessionAnswer.FullSuite` are `Documents.TypeSettings` and
  `NextSessionAnswer.TypeSettings`, a `json.RawMessage`. `NextSessionAnswer` writes
  `type_settings` when it is set. An answer for a session no longer requires
  `full_suite`, and `type_settings` is optional in it: a session in a workspace that is
  not a software factory has no `full_suite`.
- Change each reader and writer of the `submission` entry of the change feed to the
  `change_request` entry. No release had the members that change here.
  - The `submission` entry kind is gone. So are `submissions: true` in the `source` role
    of a description and the reasons `branch_gone` and `forge_refused`. So is every member
    that was specific to a pull request.
  - `submission_id` is `change_request_id`, with the same `av_` pattern.
  - One entry has one `target`, a `{collection, address}`. A submission had `targets`, 1
    to 20, each with `system` and `path`.
  - `text.title` is `title`, and `text.description` is `text`. `previous_title` is
    `previous.title`, and `previous.address` is added.
  - A pull request has the members `target`, `title`, `text`, `commits`, `head`, `base`,
    `branch`, `base_branch`, `steps`, `draft` and `earlier_commits` in `data`. The
    artifact type of the entry's `change_kind` defines them. This contract does not list
    them.
  - `submissions: true` is `change_kinds`, a list of 1 to 16 kinds.
  - The reply `changes-submitted` has `change_request_id` and `target`. It has `address`
    (`url`, `ref`) and `action` (`created`, `updated` or `kept`) together, or both left
    out. It has `data`. Before, it had `targets` with `base`, `commits` and `draft`, and a
    draft's `opened` is `created`.
  - The failure `changes-failed` has `change_request_id` and `target`, where it had
    `submission_id`, `system` and `path`. Its reasons are `not_permitted`, `unreachable`,
    `target_gone`, `too_long` and `refused`.
  - In Go, `ChangeSubmission`, `SubmissionText`, `SubmissionTarget`, `SubmissionBase`,
    `SubmissionCommit`, `DraftRequest`, `DraftUpdate`, `SubmittedTarget` and
    `CommitAddress` are removed.
  - These members are removed too: `SubmissionID`, `PreviousTitle`, `Text` (a pointer)
    and `Targets` of `Change`; `SubmissionID`, `System` and `Path` of `ChangesFailed`;
    `SubmissionID` and `Targets` of `ChangesSubmitted`.
  - `ChangeRequest`, `ChangeAddress`, `ChangePrevious`, `ChangeCreated`, `ChangeUpdated`
    and `ChangeKept` are added. `Change` has `ChangeRequestID`, `ChangeKind`, `Target`,
    `Title`, `Text` (a string), `Previous` and `Data`. `ChangesFailed` has
    `ChangeRequestID` and `Target`. `ChangesSubmitted` has `ChangeRequestID`, `Target`,
    `Action`, `Address` and `Data`.
  - `DraftOpen` stays as the value of `QORY_SUBMIT_DRAFT`.
- Stop relying on this contract for the numbers inside the `data` of a change request.
  The integer rule (a number has no fraction or exponent) does not apply inside `data`,
  so a bid of `1.25` is valid. The artifact type of the kind checks the numbers.
  JSON Schema counts `34.0` as an integer, so a schema with `type: integer` accepts
  `34.0`. The rule that Qory Apiary enforced for `draft.number` and `earlier_commits` no
  longer reaches them. No object inside `data` repeats a member, at any depth, and
  Qory Apiary refuses a repeat, 400 `invalid_request`.
- Change each reader and writer of the run documents from step `explore` to step
  `workflow`, and from `work_item` to `subject`. `step` was a pattern. It is the closed
  enum `workflow`, so a document with step `explore` fails
  `documents.schema.json`. A step `workflow` runs the workflow named in `workflow`. A step
  `workflow` requires `workflow`. `workflow` still requires `harness_hidden`, and
  `harness` or `target_version`. `run_settings`, `time_limit_minutes`, `shared_run` and
  `type_settings` apply to every step `workflow`.
  `subject` is `{kind, id, url, title}`, and a document with `work_item` and no
  `subject` fails the schema. `kind` is a snake_case string of at most 64 characters,
  with `work_item` as its first value. `id` is 1 to 200 characters on one line, and
  starts with `wi_` when `kind` is `work_item`. `url` and `title` are optional. `title`
  narrows from 1 to 1024 characters, line breaks allowed, to 1 to 256 characters on one
  line. The optional `trigger` is a snake_case string of at most 64 characters. Its
  first value is `take_in`: Qory Apiary took in the subject. In Go, `contracts.WorkItem`
  is removed. `contracts.Subject` has `Kind`, `ID`, and the optional `URL` and `Title`.
  `contracts.Documents` has `Subject` and `Trigger` in place of `WorkItem`.
  `explore/v1/inputs.schema.json` keeps its `work_item`, and `inputs.work_item.id` is
  `subject.id` when `subject.kind` is `work_item`.
- Update a reader of the run documents to this `documents.schema.json` before Qory Apiary
  writes `deliver`, `write-no-push` in `access`, or `write-no-push` in the `access` of a
  workflow in `harness`, to the run documents: a reader that checks the run documents
  against an earlier copy refuses each of them.
- Rename three members, which this module had after 0.3.0 and before this release, and
  drop one. In the run documents, a workflow of a `harness` section has no `time_limit`,
  and has `plan` and `tier`; a workflow with `time_limit` fails `documents.schema.json`.
  `HarnessWorkflow` no longer has `TimeLimit`, and has `Plan` and `Tier`.
  `time_limit_minutes` stays the time limit of a session. In the machines contract,
  `key` of `make` and of each machine of the `list` answer is `dispatch_id`; a request
  or answer with `key` fails its schema. `MachinesMake.Key` and `Machine.Key` are
  `DispatchID`. In the diagnostics, `run.machine.key` is `run.machine.type`; a document
  with `key` passes the schema, which accepts a member it does not define, so a reader
  that reads `key` finds none.
- Change each reader and writer of a target to `{collection, address}`. `$defs/target` in
  `definitions.schema.json` has `collection` and `address`. `contracts.Target` has
  `Collection` and `Address`, a `*TargetAddress` with `System` and `Path`. A target with
  `system` and `path` and no `collection` fails `source-collections.schema.json`,
  `source-items.schema.json`, `explore/v1/inputs.schema.json`, `documents.schema.json`
  and the `run.target` of `diagnostics.schema.json`. A `change_request` entry, its reply
  and its failure report use this `target`. `$defs/system` is the host name that
  `$defs/target/properties/system` was.
- Write the `run.target` of a diagnostics document by the new rules. `address.system` is a
  lower-case host name, `^[a-z0-9.-]{1,253}$`. The schema refuses an upper-case host, a
  port and a non-ASCII host. `address.path` has 1 to 200 characters and no control character,
  U+0000 to U+001F or U+007F. The schema refuses a path of 201 to 256 characters, which
  the earlier limit of 256 allowed.
- `contracts.Compile` asserts the `format` keyword, so `conformance.Description`,
  `integration-conformance` and a check against an integration contract schema refuse
  values they accepted before: a malformed URI or date in an integration document, such
  as the `created_at` `2026-02-30T00:00:00Z`, and a `pattern` in a description's
  `settings` that is not a valid regular expression.
- `conformance.Description` and `integration-conformance` refuse a description that goes
  past a limit of `description.schema.json`, and `release.yml` publishes nothing for one:
  more than 262144 bytes, bytes that are not UTF-8, a `\u` escape of a lone surrogate, an
  object that repeats a member, a string or member name of more than 16384 bytes, more
  than 4096 JSON values, more than 64 levels of nesting, or an array or object with more
  than 1024 entries.
- Add each host in the `credential` role's `hosts` to `egress_hosts`.
  `conformance.Description` refuses a credential host without an equal entry there, so a
  description of 0.3.0 with a `credential` role and no `egress_hosts` fails the check.
  `conformance.Description` also refuses a credential host with `*.` in front, and a
  credential host that an `egress_hosts` entry cannot be, such as `localhost` or a single
  label.
- The module requires Go 1.27.4 or later (`go 1.27.4` in `go.mod`), because Forager does.
  An integration that requires this module builds with Go 1.27.4 or later. `go.yml` runs
  its job in `ghcr.io/qoryai/ci-images:golang-1.27.4`, by digest. That image has Go
  1.27.4, and `go.yml` sets `GOTOOLCHAIN` to `go1.27.4+auto`, so a job downloads a newer
  Go when the `go.mod` of the calling repository requires one.
- The module requires Go 1.27.5 or later, in place of 1.27.4. A program that builds this
  module now needs Go 1.27.5 or later. That version fixes two vulnerabilities in Go's
  standard library that `govulncheck` reports for this module: GO-2026-7038, where crafted
  JSON makes a decoder use too much memory and CPU, and GO-2026-7052, where many HTTP
  trailers use too much CPU. `go.yml` runs its job with Go 1.27.5 too.
- Run documents have no top-level `stack` and no `stack_reference`, members that this
  module had after 0.3.0 and before this release. A reader takes the harness from the
  harness file of the target at `target_version`, or from `harness`, as Added describes.
  A run with `workflow` has `harness`, `target_version` or both. In Go, `Documents.Stack`
  and `Documents.StackReference` are removed, and `Documents.TargetVersion` and
  `Documents.Harness` are added.
- If an adapter follows the adapter contract as this module had it after 0.3.0, change
  the adapter in three ways. Accept change feed entries of the kind `grant`, which the
  feed has. After the adapter mints a linked connect return, report the grant with `POST
  /v1/grants`, read `GET /v1/grants` when the adapter starts, follow the `grant`
  entries, and match the adapter's state to that copy. Accept a connect pass for a live
  connection, which connects one external account to a connection, or replaces the grant
  of that account.
- If an adapter follows the adapter contract as this module had it after 0.3.0, add two
  members, because the schemas require them. In each grant report, `POST /v1/grants`,
  send `account`, `{ref, title}`: `ref` is the external account's id at the source, and
  `title` is its display name, one line. In each collection of
  `POST /v1/source-collections`, send `grant_ref`, the grant under the same connection
  that covers the collection. List a collection only after Qory Apiary accepts the report
  of its grant: Qory Apiary refuses a part that contains a `grant_ref` its copy of grants
  does not have under that connection, `400 invalid_request`. In Go, `Grant.Account`,
  `Account` and `Collection.GrantRef` are added.
- If an adapter ends one grant of a connection, as when one external account withdraws
  the access it gave at the source, send `POST /v1/grants/end` with `connection_id` and
  `grant_ref`, instead of `POST /v1/connections/disconnect`, which ends the whole
  connection. Qory Apiary ends that grant and the collections whose `grant_ref` in the
  latest listing that contains them is that grant's, and the connection stays. It refuses
  a `grant_ref` its copy of grants does not have under that connection, `409
  grant_unknown`, which the adapter takes as the grant ended. In Go, `GrantEnd` is added.
- If a run or a reader follows the explore contract as this module had it after 0.3.0,
  change it, because `contracts/explore/v1` stays at revision 1 with a new shape.
  `result.schema.json` is removed, because the run pushes its outputs, the proposal and
  the questions, as artifacts with `qory artifact push`, and the next run reads their
  newest versions with `qory artifact pull`. An artifact is a named output of a work
  item, such as the proposal. Qory Apiary stores each version of it, and each version is
  one or more files. In `inputs.schema.json`, `answers` and `run.of` are removed; members'
  answers are in the newest version of the `questions` artifact. `run.attempt` has no
  maximum. Without `ticket`, `comments` must be empty and `comments_omitted` must be 0.
- If an adapter follows the adapter contract as this module had it after 0.3.0, change it
  to post the comments that a person writes in Qory Apiary on a work item taken in from an
  item at the source. `changes.schema.json` has the entry kind `comment`, with
  `comment_id`, `ref`, `author_name` and `body`. Set `comments: true` on the `source` role
  to receive `comment` entries; an adapter that does not set `comments: true` never
  receives a `comment` entry. Without `comments: true`, the source takes no comment from
  Qory Apiary, so the adapter cannot post comments there, and the comment stays in
  Qory Apiary only. An adapter that sets `comments: true` and checks the feed against the
  earlier `changes.schema.json` fails on the first `comment` entry and stops advancing its
  cursor. Post each `comment` entry on its item as the integration's account: the first
  line `<author_name> wrote in Qory Apiary:`, then an empty line, then `body` unchanged.
  Qory Apiary sends `author_name` as it is, with no escaping. Write it in that line as
  plain text: escape each character or sequence that the format of the source's comments
  would read as markup, as a mention, or as a link, such as a code fence or a reference to
  another item for a source whose comments are Markdown. Keep the escaped name, the other
  22 characters of the first line, the two line breaks after it, and the mark with any
  line break before it at most 536 characters together: the room that `body`, at most
  65000 characters, leaves of the 65536 characters of a comment. An escape of at most 3
  characters for each character of the name, such as a backslash before a character and a
  zero-width space after it, keeps a name of 100 characters at most 300 characters. A
  numeric character reference for every character makes the name 500 characters or more
  and leaves too little room for the mark. Put a mark that contains the `comment_id`
  in the posted comment, in a form that the source keeps and that, where the source
  allows, people who read the comment do not see. Before you post, check the item
  for a comment with that mark, so the comment of a post whose result is unknown,
  such as one that timed out, is not posted a second time. Send the posted comment
  back with `POST /v1/source-items/comments`, and set `comment_id` on that
  comment in every request that contains it. After a failure that trying again cannot
  fix, or when your retries end, send `POST /v1/work-items/changes/failed` with
  `comment_id` and a `reason`: `item_gone`, `not_permitted`, `too_long` or `unreachable`.
  A feed answer ends before its body passes 4194304 bytes (4 MiB), and has at least one
  entry whenever the feed has an entry of a kind that the revision in the request's
  `X-Qory-Contract-Version` defines after the cursor; read the next entries from its
  `cursor`. In Go, `ChangeComment`, `Change.CommentID`, `Change.AuthorName`,
  `Change.Body`, `Comment.CommentID` and `ChangesFailed` are added.
- If a program builds or reads the `bind` of the `harness` of the run documents in Go,
  use `BindValue` for each role. `HarnessSection.Bind` is a
  `map[string]map[string]BindValue`; after 0.3.0 and before this release it was a
  `map[string]map[string]string`. Set `BindValue.Name` for a role that is not a group,
  and `BindValue.Names` for a group role, which a list of agents fills.
- Update a reader of the run documents or of the next-session answer to this
  `documents.schema.json` and `next-session-answer.schema.json` before Qory Apiary sends a
  `time_limit_minutes` below 15. `time_limit_minutes` is the time limit of a session, from
  1 to 1440 minutes. Until this release the limit was 15 to 1440, and a reader built from
  an older copy of the schemas refuses 1 to 14.
- Change each reader of the documents of the integration, run, provisioner, machines and
  explore contracts. A reader ignores a member that its schema does not define, in any
  object. Before, these schemas and the objects inside them refused such a member.
  - The optional `must_understand` of a document lists the members that the reader must
    understand. Each is a JSON Pointer (RFC 6901) counted from the document, such as
    `/run_settings/runtime`. Before, it was a list of top-level member names.
  - A reader refuses a document whose `must_understand` lists a pointer to a member that
    it does not define. A reader still refuses a bad value of a member that it defines.
  - The schema accepts a pointer to a member that the schema defines. It accepts any
    pointer below `inputs`, below `type_settings`, below `harness.harness.extensions` and
    below the description's `settings`.
  - The description's `settings` stays the integration's settings schema. The `auth` and
    `format` of an API are defined by the Forager contract. A reader of `auth` ignores a
    member that Forager's schema does not define, unless `must_understand` lists it.
    `format` stays a fixed list, and a reader refuses an unknown `format`.
  - A reader refuses a pointer that has a line break, a `~` that is not `~0` or `~1`, or
    an empty name of a map key. `minProperties` counts members, defined or not. An object
    with only an undefined member, such as `{"zz": 1}`, reads as empty in two places.
    `previous` of a change then has no title and no address. A harness selection,
    `exclude` or `only`, then lists no part: `exclude` leaves nothing out, and `only`
    takes nothing. Go writes such a selection back as `{}`, which the schema refuses.
  - An answer with `next` `end` and a member of the session shape fails
    `next-session-answer.schema.json`, as before.
  - Each entry of the change feed has an optional `must_understand`. The answer has none.
    An adapter ignores an unknown member of the answer and of an entry of a defined kind.
    The detail of a refused entry has at most 1000 characters, and a pointer of more than
    300 bytes is cut.
  - An adapter skips and acknowledges an entry in two cases. The `kind` of the entry is
    one that its revision does not define, or its `must_understand` lists a pointer that
    the adapter does not define.
  - A `change_request` entry is the exception for a `must_understand` that the adapter
    cannot meet. The adapter reports it failed with `reason` `refused`
    (`changes-failed.schema.json`), and the `detail` starts with the fix.
  - The artifact type of the `change_kind` defines the members below the `data` of a
    `change_request` entry. The adapter checks those pointers.
  - `changes.schema.json` accepts any snake_case `kind` and checks the members of the
    seven kinds it defines.
  - The shared schemas `target`, `change_address`, `person` and `listing` in
    `definitions.schema.json` ignore an unknown member too, in every schema that refers
    to them, among them the explore inputs, `source-collections.schema.json` and
    `source-items.schema.json`.
  - Every other schema of the integration contract ignores an unknown member too:
    `adapter-secrets`, `adapter-secrets-answer`, `adapter-secrets-plaintext`,
    `connect-pass`, `connect-return`, `connections-disconnect`, `grant`, `grant-end`,
    `grants`, `read`, `read-answer`, `read-public`, `refusal`, `resolve`,
    `resolve-answer`, `run-credential`, `run-credential-answer`, `setup-pass`,
    `source-collections`, `source-item-comments`, `source-items` and
    `sources-disconnect`. Each has an optional `must_understand` at its root.
    A writer sends no key or secret in a member that the contract does not define. The schema refuses three members by name: `values` in the `sealed` of
    `adapter-secrets` and `adapter-secrets-answer`, `token` in an `apply` item, and
    `placeholders` in a credential. In this release `adapter-secrets` accepts and ignores
    a root member `values`, `secrets` or `plaintext`, which it refused before. It still
    refuses `values` inside `sealed`.
  - The replies `changes-submitted.schema.json` and `changes-failed.schema.json`, the
    body of `adapter.schema.json` and its `sync`, the request of the run contract, the
    seven schemas of the provisioner contract, the eleven schemas of the machines contract
    and the seven objects of `explore/v1/inputs.schema.json` ignore an unknown member. Each root of these, except the explore inputs, has an optional
    `must_understand`. The explore inputs use the list of the run documents.
  - The outcome of the run contract has the members `state`, `reason` and `exit_code` of
    Forager's `dev.qory.run.exited`. A reader of the data of that event ignores a member that
    Forager's schema does not define, unless the data's `must_understand` lists it. The
    outcome schema accepts a member that it does not define, and Qory Apiary reads
    `state`, `reason` and `exit_code` from the event.
  - A writer marks a member that the reader must read by listing its pointer in
    `must_understand`. The reader refuses a document that lists a pointer it does not
    define. A machines answer that lists such a pointer is a failure of kind `defect`.
    Qory Apiary refuses a release with such a pointer, 400 `invalid_request`, as it
    refuses any body that breaks its schema. A batch's `dev.qory.run.exited` can have an
    outcome whose `must_understand` lists a pointer that the outcome schema does not
    define. Qory Apiary answers that batch with `400 invalid_request`, as Forager defines
    for a body its contract refuses. This contract defines no body for that refusal. The
    contract describes no further handling for the provisioner claim answer and the
    provisioner refusal.
  - A writer's test validates against a closed copy of the schema, so a misspelled
    member fails it. The copy covers the schema and each schema of this repository that
    it refers to.
  - `conformance.Description` and `integration-conformance` validate a description
    against the closed copy.
  - `fixtures/closed` contains the documents that the schema accepts and the closed copy
    refuses: 142 documents in all contracts, of which 95 moved there from
    `fixtures/invalid`. These fixtures moved there because a retired or secret member
    was a refusal until this release: `claim-answer-run-id`, `release-with-retry`,
    `grant-end-with-pass-nonce`, `read-public-with-grant-ref`, `refusal-supported-member`,
    `sources-disconnect-with-reason`, the outcome `end_code`, `action` and `message`, the
    request `verdict` and `attempt`, and the machines `*-version.json` answers. The tests
    of the adapter `submit_module` and of the reply `targets` are inline in `run_test.go`
    and `change_request_limits_test.go`.
    They expect the reader to ignore the member. A reader ignores each of these members.
    Five removed fixtures came back:
    `documents-undefined-member.json`, `documents-subject-undefined-member.json`,
    `next-session-answer-undefined-member.json`,
    `next-session-answer-model-credential.json` and
    `description-source-undefined-member.json`.
  - `changes-unknown-kind.json` moved to `fixtures/adapter/changes/unknown-kind.json`.

### Added

- The README of the integration contract has a section on the role `model_provider`: the
  members, an example and the rules that `conformance` checks. Its table of the description
  has `product`. The guide, `docs/writing-an-integration.md`, and the README of the
  repository list all four roles.
- The application contract, `contracts/application/v1`: the calls with which an application
  connected to Qory Apiary starts work items, `GET /v1/application/processes` and
  `POST /v1/application/work-items`, follows them, reads their outputs, answers at its gate and
  closes them, with their refusals, and `GET /.well-known/qory-signing-keys`, the keys with
  which it checks the answers. In Go, `ApplicationBase`, `ApplicationFS`, `CompileApplication`,
  `ApplicationDocument`, a type for each body, such as `ApplicationStart`, and constants for
  the states, the decisions and the refusal codes.
- In the application contract, a start without `person` is refused with `403`
  `person_unknown`, and `503` `unavailable` is the refusal when Qory Apiary could not read or
  store something: send the request again later.
- A run can be for a work item that an application started. `explore/v1/inputs.schema.json` has
  `application`, with `name` and `reference`, in place of `ticket`. With it, `by` of
  `instruction` is absent when no person started the work item, and `destinations` may be
  empty. `trigger` of the run documents lists `application`, in Go `TriggerApplication`.
- The keys of a connection of an adapter with the role `application_adapter` can include keys for
  further accounts of the same business at the external system. The adapter checks each of
  them against the account's id, which the set has beside the key. The other keys are checked
  against the account of the connection's `grant_ref`, as before. Only descriptions change.
- A description may have the role `application_adapter`, for an adapter that serves an
  application connected to Qory. It has the members `description`, `program`, `setup`,
  `start`, `connect`, `disconnect`, `guide` and `secrets` of the `source` role, with `setup`
  optional, and `connection_secrets`: the names of the keys that the adapter stores for each
  connection, 1 to 16. The README describes how a person connects an organisation and
  changes a key.
- The adapter stores the keys of one connection with
  `POST /v1/connections/{connection_id}/secrets` and reads them back with a `GET` of that
  path. They have the limits and the seal of the adapter secrets, with the connection id bound
  into the seal, so the keys of one connection do not open for another. In Go,
  `ConnectionSecrets`, `ConnectionSecretsAnswer`, `ConnectionSecretsInfo`,
  `ConnectionSecretsUploadInfo` and `ConnectionSecretsAAD`.
- Qory Apiary answers `404 not_found` on `/v1/adapter/secrets` and
  `/v1/connections/{connection_id}/secrets`, `GET` and `POST`, to an adapter that it no longer
  has installed. The adapter uses and keeps no key, and asks again at its next fetch.
- Each entry of the answer to `GET /v1/grants` has `organisation_id`, the organisation in
  Qory that the connection belongs to, a UUID in lower case. In Go,
  `GrantEntry.OrganisationID`.
- The connect pass has `organisation_name`, 1 to 120 characters, for the adapter's page to
  show which organisation the person connects. It is optional in the schema. In Go,
  `ConnectPass.OrganisationName`.
- The run contract describes a run that a member has, in a program on the member's computer:
  the calls that qory sends for it, signed with the member key, with the query `session` and
  `time`, and `POST /v1/runs/<run_id>/end`, whose body is `outcome.schema.json`. Such a run has
  no `time_limit_minutes` in its documents and answers, and no `from` in its refusals. An entry
  of its `pushed-commits` may have `commits`, the newest commits of the push.
- `$defs/harness_workflow` of `documents.schema.json` has `reviewers`, optional, as a workflow
  has it in `qory-stack.yaml`: the names of the agents that review the work of the workflow, at
  least one, each once, and not beside `review_group`. It is for a run that a member has: a run
  on a machine does nothing with it. In Go, `HarnessWorkflow` has `Reviewers`, a slice, so `==`
  no longer compiles between two values of `HarnessWorkflow`.
- The member contract, `contracts/member/v1`: the calls that qory makes when a member logs in
  from the terminal, `POST /v1/login/code`, `POST /v1/login` and `GET /v1/member`, with their
  answers and refusals. In Go, `MemberBase`, `MemberFS`, `CompileMember`, `MemberDocument`,
  `MemberLoginCode`, `MemberLoginCodeAnswer`, `MemberLogin`, `MemberLoginAnswer`, `Member`,
  `MemberRefusal` and `MemberNoMail`.
- The run diagnostics have the parameter `events_before`: `GET
  /v1/runs/<run id>/diagnostics?events_before=<sequence>` returns the latest events of the
  run below that sequence, `events.schema.json`, with `version`, `events` and
  `events_omitted`. A reader gets every event of a long run with it, page by page. Each
  answer is at most 8 MiB and has at most 5000 events. A value that is not a whole number
  from 1 to 9223372036854775807, or a parameter given twice, is refused with 400
  `invalid_request` and the body of `runs-refusal.schema.json`. Without the parameter the
  answer does not change. In Go, `DiagnosticsQueryEventsBefore`.
- `run` of the run diagnostics may have `member_session`, with `since` and `runtime`, for a run
  that a member has in a program on the member's computer. Such a run has no `gateway`,
  `machine`, `model_keys`, `variables`, `qory_version` or `forager_version` in `run`, and no
  `log`, `machine_logs`, `events` or `events_omitted`. Its `dispatches` and
  `preparation.steps` are empty.
- The member contract has `POST /v1/work-items/take`, with which a member takes a work item
  into a program on the member's computer and gets its run, or the `decision` that waits for
  the member; `POST /v1/work-items/<work_item_id>/decide`, with which the member answers,
  comments or does another act that asks for more work or ends it, while an approval stays on
  the work item's page (`on_page`); `GET
  /v1/work-items/<work_item_id>/artifacts/<version_id>/files/<filename>`, a file of an output
  that waits for approval; and `POST /v1/work-items/<work_item_id>/hand-back`. The refusal
  `run_active` of a take has the `run_id` of the run on a machine and the `workspace` of the
  work item. In Go, `MemberTake`, `MemberTakeAnswer`, `MemberWorkItem`, `MemberStage`,
  `MemberRun`, `MemberPushedCommit`, `MemberHandBack`, the values `MemberWaitsForRun`,
  `MemberWaitsForHarness`, `MemberWaitsForBase` and `MemberWaitsForWritePlace`, and the
  refusal codes `MemberSeveralWorkspaces`, `MemberSeveralTickets`, `MemberCannotTakeIn`,
  `MemberWorkItemClosed`, `MemberEnforced`, `MemberWorkItemTaken`, `MemberRunActive`,
  `MemberChanged` and `MemberNotTaken`. For the decision, `MemberDecision`, `MemberQuestion`,
  `MemberQuestionAbout`, `MemberOption`, `MemberOutput`, `MemberEarlierVersion`,
  `MemberOutputFile`, `MemberNotice`, `MemberWaitingComment`, `MemberAct`, `MemberDecide`,
  `MemberAnswer`, and the values `MemberDecisionAnswers`, `MemberDecisionApproval`,
  `MemberDecisionStopped`, `MemberOutputNew`, `MemberOutputChanged`,
  `MemberNoticeQoryChanged`, `MemberNoticeMissingOutput`, `MemberNoticeUnreadComments`,
  `MemberNoticeApprovalBlocked`, `MemberNoticeChangeRequest`, `MemberNoticeProposed`,
  `MemberNoticeLookAt`, `MemberNoticeChangedSince`, `MemberActNone`, `MemberActOptional` and
  `MemberActRequired`.
- The run documents may have `unfinished_held`, an optional boolean. With `true`, when the run
  ends in a `state` other than `succeeded`, or with a `fault`, qory pushes neither what the
  agent left nor the commits since its last tested push. `false` and absent mean the same:
  qory does not hold them back. `must_understand` may list `/unfinished_held`. In Go,
  `Documents.UnfinishedHeld`.
- Two end codes in `outcome.schema.json` and in `contracts.EndCode`.
  `runtime_install_failed`: the runtime's program, such as Claude Code or Codex, could not
  be installed on the machine.
  `step_out_of_disk`: Forager stopped a step's container because the machine was almost out
  of disk space, or because the step wrote more than it may.
  The description of `machine_setup_invalid` no longer lists the runtime install: qory
  never sent that code for it.
- The run documents and the next-session answer may have `session_access`, `read` or
  `write-no-push`: the most that one session may do on the target. `access` stays the level of
  the run. One session of a run can then change the target, and the next only check the
  change. In the run documents, `session_access` is for session 1, and needs `access` and
  `shared_run` `true`. Without `session_access`, only the level of its workflow in the harness
  can lower the session below `access`, and an answer without it clears the one before. An
  answer with `next` `end` and `session_access` is refused. Qory Apiary lists
  `/session_access` in `must_understand` whenever it sends the member, so a qory that does not
  define it refuses the session. In Go, `Documents.SessionAccess` and
  `NextSessionAnswer.SessionAccess`.
- An adapter that receives webhooks takes the optional setting `webhook_url`, in the
  environment `QORY_<ADAPTER>_WEBHOOK_URL`: the full `https` address to which its system
  sends them. One public address can then receive the webhooks of all adapters.
- The contract defines the settings of an adapter that runs as a server, each in the
  environment variable `QORY_<ADAPTER>_<SETTING>`: `listen`, `state_dir`, `public_url` and
  `apiary_url`, and the optional `call_url`, `enrolment_code_file`, `webhook_url` and
  `state_copy_dir`. `call_url` is `<public_url>/v1/calls/`. An install can then start every
  adapter with the same variables, with only the adapter's name different. The install starts
  the adapter's image with the one argument `serve`.
- A `change.checks_failed` work item event with `state` `open` may have `failed_checks`, 1 to
  5 of the checks that failed, for the run that repairs them. Each has its `name` and an
  optional `log`, the end of the output of the step that failed, at most 65536 characters.
  The event is valid without it. When another check of the same version fails, the adapter
  sends another `open` event with the same `key`, a later `time` and the whole list. It
  replaces the stored `summary` and `failed_checks`, and starts no run. `must_understand`
  takes `/failed_checks` and the members below it. In Go, `WorkItemEvent.FailedChecks` and
  `EventFailedCheck`.
- The work item event kind `change.checks_passed`. `open` means that the change request has
  checks, every check of this version ended, and none failed. `cleared` means that a check
  of this version runs again or failed, or that another version replaced it. It never starts
  a run. An `open` event has `checks`, every check of the version, 1 to 1000, each with
  `name` and `state`, `passed` or `no_result`. When the list changes for the same version,
  the adapter sends another `open` event with the same `key`, a later `time` and the whole
  list, which replaces the stored `summary` and `checks`. The text on `key` now says that
  all three kinds on checks have the version that the checks ran on, exactly as a run
  reports it. The adapter sends nothing for more than 1000 checks or an event over 1 MiB,
  and on a new version it first sends `cleared` for the older version's open events of all
  three kinds, `change.checks_running` too. `must_understand` takes `/checks` and the
  members below it. In Go, `EventChangeChecksPassed`, `WorkItemEvent.Checks`, `EventCheck`,
  `EventCheckPassed` and `EventCheckNoResult`.
- A `change_request` entry may have `verification`, the outcome of checking the change
  request against the acceptance criteria. It has the `version` that was checked, the `url`
  of the work item, `criteria`, each with `text`, `state` and a `proof` list, possibly
  empty, and an optional `look_at`.
  The adapter keeps one comment with the outcome on the change request. Qory
  Apiary may write the entry of a version again when only `handed_over` or `verification`
  changed. `must_understand` takes `/verification` and the members below it. In Go,
  `Change.Verification`, `ChangeVerification`, `VerifiedCriterion` and `CriterionProof`.
- `descriptions/anthropic.json` and `descriptions/claude-subscription.json` list Claude
  Opus 5.6 and Claude Sonnet 5.6, each with the `effort` values `low`, `medium`, `high`,
  `xhigh` and `max`. Claude Opus 5.5 stays the default model of a new provider.
- The run outcome may have `fault`, Forager's member of `dev.qory.run.exited`, when a
  harness module wrote a fault and qory closed the run on it. `fault` has `module`, the
  name of that module, 1 to 64 characters, and `from`: `qory` when the module, or for
  `core` and a base stack's modules, the base stack, comes from
  `github.com/qoryai/harness`, or when qory's compose does not list the module;
  `workspace` otherwise. Both are required. `must_understand` may list `/fault`,
  `/fault/module` and `/fault/from`. In Go, `RunOutcome.Fault` and `RunFault`.
- The explore inputs may have `highlight`: Qory Apiary's highlight colour, one CSS colour
  of 1 to 64 characters, such as `oklch(62% 0.15 70)`. A demo film that the run records
  draws its click rings in this colour. Without `highlight`, the harness uses its default
  colour.
- `run_settings` of the run documents may have `forges`: the forges that the instance
  admin added, 1 to 16, keyed by host, such as `forge.example.com`. Each forge has the
  members of an entry of qory's forge list, all required: `kind`, `name`, `cli`,
  `case_fold`, `same_owner_reads`, `path_rule` and `download_url`. qory reads a forge
  there as it reads its forge list, so a run can use a forge that qory does not list. In
  Go, `RunSettings.Forges` and `Forge`.
- The diagnostics contract has the variables and secrets of a scope: an organisation, a
  workspace or a target, as `scope=example-org/example`. `variables.schema.json` is the
  answer to `GET /v1/variables`, signed with a diagnostics key: each name in force, where
  it is set, whether it is a secret or locked, and a variable's value, never a secret's.
  The set, the signed `POST /v1/variables/<name>` with `variable-set.schema.json`, and the
  unset, the signed `POST /v1/variables/<name>/unset` with `variable-unset.schema.json`,
  are signed with a member key. `variables-refusal.schema.json` is the refusal of all
  three. In Go, `VariableList`, `VariableEntry`, `VariableSet`, `VariableUnset`,
  `VariableRefusal`, `VariablesQueryScope`, the scope values `VariableScopeOrganisation`,
  `VariableScopeWorkspace` and `VariableScopeTarget`, and the codes
  `VariableInvalidRequest`, `VariableNotSaved` and `VariableInUse`.
- `queue` of the run diagnostics has `waits_for_variables`, the names that the run still
  waits for, and `continues`, the run that the run continues.
- `run.target` of the run diagnostics may have `scope`, the run's target as the `scope` of
  `GET /v1/variables`, such as `example-org/example/tg_0123456789abcdef`.
- The run diagnostics may have `outputs`, the versions that the run stored, oldest first,
  with withdrawn versions left out. Each has its `id`, its artifact `type`, and `delivery`:
  `sent`, `delivered` or `failed`. `delivery` is absent when Qory Apiary has not tried to
  send the version, as for a kind that the target's adapter does not list. A failed
  delivery has a `reason`, and may have a `detail`.
- `run.target` of the run diagnostics may have `change_kinds`, the kinds of change that the
  target's adapter lists.
- A description may have `product`, the name of the vendor's product that a person signs
  in with, such as ChatGPT. The `model_provider` role may have `key_help`, the help that Qory
  Apiary shows where a person adds a key: `text`, and optional `command` and `after`. Qory
  Apiary fills `%{terms}` in `after` with a link to the provider's terms. An `oauth_device`
  may have `setting`, the setting that the person turns on at the provider before the
  sign-in. `must_understand` may list each. Every description in `descriptions/`
  but `openai-subscription.json` sets `key_help`; `openai-subscription.json` sets `product`
  `ChatGPT` and the `setting` "Enable device code sign-in for Codex".
- `$defs/harness_workflow` of `documents.schema.json` has `docker`, an optional boolean, as
  a workflow has it in the harness section of qory's `config.schema.json`: whether each
  session of a run of the workflow that writes gets a Docker daemon. Left out, it is
  `false`. In Go, `HarnessWorkflow` has `Docker`, and a false `Docker` is left out of the
  document.
- The provisioner claim may have `prebuild_image`: the prebuild image of the pool's
  machines, by its digest. `must_understand` may list `/prebuild_image`. In Go,
  `Claim.PrebuildImage`.
- `run` of the run diagnostics has `qory_version` and `forager_version`: the versions the run
  reported, as in Forager's `dev.qory.run.started`, or null when the run reported none.
- The run outcome may have `outputs`, Forager's member of `dev.qory.run.exited`: the name
  of each output that does not meet its type, 1 to 32, each once. The outcome schema
  accepts `outputs` only with the reason `outputs_invalid`, and `must_understand` may
  list `/outputs`. In Go, `RunOutcome.Outputs`.
- The machines log answer may have `truncated`: true when `log` is not the whole console
  text, because the source or the adapter kept only its last part. In Go,
  `MachinesLogAnswer.Truncated`. The starter sets `truncated` of the machine log when the
  log answer had it.
- The machines log answer may have `final`: true when the machine has ended and no later
  read returns more. The provisioner then uploads this log, unless it is empty, in place of
  an earlier read. In Go, `MachinesLogAnswer.Final`.
- The run documents may have `process`, `started_by` and `write_place`. `process` has `id`,
  the process id, `pr_` and 10 characters, and `stage`, the stage id, `st_` and 10
  characters. `started_by` has `event` with `trigger` `event`, and `run` and `process` with
  `trigger` `process`. `write_place` is the place that the run writes, with
  `collection`, `kind` and `ref`: see `documents.schema.json`. `started_by` is present
  only with `trigger`. In Go, `Documents.Process`, `Documents.StartedBy` and
  `Documents.WritePlace`, of the types `RunProcess`, `StartedBy` and `WritePlace`, and
  the constants `TriggerTakeIn`, `TriggerEvent`, `TriggerFeedback`, `TriggerProcess` and
  `TriggerMember`.
- `trigger` lists the values `event`, `feedback`, `process` and `member` beside `take_in`.
  `member` means that a member of the workspace started the process, with no `started_by`.
  The set stays open.
- An item of `change_requests` may have `why` `grouped`, for the work item that the run's
  subject groups: see `$defs/change_request` in `documents.schema.json`. In Go,
  `ChangeRequestGrouped`.
- The next-session answer for a session may have `process`, `subject`, `trigger` and
  `started_by`, equal to those of the run documents. Absent means the value of the run
  documents. In Go, the fields of the same names of `NextSessionAnswer`.
- A workflow of a harness section in the run documents may have `name`, the name a person
  reads for it: 1 to 60 characters. In Go, `HarnessWorkflow.Name`.
- A collection in the listing of collections (`source-collections.schema.json`) may have
  `default_ref`, the ref that its change requests merge into when they name no base. The
  latest listing that contains the collection sets it; a listing without it means none is
  known. Qory Apiary never lets a run write to a change request whose `write_path` equals
  it. In Go, `Collection.DefaultRef`.
- A run may write to a change request that a person opened, in a collection that a workspace
  links. The contract has the place where the run writes, the list of such change requests
  in the run documents, and two sentences on what Qory Apiary and the adapter send.
  - A change in `changes-seen.schema.json` may have `write_path`: the path inside the
    collection where a run writes to update the change request, 1 to 255 characters (code
    points), with no control character, no U+2028 or U+2029, and no format character other
    than U+200C and U+200D (`$defs.write_path` in `definitions.schema.json`). For a pull
    request it is the head branch. A reply to a customer has the draft reply's id, and an
    advertising change the
    draft change set's id. It is absent when the change request is outside the collection,
    such as a pull request from a fork, or when the adapter cannot write there, and a
    reader that finds none knows that a run cannot write there. Qory Apiary holds it with
    the change request, and the newest `time` replaces it. `must_understand` takes
    `/changes/N/write_path`. In Go, `SeenChange.WritePath`.
  - An adapter sends `change.review_commented` for every change request that Qory Apiary
    holds, not only for those that a run opened.
  - The run documents may have `change_requests`, 1 to 16 items. Each item has
    `collection`, `ref`, `write_path` and `why`, all required, and optionally `base_ref`.
    `why` is `source` when the work item came from the change request, and `named` when a
    member named it for this run. qory writes only to the `write_path` of a listed item, and
    opens or updates no `change_request` entry for it. Qory Apiary also sets `shared_run`
    to `true` for a run whose run documents have `change_requests`. Absent means none, and
    an empty list is refused. No two items have the same `collection` and `ref`. The
    schema cannot check that, so a reader calls `Documents.Check` after it decodes the
    documents. Qory Apiary lists `/change_requests` in `must_understand` whenever it sets
    the list, so a qory that does not define it refuses the documents. `must_understand`
    takes `/change_requests`, each item, and its members. In Go,
    `Documents.ChangeRequests`, a `[]RunChangeRequest` with `Collection`, `Ref`,
    `WritePath` and `Why`, and the constants `ChangeRequestSource` and
    `ChangeRequestNamed`.
  - An item of `change_requests` may have `base_ref`: the ref that the change request merges
    into, with the rule of `write_path`. For a pull request it is the branch that the pull
    request targets. qory merges the base into the change request before session 1 and after
    sessions. When `base_ref` is absent, the base is the default of the collection.
    Qory Apiary lists `/change_requests/N/base_ref` in `must_understand` whenever it sets
    `base_ref` for item N, so a qory that does not define it refuses the documents instead
    of merging the wrong base. In Go, `RunChangeRequest.BaseRef`.
  - A change in `POST /v1/changes-seen` may have `base_ref`, beside `write_path`: the ref that
    the change request merges into, with the rule of `write_path`. For a pull request it is
    the branch that the pull request targets. It is absent when the adapter has none to
    send. Qory Apiary holds it with the change request, and the newest `time` for a `ref`
    replaces it, so a body without `base_ref` removes the one that Qory Apiary held.
    `must_understand` takes `/changes/N/base_ref`. Qory Apiary takes the `base_ref` of a
    change request in the run documents from it. In Go, `SeenChange.BaseRef`.
  - A change in `POST /v1/changes-seen` may have `author_name`, `created_at`, `body` and
    `body_format`: who opened the change request, when, and its text. The newest `time`
    replaces each, as it replaces `base_ref`. `body` and `body_format` come together.
    Qory Apiary shows `body` as data, and never searches it for a key or an address.
    `must_understand` takes the four pointers. In Go, `SeenChange.AuthorName`, `CreatedAt`,
    `Body` and `BodyFormat`.
  - Qory Apiary writes a `change_request` entry only for a change request that a run
    opened. It writes none for a change request that a person opened, so it never changes
    its title, text or draft state.
  - The next-session request may have `change_requests`: 1 to 16 entries, one for each folder
    other than the working folder `.`. An entry has `name`, the folder's name (1 to 64
    characters: lower-case letters, digits and `-`, not starting with `-`), and optionally
    `draft_version`, `base` and `base_version`, with the limits and the left-out cases of the
    members of the request that have the same names, for that folder. When `base_held` holds
    the merge, qory leaves out `base` and `base_version` of the request and of every entry.
    qory lists `/change_requests` in `must_understand` whenever it sends the list, because
    a version of Qory Apiary that dropped it would not see what the merge did in the other
    folders, so a version of Qory Apiary that does not define it refuses the request.
    `must_understand` takes `/change_requests`, each entry and its four members. No two
    entries have the same `name`: a reader refuses a request that breaks it. In Go,
    `NextSessionRequest.ChangeRequests`, a `[]NextSessionChangeRequest`.
  - An entry of `bases` in the findings answer and in a findings post may have `name`: the
    name of the change request folder, in the pattern of `name` in `change_requests` of the
    next-session request. An entry with no `name` is the base of the working folder `.`.
    Two folders of one repository have entries with the same `target` and different names,
    and no two entries have the same `target` and `name`: `Findings.Check` and
    `FindingsPost.Check` refuse a list that breaks it. The `base_version` of an entry of
    `change_requests` in a next-session request replaces the stored base of the entry with
    that `name`, and the `base_version` of the request replaces the one with no `name`. A
    writer lists `/bases/N/name` in `must_understand` whenever it sets `name` for entry N,
    so a reader that does not define it refuses the document instead of merging the bases
    of two folders. `must_understand` accepts `/bases/N/name`. In Go, `FindingBase.Name`.
- The adapter of a system where change requests are made reports them, and Qory Apiary
  links them to work items, whether the work item's ticket is in the same system or another
  one. Qory Apiary keeps each change request that an adapter reports in a collection that
  a workspace links or uses as a target, linked to a work item or not.
  - The signed request `POST /v1/changes-seen` (`changes-seen.schema.json`), with the
    mechanics of `POST /v1/source-items` and the same answers: a signed 204, `409`
    `connection_ended`, `connection_suspended` and `collection_not_linked`, and `400`
    `invalid_request`. `collection_not_linked` applies only to a collection that no workspace
    links and none uses as a target, so a source with `items: false` sends it for the
    collections that a workspace uses as a target. It has `version`, `time`, `collection_ref`,
    `changes` and `listing`.
    `changes` has 1 to 100 changes on an event and 0 to 100 on a listing part. Each change
    has `ref`, `url`, `change_kind`, `title`, `links` (0 to 32 addresses of tickets that the
    system records as linked), `urls` (0 to 32 https addresses in the text) and `texts` (0 to
    64 strings of 1 to 300 characters, such as the branch name and the commit subjects). All
    seven are required, and an adapter that has no link, address or text sends `[]`. A text
    is never empty, and an adapter never cuts one: it leaves out a text of more than 300
    characters.
  - The adapter sends it when a change request opens, is edited, gets commits or changes
    its base, and on the periodic check. The newest `time` for a `ref` of a collection
    replaces what Qory Apiary holds: an older `time` changes nothing, and the adapter
    takes `time` from its clock before it reads the change request, so a late request never
    moves one backwards. A
    listing covers the open change requests of the collection. A complete listing tells
    Qory Apiary which open change requests it missed, and never closes or removes one.
    Only `change.accepted` and `change.closed` end a change request.
  - The `source` role may contain `keys_unique`, a boolean: `true` means that the `key` of an
    item names one item among all the source's collections, such as `SHOP-12`. Absent or
    `false`, a key is short within its collection, such as `#12`. The `key` sentence of
    `source-items.schema.json` no longer says that a key is never compared or parsed. A
    reader matches a key against the text of a change request only for a source that
    declares `keys_unique`, and then by the rules of the README. `must_understand` takes
    `/roles/source/keys_unique`.
  - The work item event kind `ticket.change_linked`, the tenth kind of the contract, is
    sent by the adapter of the ticket's system. Its subject is `work_item_id`, and its new
    member `url` is the https address of the change request, with the limit and the rule of
    `$defs/url`. Its `key` is the SHA-256 of the UTF-8 bytes of `url` exactly as sent, in
    lower-case hexadecimal, 64 characters, which the schema checks as a pattern for this
    kind. The adapter computes it, so no address is too long for a `key`. Qory Apiary
    compares a link by `url`, and uses `key` only for the record of one subject, kind and
    key, so an `open` event and the `cleared` event that ends it have the same `key`. `url`
    is required for this kind and refused for every other kind. `open` means that the
    ticket's system records the link, and `cleared` that it no longer does. The kind never
    starts a run. `must_understand` takes `/url`.
  - `change_ref` names a change request that Qory Apiary holds from a reply or from
    changes seen. A change request that it holds from changes seen and has not linked to a
    work item is held: the event is recorded on it. The 204 stays for a change request that
    Qory Apiary never saw, and for a collection that no workspace links or uses as a
    target.
  - The README section "How Qory Apiary links a change request to a work item" has the
    matching rules, so every reader matches alike. Strongest first: an address in `links`
    or a `ticket.change_linked` event, then an address in `urls` equal to the ticket's `url`,
    then the ticket's `key` in the `title` or a text, only for a source with `keys_unique`,
    only with exactly one open candidate work item, and with no letter or digit directly
    before or after it, case ignored, so `SHOP-123` never matches `SHOP-12`. Case folding is
    the common and simple mappings of `CaseFolding.txt` only, with no full folding and no
    Turkic mapping, and keys and texts are compared as written, with no normalisation. The
    letter and digit test uses the original character beside the key. The title and each
    text are searched apart, and the ticket being matched is one of the candidates.
    Addresses are equal when equal character for character. The first two steps match open
    and finished work items, and the key step open ones only. A link to an open work item
    whose evidence is gone is removed, except one that a member of the workspace added, and
    one that a member removed stays removed. A link stays when the work item finishes, or
    when the change request is accepted or closed: Qory Apiary never removes it when it
    recomputes the links. A link is display only: it starts no run.
  - The file `fixtures/key-match/key-match-cases.json`, with its schema
    `key-match-cases.schema.json`, lists 46 cases of the key step that a reader can test
    against: where the key is, which neighbours count, case folding, other tickets with the
    same key, and `keys_unique`. Each case says whether the step links the change request.
    No program sends the file.
  - In Go, `ChangesSeen` and `SeenChange`, the constant `EventTicketChangeLinked`, and
    `WorkItemEvent.URL`. The contract revision stays 1.
- The `source` role may contain `change_nouns`: for each kind of `change_kinds`, 1 to 16, the
  integration's words for one change request of that kind and for many, such as
  `{"pull-request": {"one": "pull request", "other": "pull requests"}}`, with the rules of
  `collection_noun`. Qory Apiary shows them as plain text where it names a change sent
  for review for the source. A key must be a kind that `change_kinds` lists, and
  `CheckDescription` refuses a key that it does not list, with a message that starts with
  the fix. For a kind without nouns, Qory Apiary says `change request` and
  `change requests`. `must_understand` takes `/roles/source/change_nouns` and the members below it.
- A `change_request` entry has `handed_over`, one fact about the change request.
  - `handed_over` is a required boolean. `false` means the change request is still being
    worked on, and `true` means it is handed over for people to review. The adapter applies
    the fact by the rules of its system, and the schema gives an example. `must_understand`
    takes `/handed_over`.
  - Qory Apiary may write the entry of a version again when only `handed_over` or
    `verification` changed, and only after it has the reply or the failure report of the
    entry before it. While it waits, a fact that changes more than once is written once,
    with its newest value, and not at all when that value equals the last one written. The
    entry has the same `change_request_id`, `target`, `title`, `text` and `data`, and its
    `previous` has the `title` and the `address` of the entry before it.
  - `change_request_id` with `target.collection` identifies a version, and an entry written
    again has the same pair. A reply or a failure report belongs to the newest entry written,
    and the adapter sends it before it takes the next entry of that `target.collection`.
  - The reply to an entry written again is the reply of that entry. Qory Apiary records it
    on the version, its `applied` shows, and a failure report for it shows as a delivery
    failure. A repeat for the same entry changes nothing, and so does a reply for an entry
    with a failure report, and the reverse.
  - For an entry that differs from the one before only in `handed_over`, the reply has
    `action` `updated` when the adapter changed the state of the change request at the
    target (for example, a forge that has drafts turned a draft to ready for review, or
    back), and `kept` when nothing changed.
  - In Go, `Change` and its `change_request` entry have `HandedOver`.
- The next-session request has a session 0 and three optional members.
  - Session 0, before the first session:
    - qory sends the request with `session` 0 first, for every run whose run documents have
      `shared_run` `true`, to ask which session runs first. `state` and `reason` are `null`
      exactly then. The answer schema does not change.
    - Qory Apiary sets `shared_run` to `true` for every run with `access` `write` at a stage
      (a run whose run documents have `process`), for a run of a stage that the process
      marks for it, for a run of a work item that has a change request, and for every run
      whose run documents have `change_requests`, an Explore run included, and not for any
      other run.
    - When the answer sets a first session whose `workflow` is not the `workflow` of the
      run documents, the `workflow` of the run documents does not run, and the `session` of
      the answer is session 1. An answer that is the end means that no session ran.
    - A request with `session` 0 after the run reported a session gets `409`
      `session_mismatch`, unless it repeats a session-0 request that was answered. Then it
      gets the answer that was stored.
  - The three members:
    - `draft_version`, 1 to 256 characters with no line feed, is the head commit of the
      change request at the end of the session, before the merge. A request with `session` 0
      has none.
    - `base` is the result of the merge of the base into the change request: `current`,
      `merged` or `conflicted`.
    - `base_version`, 1 to 256 characters with no line feed, is the version of the base that
      qory merged, or tried to merge. Qory Apiary refuses one that does not fit the stored
      base of the target's kind with `400` `invalid_request`: for a repository, the
      grammar of `target_version`.
    - For a target that is not a repository, qory leaves out `draft_version`, `base` and
      `base_version`.
    - `must_understand` takes `/base`, `/base_version` and `/draft_version`.
  - The findings base is replaced now. On `base` `merged` with a `base_version`,
    Qory Apiary replaces the stored base of the findings with it, so scope and freeze
    measure from the new merge base. A `merged` request with no `base_version` replaces
    nothing. `POST findings` answers `409` `base_changed` for any other base that differs
    from the stored base. Before this change the first base of a take in stayed.
  - In Go, `NextSessionRequest` has `DraftVersion`, `Base` and `BaseVersion`, and the
    constants `NextSessionBaseCurrent`, `NextSessionBaseMerged` and
    `NextSessionBaseConflicted`.
  - The fixture `invalid/next-session-request-session-0.json`, which a request with
    `session` 0 and a `state` made invalid, is now
    `invalid/next-session-request-session-0-with-state.json`, and
    `invalid/next-session-request-session-minus-1.json` pins the minimum.
  - The end code `next_session_failed` also covers a failed request with `session` 0: Qory
    Apiary refused the request for the next session, or did not answer it. qory sends that
    request before the first session and after each session.
  - The contract revision stays 1.
- `base_held`, an optional boolean, in the run documents and in the next-session answer that
  has `next` `session`.
  - With `true`, qory makes no merge of the base into the change request, in any folder,
    for example while the checks of the base fail. The run documents set it for the merge
    before session 1, and an answer sets it for the merge after the session that the answer
    starts. `false` and absent mean the same: qory merges the base.
  - An answer with `next` `end` and `base_held` is refused.
  - `must_understand` of the run documents and of the answer takes `/base_held`.
  - In Go, `Documents.BaseHeld` and `NextSessionAnswer.BaseHeld` are `bool` fields, written
    only when `true`.
- The signed request `POST /v1/work-item-events` (`work-item-events.schema.json`), with
  which an adapter reports that something changed or ended at a system it works with: a
  change request that no longer fits its base, a customer who replied, a place that fails, a
  comment on a change request. It has `kind`, `key`, `state` (`open` or `cleared`), a
  one-line `summary`, and exactly one subject: `change_request_id` with `target`,
  `change_ref`, `work_item_id`, or `collection_ref`. The source role of the description has
  `event_kinds`, 1 to 32 items of `kind` and `label` for the kinds that the adapter sends,
  each kind in one item only, and Qory Apiary refuses a kind that no item has, 400
  `invalid_request`. The `label` is the line that Qory Apiary shows for the kind, in plain
  text, 1 to 100 characters on one line; the reader refuses a description with a kind in
  two items. Qory Apiary keeps one record for each subject, kind and key, and the subject
  of a `change_request_id` is the change request, whichever version's id the event has.
  For one subject, kind and key, the adapter sends the next event only after the earlier
  one is answered or dropped, and never sends an event again once a newer event for that
  key exists; two events of one key have `time` values at least one second apart.
  Qory Apiary answers a repeat, a `cleared` with no `open`, an older event, a
  `change_request_id` and `target.collection` that are not those of a stored version, an
  unknown `work_item_id`, a `collection_ref` of a linked collection that holds no open
  item, a `change_ref` that Qory Apiary holds no change request for, and a `change_ref`
  whose collection no workspace links or uses as a target, with a signed 204 and no
  change. A `collection_ref` whose link is gone is decided as in `POST /v1/source-items`:
  403, then 409 `connection_ended`, `connection_suspended` and `collection_not_linked`. The
  204 cases for a `change_ref` come after the 403 check and are never a 409.
  - The kinds this contract uses are `change.conflicted`, `change.out_of_date`,
    `change.checks_failed`, `change.base_failed`, `change.review_commented`,
    `change.accepted`, `change.closed`, `change.handed_over`, `change.checks_running`,
    `change.checks_passed` and `ticket.change_linked`, and it uses no other; an adapter may list others.
    `change.base_failed` has `collection_ref`. The other nine `change.*` kinds have
    `change_request_id` with `target`, or `change_ref`. `ticket.change_linked` has
    `work_item_id`.
  - The subject `change_ref` is an object of `collection` and `ref`: the collection, as
    `target.collection` is, and the adapter's reference for the change at that collection,
    such as `#34` for a pull request, the number as the system shows it, with the rule of
    `$defs.change_address.ref`.
    `change_ref` names a change request by where it is, not by id: Qory Apiary looks among
    the change requests it holds, from the replies it received and from `POST
    /v1/changes-seen`, for the one whose collection is `collection` and whose `ref` is
    `ref`. A change request that it holds from changes seen and has not linked to a work
    item is held: Qory Apiary records the event on it, so that the event counts if a link
    comes later. When it holds none, because it never saw that change request, the answer
    is a signed 204 and nothing changes. `change_request_id` with `target` is still the
    way to name a change request by its version id, and an adapter may use either form.
    `must_understand` takes `/change_ref`, `/change_ref/collection` and `/change_ref/ref`.
  - `change.review_commented` has `state` `open` alone, the id of the comment as `key`, and
    a `comment` with `author_name`, `text` and `url`.
  - `change.accepted` has `open` alone: the place took the change in, and its `key` is the
    version at which it did, such as the merge commit. `change.closed` means closed without
    being taken in, and `cleared` that it was opened again. `change.handed_over` means ready
    for people to review, and `cleared` that it went back to being worked on; it never
    changes the `handed_over` fact of the entry and never makes Qory Apiary write an entry
    again. `change.closed` and `change.handed_over` have the version of the change request
    at that moment as `key`. `change.checks_running` means checks run on the change
    request, with the version they run on as `key`, and `cleared` that they ended, or
    that another version replaced it; it changes nothing about `change.checks_failed`, and
    an adapter may send both.
  - The kinds table has a `Starts a run automatically` column. `change.accepted`,
    `change.closed`, `change.handed_over`, `change.checks_running`, `change.checks_passed`,
    `change.base_failed`, `change.review_commented` and `ticket.change_linked` never start a
    run automatically.
    For `change.conflicted`, `change.out_of_date` and `change.checks_failed` the contract
    does not forbid it, and the workspace's list of what starts a run decides. A `change.review_commented` event starts
    a run only when a member of the workspace asks for it.
  - Qory Apiary writes a `change_request` entry with no `previous` when the change request
    that it would follow was accepted or closed, and the adapter then makes a new change
    request at the target.
  - In Go, `WorkItemEvent`, `EventChangeRef` with `Collection` and `Ref`, `EventComment`, and
    the constants `EventOpen`, `EventCleared`, `EventChangeConflicted`,
    `EventChangeOutOfDate`, `EventChangeChecksFailed`, `EventChangeBaseFailed`,
    `EventChangeReviewCommented`, `EventChangeAccepted`, `EventChangeClosed`,
    `EventChangeHandedOver`, `EventChangeChecksRunning`, `EventChangeChecksPassed` and
    `EventTicketChangeLinked`.
    `WorkItemEvent` has `ChangeRef` and `URL`. The contract revision stays 1.
- Four end codes for a failed build in the run. Each has its side in the description in
  `outcome.schema.json` and in `contracts.EndCode`.
  `build_config_missing` (repository side): the target has no environment configuration at
  the head of the default branch.
  `build_config_refused` (repository side): the configuration asks for something the build
  does not take.
  `build_commands_failed` (repository side): the build that the configuration describes
  failed, including a base image named in the configuration that is not found or is refused.
  `build_platform_failed` (Qory side): a step that Qory runs failed, including the docker
  build of qory's tools step, a refused `build.environment_image`, a base image pull that
  fails on the network, and any cause that qory cannot place.
  The descriptions of `prebuilt_image_too_large` (repository side) and
  `environment_image_missing` (Qory side) name their side, and mean what they meant.
  `prebuild_failed` is now the code of builds recorded before these codes, and a qory that
  has the new codes never sends it. No release had these codes: `contracts/run/v1` is not
  in a tag.
- An apply item of the source role, and an apply item of the credential in a run credential
  answer, may have `methods`: the HTTP methods the credential is set on, 1 to 7 of `GET`,
  `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE` and `OPTIONS`, in upper case, none twice. Absent
  means every method, as before. A request to a host and a path of the item with another
  method gets no value from the item, and the gateway decides it as a request to a path that no
  apply item covers. A request with an `X-HTTP-Method-Override`, `X-HTTP-Method` or
  `X-Method-Override` header gets no value from an item with `methods`. A host that reads the
  method from the body, such as a `_method` form field, can still get another method with the
  value. An adapter lists `methods` so that a credential is restricted to reads.
  `description.schema.json` (`$defs/apply`) and `run-credential-answer.schema.json` have the
  member, and `CredentialApply` has `Methods`.
  Items with different methods are different groups: Qory Apiary drops a covered path only
  among items that share host, scheme, username, header and methods, and it does not refuse an
  equal path in items that differ only in methods. An answer item with no `methods` is outside
  an entry that lists `methods`. A description or an answer may point to `methods` in
  `must_understand`.
- The base of a target in a findings post is the commit where the work branch of the take in
  was cut from the target's history, not the version the first run started from. A take in
  that continues an earlier branch keeps that branch's cut. The run contract README and
  `findings.schema.json` say so; the schema's rules do not change.
- A next session of a run whose subject is a work item has that work item:
  `inputs.work_item.id` of the next-session answer is the id of the work item. qory stops the
  run and asks the person to report it to their Qory Apiary admin when the answer has
  another id or none. The run contract README describes the rule; the schemas do not change.
- A findings post of the run contract may have an empty `events` when `bases` has at
  least one entry, so that a run with no event to post can send the base of its take in.
  Qory Apiary then stores the bases and writes no event, and the answer has an empty
  `created`. `events` stays required. A post with no event and no base is invalid, and
  Qory Apiary refuses it with 400 `invalid_request`, with `bases` in `names`.
  `findings-post.schema.json` has the rule, and `FindingsPost.Check` refuses such a post
  with "Add an event or a base: events and bases are both empty." In Go, `FindingsPost`
  writes a nil `Events` as `[]`.
- The work item snapshot of the run API, the answer to `GET /v1/runs/<id>/work-item`, has
  `take_in` in `work_item`. `take_in` is an object with one member, `number`: the number of
  the take in that the work item is in when the run reads the snapshot, an integer from 1.
  Qory Apiary writes it on every read of the snapshot, and qory reads it. `take_in` is an
  object, so that a later member, such as an id, can be added without a breaking change.
  The README of the run contract describes it. The contract has no schema for the snapshot.
- `$defs/harness_workflow` of `documents.schema.json` has `before_session`, an optional
  object, as a workflow has it in `qory-stack.yaml`: the step manifest of the workflow's
  steps before its session. It requires `artifact`, `member`, `pinned_by` (with
  `artifact` and `member`) and `pushed_by`. In Go, `HarnessWorkflow` has
  `BeforeSession`, a pointer to `HarnessBeforeSession`, and a workflow without
  `before_session` is written back without it.
- A finding of the run contract may have the `severity` `needs-approval`. Such a finding
  never refuses the verdict `passed`: a person accepts it when they approve its stage, and
  the stage waits for that approval while the finding is open. `$defs/severity` of
  `findings.schema.json` has it beside `blocking` and `non-blocking`, and a `raise` of
  `findings-post.schema.json` accepts it.
- `$defs/harness_workflow` of `documents.schema.json` has `judges`, an optional boolean,
  as a workflow has it in `qory-stack.yaml`: whether a run of the workflow must push a
  verdict. Left out, it is `true`. In Go, `HarnessWorkflow` has `Judges`, a pointer. Go
  writes `false` and `true`, and writes a workflow without `judges` back without it.
- A change request reply (`changes-submitted.schema.json`) may contain `applied`: what
  the adapter changed at the target, 1 to 100 items in the order the kind defines. Each
  item has `item`, the thing that changed, written as a `target`, and optionally `before`
  and `now`, its value before and after the change, and `url`. A value is a line of 1 to
  200 characters, or an amount: `value`, a decimal number as a string such as `"1.25"`,
  with `currency`, three upper-case letters, a code of ISO 4217 such as `EUR`, of which
  the schema checks only the form, or `unit`. A reply with `applied` has `action` set to
  `created` or `updated`. `data` stays the result of the kind. The reply is at most 1
  MiB, as every request of the adapter is, so `data` and `applied` together fit in it.
  In Go, `ChangesSubmitted.Applied`, `AppliedItem` and `AppliedValue` are added.
- The `source` role may contain `applied_titles`: for each kind of `change_kinds`, the
  title of the first column of the table in which Qory Apiary shows `applied`, 1 to 16
  titles, each one line of 1 to 60 characters, such as `{"reply": "Case"}`. For a kind
  without a title, Qory Apiary shows `Item`. A source with `applied_titles` also has
  `change_kinds`.
- A `resolve` result may contain `path`, the path of the resource at the address on its
  system, as the adapter writes it, such as `owner/name` for a repository on a forge, current
  at the moment of the call. Qory Apiary stores it and fills the path templates of the
  credential items of the source with it. `path` is optional: an adapter that has no path
  for the resource leaves it out. It has the rule of `$defs/address_path` in
  `definitions.schema.json`, 1 to 200 characters with no control character, `{` or `}`, and
  is refused in a result with `covered: false`. The contract revision stays 1. In Go,
  `Resolved.Path` is added.
- Read and write the findings of a work item with `findings.schema.json`,
  `findings-post.schema.json`, `findings-post-answer.schema.json` and
  `findings-refusal.schema.json` of the run contract. A finding is one problem that a
  reviewer, a check, a criterion, a scenario or a hook raised about a target. Qory Apiary
  mints its id, `f` and a number. A finding has a target, an owning stage, a source, a
  severity, a place, a point, a problem, a fix, a proof, a state (`open`, `fixed`,
  `dismissed` or `accepted`), `disputed` and its events. An event has the `round`, the
  `stage_round` of the work item, and the `stage`. A run that repeats a finding that a
  person closed adds `repeated_after_person_close`, and the finding stays closed. The post
  body is a batch of events (`raise`, `repeat`, `reply_fixed`, `reply_disputed`,
  `close_fixed` and `close_dismissed`), each with `by`, the role or check that writes it,
  and `bases`, which Qory Apiary stores once for each take in (one start of the work item
  in Qory Apiary) and each target. The answer has the
  id of each raise and the open blocking count of each stage. Qory Apiary refuses a verdict
  `passed` with `open_blocking_findings` (409, with `stage`, up to 50 `findings` and `message`) while
  the stage owns an open blocking finding and no later entry of its sequence would run. In
  Go: `Findings`, `Finding`, `FindingEvent`, `FindingsPost`, `FindingsPostAnswer` and
  `FindingsRefusal`, with `Check` methods. `findings`, `findings-post` and
  `findings-post-answer` have a closed copy.
- `$defs/harness_workflow` of `documents.schema.json` has `review_group`, optional, as a
  workflow has it in `qory-stack.yaml`: the name of the group role whose members' reports
  a review session of the workflow needs, one path segment with no slash, backslash, `@`
  or space, and no leading dot. Without it, a run that Qory Apiary starts loses the key,
  because the schema and the Go type do not define it. In Go, `HarnessWorkflow` has
  `ReviewGroup`.
- `description.schema.json` has `links`, optional: 1 to 16 entries `{system, template}`, one for
  each system. A `template` is at most 2048 characters. It starts with `https://`, then
  the host, then a path. The host is the `system` of the entry, with no port. The path
  has no `?` or `#`, and only it has placeholders, `{collection_path}` and `{path}`. The
  section Links of the integration README describes how a reader fills a template.
  A reference that is its collection itself, such as the `target` of a change request,
  gets no link. `contracts.CheckLinks` refuses a system listed twice and a host that is
  not the `system`. Before this release a description had no member for a link.
- `contracts.CompileClosed`, `contracts.CompileRunClosed`,
  `contracts.CompileProvisionerClosed`, `contracts.CompileMachinesClosed` and
  `contracts.CompileExploreClosed` compile the closed copy of a schema, and return an
  error for a schema without one. Fifty-three schemas have a closed copy:
  - 27 of the integration contract, all but `definitions.schema.json`;
  - seven of the run contract: `documents`, `findings`, `findings-post`,
    `findings-post-answer`, `next-session-answer`, `next-session-request` and
    `outcome`;
  - the seven of the provisioner contract and the eleven of the machines contract;
  - `inputs` of the explore contract.

  `contracts.CloseSchema` makes the copy of one file.
- `contracts.CheckMustUnderstand` returns an error for a document whose `must_understand`
  lists a pointer that a Go type does not define. It also returns an error for a repeated
  pointer, for null, for a string that is no JSON Pointer, for a pointer with a line
  break, with a `~` that is not `~0` or `~1` or with an empty map key, for more than
  `contracts.MustUnderstandPointers` (32) pointers, and for a pointer of more than
  `contracts.MustUnderstandPointerLength` (256) characters.
  `contracts.CheckChangeMustUnderstand` does the same for a feed entry, by its `kind`.
- `contracts.Documents`, `contracts.NextSessionAnswer`, `contracts.NextSessionRequest`,
  `contracts.RunOutcome`, `contracts.Adapter`, `contracts.ChangesSubmitted`,
  `contracts.ChangesFailed`, `contracts.Change`, the provisioner types `Claim`,
  `ClaimAnswer`, `Dispatched`, `Release`, `MachineLog` and `MachineEnd`, and the eleven
  `contracts.Machines*` types have `MustUnderstand`. `contracts.Changes` has none. The
  rule is in `contracts/run/v1/README.md` and `contracts/integration/v1/README.md`, with a
  note that an unsigned 401 or 415 is not one of the nine next-session refusal codes.
- An API of `model_provider` can set `oauth_device`, next to `oauth_refresh`, in
  `description.schema.json`: the four URLs with which Qory Apiary signs a person in with
  the OAuth device code flow. `usercode_url` is where Qory Apiary sends the request for a
  user code, `poll_url` is where it polls until the person approves, `verification_url` is
  the page where the person enters the code, and `redirect_uri` is the redirect URI of the
  code exchange. Each is an https URL, as for `url` of `oauth_refresh`, and all four are
  required. `oauth_device` is allowed only with `oauth_refresh`, and it has no client id:
  the sign-in uses the `client_id` of `oauth_refresh`, and sends the code exchange to the
  `url` of `oauth_refresh`. `contracts.CheckModelProvider` refuses an `oauth_device` URL
  whose host or port Qory Apiary cannot read. `contracts.CheckDescription` refuses an
  `oauth_device` without `oauth_refresh`, and an `oauth_device` URL that is not an https
  address, with a message that starts with the fix. A description without `oauth_device`
  is unchanged. `descriptions/openai-subscription.json` sets it for OpenAI's device code
  sign-in, and its `description` now starts with "Runs use your ChatGPT subscription
  through a sign-in that Qory Apiary makes with OpenAI's device code."
- The change feed has the entry kind `change_request` (`changes.schema.json`). Qory Apiary
  writes one for each target of each change request version that a run
  stores, and may write it again when only `handed_over` or `verification` changed. It writes it in the feed of the adapter of the target's collection, and the
  adapter applies the change there. The entry is the same for every type of workspace and
  every kind of change. Examples are a reply to a customer, a bid change for a campaign,
  and a pull request for a repository. It has these members:
  - `change_request_id`, `change_kind` and `target`.
  - `ref`: the ref of the item that the work item was taken from. It is absent when the
    work item came from no item.
  - `title`: 1 to 256 characters on one line.
  - `text`: at most 20000 characters, possibly empty, in Markdown. The envelope has no
    rule on its lines.
  - `previous`: absent on the first entry of the first version; otherwise it names the
    entry before this one.
  - `data`: the part.

  This contract lists no kind and no member of `data`. The artifact type whose name is
  `change_kind`, in the process of the workspace's type, defines them. Qory Apiary
  validates the `data` of an entry against it. `data` has at most 786432 bytes
  serialized, and Qory Apiary enforces that limit. The schema limits each value
  inside `data`. An array has at most 1024 items, an object at most 256 members, and a
  string at most 20000 characters. A member name has 1 to 128 characters. No string or
  name has U+0000. An adapter that updates the item at `previous.address` changes its title
  only while that title equals `previous.title`. It updates what is at `previous.address` when there is one. It applies the entries with one
  `target.collection` in cursor order. `change_kind` has the pattern of the `type` of an
  entry of `deliver` of the run documents: lower-case letters and digits in groups joined by single hyphens, 1
  to 64 characters. In Go, `ChangeRequest`, `ChangeAddress` and `ChangePrevious` are
  added.
- The `source` role may contain `change_kinds`: the kinds of change request that the
  adapter applies, 1 to 16, each once, such as `pull-request`. Qory Apiary writes a
  `change_request` entry only for an adapter whose `change_kinds` lists the change's kind.
  This applies whatever source the work item came from, and also when the work item came
  from no item at a source. An adapter without `change_kinds`, or without that kind in
  it, never receives the entry. Qory Apiary keeps the change in Qory Apiary only. A source
  with `change_kinds` also has `targets: true`, because the run's target collection is one
  that `targets: true` offers.
- The adapter reports a `change_request` entry with `POST
  /v1/work-items/changes/submitted` (`changes-submitted.schema.json`). The reply has
  these members:
  - `change_request_id` and `target`.
  - `address` (`url` and `ref`, the reference that the target gives the change) and
    `action` (`created`, `updated`, or `kept` when the adapter changed nothing). Both are
    present or both are absent. A reply for an entry that asks for no change at the target
    has neither.
  - `data`: the result that the kind defines, such as the address of each commit of a
    pull request.

  Where the entry's target has an `address`, `address.url` is on its `system`. This
  contract checks no address inside `data`.
- An adapter that stopped trying reports `POST /v1/work-items/changes/failed`. The report
  has `comment_id`, or `change_request_id` with `target`. For a change request the reason
  is one of these:
  - `not_permitted`.
  - `unreachable`: the target timed out, could not be reached, or returned a busy or 5xx
    status until the retries ended.
  - `target_gone`: the place the change goes to does not exist.
  - `too_long`.
  - `refused`: the target refused a request with a status that no other reason covers.
    It also covers an entry that the adapter cannot apply, as for a `change_kind` that it
    did not list.

  A failure of a change request may have `detail`, one line of 1 to 1000 characters.
  It has what to do first, then the target's status and message. The adapter never puts
  an access token, a secret or a header in it. A failure of a comment has no `detail`.
  An adapter that gets a `change_kind` that it did not list sends `refused` with a
  `detail`.
- In Go, `ChangesSubmitted` is added. `ChangesFailed` has `ChangeRequestID`, `Target` and
  `Detail`. The actions of a reply are `ChangeCreated`, `ChangeUpdated` and `ChangeKept`.
  The reply has no draft type: its `data` is the part of the kind.
- The README of the integration contract states that the artifact type of a kind defines
  the kind. It states that the adapter that applies the kind defines its rules. The
  `pull-request` kind is an example. The README keeps the section on the submit program.
- The submit program contract, `contracts/run/v1/submit-program/README.md`, is for the
  program that `qory run` runs on a run with no run code, with the login of the forge's
  command line that the person made. A run's change request is opened by the adapter from the
  change_request entry, and qory runs the module's submit program only on a run with no run
  code. qory finds the program in the composed harness: the `submit_program` key,
  `{command: [<path>, <argument>, ...]}`, of the manifest of the forge's module, with
  the path relative to the module. A run with no run code has no work item and no
  earlier submission. Only a write run gets a draft. qory pushes the run's branch before
  it runs the program: `qory/run-<run id>`, or `qory/run-<run id>-2`, `-3` and so on
  when that name is taken, or `qory-run-<run id>` when a branch named `qory` exists, so
  the program reads the name from `QORY_SUBMIT_BRANCH`, with the check for keys and for
  files outside the session's scope that a run from a run code has (`push_key_found`,
  `push_scope_refused`); if a check refuses, qory pushes nothing and runs no program.
  The program pushes nothing, and opens a draft or edits the draft that it finds from
  the branch. qory sets the environment variables `QORY_SUBMIT_SYSTEM`,
  `QORY_SUBMIT_PATH`, `QORY_SUBMIT_BRANCH`, `QORY_SUBMIT_BASE_BRANCH`,
  `QORY_SUBMIT_BASE_COMMIT`, `QORY_SUBMIT_COMMITS`, `QORY_SUBMIT_DRAFT` (`open`, or
  `none` when the run has no hand-off text), `QORY_SUBMIT_TITLE` and
  `QORY_SUBMIT_DESCRIPTION_FILE`, and sets standard input to an empty file such as
  `/dev/null`. The program prints lines of the form `draft_number 34`, with the keys
  `draft_number`, `draft_url`, `draft_title`, `draft_state` and `draft_action`, and
  `commit_url <commit> <address>`, so it needs no JSON tool. qory records the valid
  lines after exit 0, 1 or 2. With `QORY_SUBMIT_DRAFT=none`, qory records no draft and
  no failure. Exit 3 means the person has no login of the forge's command line: the
  program prints as its first line on standard error, for a forge whose command line is
  `gh`, "Run `gh auth login`, then `qory run` again.", and qory records `login-needed`
  with exit 3. A program that runs more than 120 seconds is stopped and recorded as
  `program-timeout`, with no exit status and no line read. A program that did not start,
  or ended on a signal or another status, is recorded as `program-failed` with exit 1
  and no line read. For a draft that it asked for and the program did not make, qory
  records `program-failed` with the exit status. qory prints at most 20 lines of
  standard error, each prefixed `qory run: submit program: `. The contract has the rule
  of the marked block. In Go, these are added: `ParseSubmitLines`, `ReadSubmitRun`,
  `MarkedDescription` and `NextTitle`; the types `SubmitResult`, `SubmitLineError`,
  `SubmitRecord`, `SubmitFailure` and `SubmitEnd`; the input names `SubmitEnv*` and
  `SubmitDraftNone`; the key names `SubmitKey*`; `SubmitMarkerStart` and
  `SubmitMarkerEnd`; `SubmitPrintedLines` and `SubmitLinePrefix`; the exit statuses
  `SubmitExitDone`, `SubmitExitForge`, `SubmitExitInput` and `SubmitExitLogin`;
  `SubmitTimeLimit` and `SubmitLoginLine`; and the reasons `SubmitProgramFailed`,
  `SubmitProgramTimeout` and `SubmitLoginNeeded`.
- The run contract has a run's end, `outcome.schema.json`, titled Run end: `state`
  (`succeeded`, `failed` or `cancelled`), and optionally `reason` and `exit_code`, as
  Forager's `dev.qory.run.exited` has them. qory sets `reason` to one of the end codes
  to say why a run failed, and the schema lists each with its cause in plain words:
  `push_credential_missing` (the run's configuration has no credential with the purpose
  `push`), `push_refused` (a push of the run's commits was refused with status 403),
  `prebuilt_image_too_large` (the image that the build in the run made from the target
  is larger than `largest_prebuilt_image_bytes` of the build), `push_not_recorded`
  (qory pushed the run's commits and Qory Apiary has no record of the push),
  `environment_image_missing` (the environment image of the build in the run,
  `build.environment_image` in the run documents, is not in the registry),
  `push_head_changed` (the branch head at the forge is not the commit that
  the run expected, its start commit or its last push, or the branch is missing),
  `push_scope_refused` (a commit of the session changes a file that the session may not
  change: a file outside its plan's scope at the session's start, or any file outside
  `.qory/` when the session has no plan, unless the scope check that the harness module
  declares in `scope_checks` allows it), `push_key_found` (a commit of the session adds
  a key or a value of the run's secrets, or the commits are too large to verify, so qory
  did not push all of them),
  `run_documents_invalid` (the run's documents, or the response to the run code, fail
  qory's validation), `harness_invalid` (the harness that the run composes cannot be
  used), `machine_setup_invalid` (the machine cannot run the step, or has no registry),
  `target_fetch_failed` (qory could not fetch the target of the run),
  `repository_check_failed` (a git or folder step on the run's repository failed),
  `forge_unreachable` (qory could not reach the forge), `history_rewritten` (the HEAD of
  the run's working folder does not descend from the commit that the run started from,
  so a push would not be a fast-forward), `run_api_failed` (a call from qory to the run
  API failed), `prebuild_failed` (the build in the run failed: its build, the pull of its base image,
  or the push or verification of the image it built), `next_session_failed` (the
  next-session request after a session failed: Qory Apiary refused it or did not
  answer) and `outputs_invalid` (qory's output check stopped the run: an output does not
  meet its output type). A `reason` that is not in
  the list passes the schema, as a newer qory may send a code that an older reader does
  not know. One of the end codes with a `state` other than `failed` fails, and so does a
  member the schema does not define, such as `message` or `action`. None of them is one
  of Forager's reserved reasons. In Go, `RunOutcome`, `EndCode` and a constant for each
  code are added, named `EndCode` and the code in camel case, such as
  `EndCodePushHeadChanged`.
- The run contract has the next-session call, for a run of several sessions on one
  machine. After each session that did not pause, qory sends a request,
  `next-session-request.schema.json`: `session`, Forager's number of the session that
  ended, from 1; `state`, `succeeded`, `failed` or `cancelled`; and `reason`, the reason
  of the session's `dev.qory.session.exited`, or `null`. The request has no verdict:
  Qory Apiary reads the newest verdict that the run stored after the previous step. The
  answer, `next-session-answer.schema.json`, is one of two shapes, and an answer with the
  members of both fails. `{"next": "session", ...}` has `session`, Qory Apiary's number of
  the session in the run; `workflow`; `time_limit_minutes`; `inputs`; and optionally
  `type_settings`, `model_choice` and `model_provider_credential_name`. `{"next": "end"}`
  has no other member. qory sends the request through Forager's link, and the gateway
  forwards it to Qory Apiary; a container cannot send it. In Go, `NextSessionRequest`,
  `NextSessionAnswer`, `NextSessionKindSession` and `NextSessionKindEnd` are added.
- The run contract has Qory Apiary's coded refusals of the next-session request,
  `next-session-refusal.schema.json`: Forager's link refusal with `from` `apiary`, as
  the gateway passes them on. `error` is one of nine codes. Three come from the checks
  of every signed request: `429` `rate_limited`, the rate limit of the gateway's access
  key for the run endpoint is reached; `400` `bad_request`, an instance id that is
  absent or outside its pattern; and `400` `unsupported_contract_version`, a contract
  version other than 1. Two come from the checks of the run: `404` `not_found`, an
  unknown run or one that is not a shared run; and `409` `run_ended`, a run that ended
  or that a member cancelled. Four come from the checks of the request: `413`
  `payload_too_large`, a body over 4 KiB, which reaches qory only when Qory Apiary's limit
  is lower than the gateway's 4 KiB; `400` `invalid_request`, a body outside the request's
  schema, with `names` and `message`; `409` `session_mismatch`, a session lower than the
  newest one the run reported; and `503` `unavailable`, a request that Qory Apiary could
  not complete and that stored nothing, so the same request can be sent again. Another
  code, or `from` `gateway`, fails the schema. A signing header sent twice gets a `400`
  `bad_request` that is not signed: the gateway returns `502` `apiary_unavailable`
  with `from` `gateway` for it, and this schema does not describe it.
- The gateway sets `retry_after` in a refusal of the next-session request when the
  `Retry-After` header of Qory Apiary's response is whole seconds of at least 1, sent
  once. A wait over 2678400 seconds (31 days) becomes 2678400, the most the link refusal
  allows. `next-session-refusal.schema.json` accepts the member through the link refusal,
  and its description mentions it.
- `model_choice` of the next-session answer is `ModelChoice` in Go: the `model`,
  `effort`, `provider_models` and `tiers` of `run_settings`, with the same meaning.
  `model_provider_credential_name` is the name of a credential of the run, such as the
  provider's public id, a hyphen and the key's place from 1. The schema checks only the
  grammar of a credential's name in Forager's `run-configuration.schema.json`: 1 to 64
  of `a-z`, `0-9`, underscore, dot and dash, starting with a letter or a digit. Without
  `model_provider_credential_name`, the session joins with the run's default model
  provider credential, with the active key of its group when it has a group. Qory Apiary
  sets `model_provider_credential_name` for every later session whose key is a credential
  of the run configuration other than the run's default model provider credential and the
  active key of its group.
- A session after session 1 may choose its runtime: `model_choice` gains `runtime`
  (`ModelChoice.Runtime` in Go), a runtime name in Forager's runtime descriptor, as
  `run_settings.runtime`. A `model_choice` without `runtime` runs the session on the
  runtime of `run_settings`, and `runtime` can be its only member: the session runs on
  that runtime with the run's default model provider credential (the active key of its
  group when it has a group) and that runtime's default model.
  The `runtime` of `run_settings` is the runtime of session 1 and of each later session
  whose `model_choice` has none. For a session with `runtime`, Qory Apiary sets a
  `model_provider_credential_name` only for a credential of an API whose `runtimes`,
  when present, list that runtime and whose format that runtime sends.
- The next-session request follows the rules of `dev.qory.session.exited` for `state`
  and `reason` that do not depend on its `exit_code`: a `cancelled` session has a
  `reason`, the reasons `timeout` and `interrupted` are for a `cancelled` session only,
  and the reason `gateway_lost` is for a `failed` session only.
- The run documents of the step `explore` can contain `time_limit_minutes`,
  `shared_run` and `type_settings`, and `contracts.Documents` has them as
  `TimeLimitMinutes`, `SharedRun` and `TypeSettings`. The run documents are the documents
  of session 1.
  `time_limit_minutes` is the time limit of session 1, in minutes, from 1 to 1440.
  `shared_run` is `true` when qory sends the next-session request after each session.
  `type_settings` is an object whose members this contract does not list. `shared_run`
  left out is the same as `false`.
- The run documents of every run of the step `explore` contain `run_settings`, and
  `contracts.Documents.RunSettings` is set for each of them. The runtime of session 1 is
  `run_settings.runtime`, and the runtime of a later session is the `runtime` of its
  `model_choice`, or `run_settings.runtime` when it has none.
- The `build` of the run documents can contain `largest_prebuilt_image_bytes`, and
  `contracts.Build` has it as `LargestPrebuiltImageBytes`, an `*int64`: the largest size,
  in decimal bytes, of the target's image before qory adds its layer. It is an integer of
  at least 1 and at most 9223372036854775807. When it is absent, the image has no size limit.
- The run documents can contain `deliver`: the artifacts that the run delivers, a list of
  1 to 16 entries with `type` and `send`, both required. `type` is the
  name of the artifact type: lower-case letters and digits in groups joined by single
  hyphens, 1 to 64 bytes. `send` is `end_of_run` or `after_gate`: Qory Apiary writes the
  change_request entry at the end of the run or after the gate of the stage passes.
  Qory Apiary writes `deliver` whenever the process version of the workspace has a type to
  deliver. `deliver` is present only on a run with `workflow` and with `access` `write`.
  `deliver` sets the `type` and the `send` of each artifact that the run stores. On a run
  with a run code, qory takes these settings only from `deliver`, never from
  `process.yaml`. If `process.yaml` has different settings, qory prints one line with both
  values and uses `deliver` of the run documents. On that run, the adapter of the forge
  opens the change request from the change_request entry, and no submit program runs. A
  run that a person starts with no run code has no run documents, so it has no `deliver`;
  it runs the submit program of the composed harness. In Go, `Deliver` and
  `Documents.Deliver` are added.
- `access` in the run documents, and `access` of a workflow in `harness`, can be
  `write-no-push`: the run gets a read credential and a copy of the target that the
  agent may change, and the run sends nothing back to the target and has no `deliver`.
  A call with the path `run-credential` whose purpose is `work` has the access `read`
  for such a run.
- A description can declare the role `model_provider`. The role lists the provider's APIs
  in `apis`, each with its `format`, `endpoint` and `auth`, where `oauth` marks a
  subscription access token, and optional `key_prefixes`; and the `models` a new provider
  of this kind starts with.
- The `model_provider` role can list `limit_windows`: 1 to 11 windows of the provider's
  limits, such as `five_hour` and `seven_day`, that a key's `use_up_to_percent` applies
  to. A window is a period whose use the provider limits and reports as a percentage.
  Qory Apiary sends the list as `use_up_to_windows` in the run configuration, with a key's
  `use_up_to_percent`. Without `limit_windows`, the provider's keys take no
  `use_up_to_percent`. In `descriptions/claude-subscription.json`, `limit_windows` is
  `["five_hour", "seven_day"]`.
- Five optional members describe model keys further. An API of `model_provider` can
  list `runtimes`, the runtimes that may use its key, each a name in Forager's
  `runtimes.json`; `paths`, the paths of the endpoint's host that the gateway sets the
  key on, which Qory Apiary copies unchanged into `paths` of `api_credential`; and, only
  with `oauth: true`, `oauth_refresh`, with the `url`, `client_id` and optional `scope`
  with which Qory Apiary refreshes an OAuth login. The `model_provider` role can set
  `key_lifetime_days`, from 1 to 3650: the days a key stays valid, counted from the time
  the key was added; Qory Apiary warns 14 days before the end. A description can set
  `vendor`, the vendor's name in lines Qory Apiary shows, such as `Anthropic rejected it
  on <date time>.`. `contracts.CheckModelProvider` refuses an `oauth_refresh` `url` whose
  host or port Qory Apiary cannot read. It refuses an entry of `paths` that Forager's
  `policy.ValidPath` refuses, such as a path with a space character or with `{` or `}`
  anywhere but in a segment written exactly `{}`, and an entry that Forager's
  `policy.UnclearPath` reports: a path with an empty, `.` or `..` segment, a backslash,
  an encoded slash, backslash, dot or percent sign, or a control character, which the
  gateway denies in a request path. The schema's pattern for `paths` is Forager's
  `credential_paths` pattern. Every description in `descriptions/` sets `vendor`; in
  `descriptions/claude-subscription.json`, `runtimes` is `["claude"]` and
  `key_lifetime_days` is `365`.
- `descriptions/openai.json` describes the OpenAI API key provider: the Responses API at
  `https://api.openai.com/v1`, a bearer key that starts with `sk-`, and six GPT models.
  The endpoint and host follow OpenAI's API reference.
- `descriptions/openai-subscription.json` describes the OpenAI subscription provider: a
  ChatGPT plan's sign-in, for the `codex` runtime, on the Responses API at
  `https://chatgpt.com/backend-api/codex`, with `paths` `/backend-api/codex/*`,
  `limit_windows` `five_hour` and `seven_day`, the refresh at
  `https://auth.openai.com/oauth/token`, and ten GPT models. Its `auth` sets
  `account_header` `chatgpt-account-id` and `account_claim`, the pointer to the account
  id in the access token, as Forager's `auth.schema.json` defines them. Its
  `description` says that the subscription is for personal use only and links OpenAI's
  terms, as `descriptions/claude-subscription.json` does for Anthropic's.
- A description in the data form has no `program_version`: it is a file that no program
  prints, its one role is `model_provider`, and its settings have no member `writeOnly`.
  `descriptions/` contains the data descriptions of seven model providers, and the
  `name` of each is its file name without `.json`.
- A description can list `egress_hosts`, every host that runs of the integration reach:
  each entry is an exact lower-case host, or `{"setting": "<name>"}` for the host of the
  URL in a string setting that is not a secret. Each host of the `credential` role and of
  the `source` role's `apply` items has an equal entry, and so does each `model_provider`
  API endpoint: its host, or its setting. A single label, a localhost name, a loopback,
  link-local or `0.0.0.0/8` IPv4 address, and a number other than a canonical IPv4 address
  are refused.
- A description can declare the role `source`, the adapter that reads a source of work,
  such as a tracker: its catalogue line in `description`; its `program`, which takes the
  enrol command `<program> access-key enrol --secret-file FILE <server> <code>`; `setup`,
  the command that prepares the source side; `start`, the command that runs the program;
  the lines `connect`, `access` and `disconnect`; and the optional `item_noun`,
  `collection_noun`, `items: false`, `secrets`, `credential_scope` and `apply`. `secrets`
  lists the names of 1 to 16 secrets that the adapter stores in Qory Apiary.
  `credential_scope` is `resource` or `grant`, how far one run credential reaches, and
  absent means `resource`. `apply` has 1 to 16 apply items in the shape of Forager's
  apply, for the run's work credential; a path may contain `{target.path}` once, right
  after a `/`, which Qory Apiary fills with the path of the run's target.
- The adapter contract in `contracts/integration/v1`, revision 1: the signed requests that
  a source adapter sends Qory Apiary, `POST /v1/adapter` at start-up, `POST
  /v1/source-collections`, `POST /v1/source-items`, `POST /v1/source-items/comments`,
  `POST /v1/sources/disconnect`, `POST /v1/connections/disconnect`, `POST /v1/grants/end`
  and `POST /v1/work-items/changes/failed`, and the change feed `GET
  /v1/work-items/changes`, with the entry kinds `work_item`, `comment`, `collection`,
  `grant` and `sync`. The adapter signs each request with its access key as
  `github.com/qoryai/forager/accesskey` signs one, sends the revision in
  `X-Qory-Contract-Version`, and checks each signed answer under a server key it pinned at
  enrolment. `refusal.schema.json` lists the refusals.
- In the change feed, entries for one item, the `work_item` and `comment` entries with
  the same `ref`, apply in cursor order. While the adapter retries an entry that failed,
  it may apply a later entry first when neither entry changes what the other depends on,
  such as entries for different items, but not a `grant` entry and an entry for an item
  that the grant covers. The adapter stores a cursor only when every entry before it is
  done. An entry is done once the adapter has applied it, or has passed it: after a
  failure that trying again cannot fix, or when the adapter's retries for it end. A
  `comment` entry is passed only once the adapter has also stopped sending its failure
  report (`changes-failed.schema.json`): on the signed 204, a `403 forbidden` or a
  `400 invalid_request`, or once its retries of the report end. The adapter applies no
  entry of a refused answer, and neither sends that answer's cursor as `after` nor stores
  it.
- A connect pass and a setup pass, signed by Qory Apiary, send a person to the
  adapter's `connect_url` or `setup_url`, and a connect return, signed by the adapter,
  sends the person back. A connect pass may be for a live connection, which connects
  one external account to a connection, or replaces the grant of that account.
- A setup pass may contain `organisation_slug`, the slug of the instance's organisation
  in Qory Apiary: 1 to 40 lower-case letters, digits and hyphens, with no hyphen at either
  end. An adapter may use it to suggest a name at its source, and accepts a pass without
  it. In Go, `SetupPass.OrganisationSlug` is added.
- Grants: a connection has at most one grant that has not ended, for one external
  account at the source. The adapter reports one grant with `POST /v1/grants`, with
  `connection_id`, `grant_ref`, `account` and `pass_nonce`, and the grant is added only
  when Qory Apiary accepts the report. `account` is `{ref, title}`, both required: `ref`
  is the external account's id at the source, and `title` is its display name, one line.
  `GET /v1/grants` returns Qory Apiary's copy of grants, and the adapter matches its state
  to that copy.
- Each collection in a part of `POST /v1/source-collections` requires `grant_ref`, the
  grant under the same connection that covers the collection. Qory Apiary refuses a part
  that contains a `grant_ref` that its copy of grants does not have under `connection_id`,
  `400 invalid_request`, after the checks for `connection_unknown`, `connection_ended` and
  `connection_suspended`.
- Grant end: the adapter reports that the source no longer covers one grant with
  `POST /v1/grants/end`, with `version`, `time`, `connection_id` and `grant_ref`.
  Qory Apiary ends that grant and the collections whose `grant_ref` in the latest listing
  that contains them is that grant's, and the connection stays. In this order, Qory Apiary
  refuses a request that the access key may not make, `403 forbidden`; a `connection_id`
  that it does not hold for this adapter, or a pending connection, `403
  connection_unknown`; a connection that ended, `409 connection_ended`; and a `grant_ref`
  that its copy of grants does not have under `connection_id`, `409 grant_unknown`. On
  success Qory Apiary returns a signed 204 with no body. For a suspended connection,
  Qory Apiary returns the signed 204 and ends the grant.
- Comments from Qory Apiary: an adapter whose source role has `comments: true` receives a
  `comment` entry in the change feed for a comment that a person writes in Qory Apiary on
  a work item taken in from one of the source's items. The entry has `comment_id`, `sc_`
  and 16 lower-case Crockford base32 characters, `ref`, `author_name`, 1 to 100 characters
  on one line with at least one character that is not a space, and `body`, 1 to 65000
  characters. The adapter posts the comment on the item as the integration's account, with
  the first line `<author_name> wrote in Qory Apiary:`, then an empty line, then `body`
  unchanged, and with a mark that contains the `comment_id`, in a form that the source
  keeps and that, where the source allows, people who read the comment do not see.
  Qory Apiary sends `author_name` as it is, with no escaping. The adapter writes it in the
  first line as plain text: it escapes each character or sequence that the format of the
  source's comments would read as markup or as a mention. The escaped name, the other 22
  characters of the first line, the two line breaks after it, and the mark with any line
  break before it are at most 536 characters together: the room that `body` leaves of the
  65536 characters of a comment. Before it posts, it checks the item for a comment with
  that mark, so it posts at most one comment per `comment_id`, and the comment of a post
  whose result is unknown, such as one that timed out, is not posted a second time. It
  sends the posted comment back with `POST /v1/source-items/comments` and its
  `comment_id`, and Qory Apiary matches it to the stored comment and stores no second
  comment. After a failure that trying again cannot fix, or when its retries end, the
  adapter sends `POST /v1/work-items/changes/failed` with `version`, `time`, `comment_id`
  and `reason`: `item_gone`, `not_permitted`, `too_long` or `unreachable`. Qory Apiary
  marks the comment not posted and stores `reason`. It returns `403 forbidden` for a
  request the access key has no permission for. On success it returns a signed 204 with no
  body, and for an unknown or already matched `comment_id` it returns the signed 204 and
  changes nothing. Without `comments: true`, Qory Apiary writes no `comment` entry for the
  source.
- Adapter secrets: the adapter uploads up to 16 values with `POST /v1/adapter/secrets`,
  each at most 16384 bytes, sealed with HPKE `x25519-sha256-aes256gcm` to a pinned server
  key, and `GET /v1/adapter/secrets` returns them sealed to the adapter's access key.
- Calls: when the adapter declares `call_url` in its start-up body, Qory Apiary calls it
  with a `POST` signed with its server key over `qory-call-ed25519-v1`, and the adapter
  signs its answer with its access key over `qory-call-answer-ed25519-v1`, bound to the
  call's signature. `resolve` maps 1 to 64 addresses each to a `grant_ref` and a
  `resource_ref`, or to `covered: false`. `read` returns the text of one document of a
  resource at one version, at most 262144 bytes, or `found: false`, with the exact version
  read in `resolved_at`. `run-credential` returns an access credential for one run: for
  the purpose `harness`, with read access under one grant; for the purpose `work`, for the
  one resource of the run's target collection, with read or write access, inside the work
  credential entry built from the source role's `apply`.
- A `resolve` result may contain `public: true`: the source shows the resource to anyone
  without a credential. An adapter answers it only if it serves `read-public`. A public
  result contains `resource_ref` and `public_ref`, and also `grant_ref` when a grant that
  the adapter holds covers the resource too. `public_ref` is the ref of the resource that
  a request without a credential can use, and may be equal to `resource_ref` in a result
  without `grant_ref`. The adapter decides `public` from the visibility of the resource as
  a request without a credential sees it, never from a grant it holds, and a resource that
  the source shows only to signed-in users is not public. In Go, `Resolved.Public` and
  `Resolved.PublicRef` are added.
- The call `read-public` returns the text of one document of a public resource at one
  version, under no grant, with the answer of `read`. Its body is the body of `read`
  without `grant_ref`. In this order, the adapter refuses a resource that the source does
  not show without a credential, a resource that no longer exists included,
  `403 resource_not_public`; then `404 version_not_found`, `409 document_not_text` and
  `503 source_unavailable`, which includes the source's rate limit. Qory Apiary sends
  `read-public` only with `resource_ref` set to the `public_ref` of a result with `public:
  true`, never with the `resource_ref` of a covered result, and never sends
  `run-credential` for a resource that it reads with `read-public`, so reading a public
  resource gives the run no credential. In Go, `ReadPublic` and `ReadPublicPath` are
  added.
- The `source` role may contain `guide`, short step-by-step help for the set-up step,
  `setup`, and the connect step, `connect`, each optional. Each part has 1 to 10 `steps`
  and an optional `before` and `after`, each a prose line. Qory Apiary shows the guide as
  plain text. It shows a first step that Qory Apiary writes, then the adapter's steps,
  numbered after that first step, so the adapter's steps describe only the adapter's
  system. In Go, `Guide` and `GuidePart` are added.
- The `source` role may contain `targets: true`: the adapter's collections can have a
  target, a place where a run's changes go. An adapter with `targets` handles a
  `run-credential` call with purpose `work` for any of its collections that has a target,
  under the rules of `run-credential.schema.json`. This applies whatever source the run's
  work item came from, and also when the work item came from no item at a source.
  Qory Apiary offers the collections of an adapter with `targets` as places for a run's
  changes, and does not offer them when `targets` is absent. In both cases, Qory Apiary
  accepts the `target` of each collection in a listing (`source-collections.schema.json`).
- The provisioner contract, `contracts/provisioner/v1`, revision 1: the requests with
  which a node pool's starter claims a request for one machine, `POST /v1/pools/claim`;
  reports that it created the machine, `POST /v1/dispatches/<dispatch_id>/dispatched`;
  releases the dispatch before that, `POST /v1/dispatches/<dispatch_id>/release`;
  uploads the log of the machine, `POST /v1/dispatches/<dispatch_id>/machine-log`; and
  reports the result of deleting the machine,
  `POST /v1/dispatches/<dispatch_id>/machine-end`. The starter signs them with the pool's
  access key. The claim answer has the dispatch, its `lease_until`, the run code that the
  machine redeems and the gateway URL that the run code is bound to. A machine end has
  the `state` `deleting`, `gone` or `delete_failed`. A starter sends `gone` for every
  dispatch for which the machine adapter's `make` returned a machine, every dispatch
  whose release was refused `409 machine_exists`, and every dispatch that is the
  `dispatch_id` of a machine in an answer of `list`. It sends `gone` again until
  Qory Apiary accepts it, or until a signed 400, 403 or 404 refusal ends the attempts. A
  starter sends `gone` when the machine adapter's delete call returned that no machine
  with the id exists at the vendor, or when it has no record of a machine for the
  dispatch and a successful answer of the machine adapter's `list`, received at or after
  `max_lifetime_minutes` after the claim, contained no machine for the dispatch; a
  failed `list` is no proof. A starter that has no machine command (`make`, `delete` and
  `list` of a machine adapter) runs the work of a dispatch as a process on its host, and
  the end of that process is the end of the machine. Such a starter needs no `list` and
  no no-record case. For a dispatch for which it started the process, it sends `gone`
  after the process exits. When the starter could not start the process after an
  accepted `dispatched`, it sends `gone` at once. For a dispatch whose `dispatched` was
  refused `409 lease_expired` or `410 gone`, it sends `gone` once no process for the
  dispatch runs, because an earlier `dispatched` may have been accepted with its answer
  lost. When a `dispatched` sent again is refused while the process runs, the starter
  stops the process and sends `gone` after the process exits. For a dispatch whose
  release was refused `409 machine_exists`, it sends `gone` at once when no process for
  the dispatch runs. A released dispatch may still get `gone` with no machine. When it
  had no earlier machine event and no refusal took its slot again, its slot stays free;
  otherwise `gone` frees it. `deleting` and `delete_failed` are optional, and a starter
  that has no machine command does not send them. Each dispatch takes a slot of the node
  pool's instance limit at the claim. A machine event is an accepted `dispatched`, the
  machine's redemption of the run code, or an accepted machine end in any state; a
  machine log is not one. Until the first machine event, the release, the lapse of the
  lease or the end of the dispatch frees the slot. From the first machine event on, the
  slot is kept at least until Qory Apiary accepts `gone`. An accepted `gone` frees the
  slot once the dispatch has ended or is stale, and otherwise when the dispatch ends or
  goes stale. A later machine end other than `gone`, a `dispatched` refused `409
  lease_expired` or `410 gone`, or a refused redemption of the run code takes a freed slot
  again, even over the instance limit. A refused redemption counts only when all of these
  are true. It comes through the gateway that the run code is bound to. Qory Apiary still
  has the run code; Qory Apiary deletes the run code when the work is closed or undone.
  The timestamp of the redemption is within 300 seconds of the clock of Qory Apiary, as
  the enrolment contract requires. The redemption is refused because the run code expired,
  the run ended, or the dispatch is stale or ended. Its proof verifies. It is within the
  limit of attempts with one run code, the limit of the signed 429 `rate_limited` of the
  enrolment contract; past that limit, Qory Apiary records nothing for the refusal.
  Neither `dispatched` nor a redemption of the run code was accepted before for the
  dispatch. Such a refused redemption gets the same answer as an unknown code, the
  unsigned 401 of the enrolment contract, past that limit too. An accepted `gone` never
  takes a slot, and after it no call takes the slot again. An accepted `dispatched` for a
  live dispatch takes no slot. Qory Apiary frees a kept slot `max_lifetime_minutes` plus
  60 minutes after the latest of the claim, the first accepted `dispatched`, the first
  accepted redemption when no `dispatched` was accepted before it, the last accepted
  machine end up to the first accepted `gone`, and the last refusal of a kind that takes a
  slot again, whether or not that refusal took the slot again, even when no `gone`
  arrives. An accepted `dispatched` or redemption sent again does not move that time. A
  claim may contain `offers`: the machines the pool can create, each a `machine_spec` of
  vCPUs, memory, disk, architecture and virtualization. Qory Apiary gives a claim with
  offers only work for a run whose machine type one offer fits. An answer to a claim with
  offers has the run's machine type in `machine` and its spec in `machine_spec`, and an
  answer to a claim without offers has neither. A dispatched may contain `machine_type`,
  the vendor's type of the machine. In Go, `MachineEnd`, `MachineEndDeleting`,
  `MachineEndGone`, `MachineEndDeleteFailed`, `MachineSpec` and `MachineSpec.Fits` are
  added.
- The machines contract, `contracts/machines/v1`: a machine adapter makes and deletes
  machines at one vendor, and the provisioner runs it as
  `<adapter> <command> --settings FILE` for the commands `check`, `make`, `list`, `log`
  and `delete`. Each command reads one JSON request on standard input and writes one
  answer of at most 1 MiB on standard output, or writes an error and exits with status 1.
  A second `make` with the same `dispatch_id` makes no machine. The `check` answer has
  `offers`, the machines the adapter can make with its settings, which the provisioner
  sends in its claims. `make` has `machine_spec`, and the adapter makes the smallest
  machine in its settings that fits it. The `make` answer may contain `machine_type`,
  the vendor's type of the machine.
- The explore contract, `contracts/explore/v1`: `inputs.schema.json`, the run's inputs for
  the step `explore`. In the inputs, `ticket` is absent when the work item was not taken
  in from an item at a source.
- The diagnostics contract, `contracts/diagnostics/v1/diagnostics.schema.json`: the run
  diagnostics, the document that Qory Apiary returns about one run in the 200 answer to
  `GET /v1/runs/<run id>/diagnostics`, and that **Copy diagnostics** on the run page
  copies. It contains the run, its queue entry, its dispatch, the steps of its preparation
  and why the preparation stopped, the run's last events and terminal output, and, for an
  instance admin and a diagnostics key only, the machine logs. Text members contain the
  text as Qory Apiary stored it, unfiltered, so a secret that the run printed appears as
  printed. `leaked_secrets` lists each secret that the run printed as compromised, with
  its kind, where it appeared and a message to revoke or rotate it, and
  `leaked_secrets_omitted` counts those beyond the first 1000. Entries found in a machine
  log are present only when the document has the machine logs. The redacted fields of the
  run never appear as fields, and variables appear by name only. `run.machine` contains
  the `type` and the display `name` of the machine type that the run used. `run.machine`
  is absent when Qory Apiary has no record of the machine type, and `type` or `name` is
  absent when Qory Apiary has no value for it. `run.model_keys` lists the model keys the
  run was given, each with `credential`, `default`, `provider` and `name`. A person reads
  `provider` and `name` only for a provider of the run's organisation; a reader with a
  diagnostics key reads them for every provider. No key value, email of a sign-in or
  account id is in `run.model_keys`. The run list,
  `contracts/diagnostics/v1/runs.schema.json`, is one page of the runs of the instance in
  the 200 answer to `GET /v1/runs`. The request is signed with a diagnostics key. The rows
  are ordered by `created_at`, the last first, then by id, the greatest first. The query
  parameters `workspace` (`<organisation>/<workspace>`), `work_item` (a work item number,
  only with `workspace`), `workflow`, `state` and `since` select the runs. `before` is the
  `next` of the previous page. `limit` is 1 to 100, 25 by default. Each row contains the
  run's id, number, organisation, workspace, workflow, work item number and title, state,
  reason, `created_at`, `started_at` and `duration_seconds`. A reader accepts a `state`
  other than the six that the run diagnostics list, and shows it as it is. A bad parameter
  is refused with 400 `invalid_request`. The refusal, `runs-refusal.schema.json`, contains
  the parameter's name in `parameter`. The query is read as
  `application/x-www-form-urlencoded`, so `+` is a space. A request whose query is not
  valid UTF-8 after percent-decoding is refused with 400 and a body that is not defined,
  which can come before the request is verified. Version 1 changes only by adding members
  and row states, so the schemas of the diagnostics contract accept a member they do not
  define. In Go, `DiagnosticsBase`, `DiagnosticsFS`, `CompileDiagnostics` and
  `DiagnosticsDocument` are added. For the run list, Go adds `RunList`, `RunListRow`,
  `RunListOrganisation`, `RunListWorkspace`, `RunListRefusal`, `RunListInvalidRequest`,
  the parameter names `RunListQueryWorkspace` to `RunListQueryLimit`,
  `RunListDefaultLimit` and `RunListMaxLimit`.
- The run documents, `contracts/run/v1/documents.schema.json`: the object that a machine
  receives, signed, when it redeems its run code. `step`, `domain` and `inputs` are
  present for every run. `access`, `target`, `target_version`, `work_item`,
  `run_settings`, `time_limit_minutes`, `shared_run`, `type_settings`, `workflow`,
  `harness_hidden`, `harness` and `build` are present as the schema describes each.
  `target_version` is the exact version at which Qory Apiary checked for the harness file of the target.
  `harness` is present in three cases: that file is absent, its `harness` section has no
  `extends` and lists no module, or the file was not read. In each of these cases, the
  machine composes `harness`. The registry host of `build.image_destination`,
  `build.environment_destination` and `build.environment_image` is lower case only, and a Docker Hub
  host is refused. `workflow` and each name in `harness.workflows` are a lower-case
  letter, then up to 54 lower-case letters, digits and hyphens, so that
  `workflow-<name>` stays within 64 characters. The rest of this entry applies to a
  target that is a repository, as described under `target_version`. The machine
  composes the harness file of the target at `target_version` when its `harness`
  section has `extends` or lists a module. A branch of the run's work item does not
  change that version. If the run works on such a branch, the machine checks it out after
  the compose. An agent may change, on that branch, the harness file of the target or a
  file that the compose reads. A run composes that change only when the run's
  `target_version` contains the change.
- The `harness` section of the run documents extends a stack or defines one. A section
  without `extends` defines a stack: it requires `modules`, at least one, and may contain
  `workflows`, each `<name>: {access, plan, tier}` with the names, keys and values of
  `workflows` in `qory-stack.yaml`, so the stack declares the access level, the plan and
  the tier of each of its workflows. `plan` is the artifact type whose launch version
  sets what a run of the workflow may push, such as `build-plan`, and only a workflow
  with `access` `write` has one. `tier` is `light`, `balanced` or `thinking`, the tier of
  the model and effort of the run's main session. A section that defines a stack,
  without `extends`, takes no target: the machine composes it for the runtime of the
  session: `run_settings.runtime` for session 1; for a later session, the `runtime` of
  its `model_choice`, or `run_settings.runtime` when it has none. A section with
  `extends` takes the workflows of its base, and the schema rejects `workflows` in it.
  In Go, `HarnessSection.Extends` is a pointer, nil for a section that defines a stack,
  and `HarnessSection.Workflows` and `HarnessWorkflow` are added. `bind` maps a kind,
  `agents`, `commands` or `skills`, to its roles, each to the name of one entry of that
  kind: `bind: {agents: {developer: web-developer}}`. A group role of the kind `agents`,
  a role that several agents fill, takes a list of 1 or more agents, as in qory's
  `qory.yaml`: `bind: {agents: {reviewers: [copy-reviewer, legal-reviewer]}}`. A name may
  appear twice in a list. A list on a `commands` or `skills` role and an empty list fail
  the schema. A list on any `agents` role passes it; qory's compose fails for a list on
  a role that is not a group in the module manifests. In Go,
  `HarnessSection.Bind` is a `map[string]map[string]BindValue`: `BindValue.Name` is set
  for a name, and `BindValue.Names` for a list, and each is written back in the form it
  was read in. Decoding a `HarnessSection` ignores a bind kind other than `agents`,
  `commands` or `skills`. A module role that no bind fills stays unfilled, and the reader
  must not compose that module role. Decoding returns an error for a kind whose value is
  null, for a role whose value is null, for a list on a `commands` or `skills` role, for
  an empty list, and for a null item of a list.
- Package `contracts` embeds every contract, with `ProvisionerFS`, `RunFS`, `ExploreFS`
  and `MachinesFS` beside `FS`, and compiles their schemas with `CompileProvisioner`,
  `CompileRun`, `CompileExplore` and `CompileMachines` beside `Compile`. A schema that
  refers to another embedded schema, or to a schema of the Forager contract, compiles with
  nothing fetched. Go types such as `Adapter`, `Grant`, `RunCredential`, `Claim`,
  `Documents` and `MachinesMake` marshal to the documents that their schemas accept.
  `CheckDescription`, `CheckModelProvider` and `CheckEgressHosts` check the rules of a
  description that its schema describes only in words.
- `conformance.Description` also checks a description's `model_provider` role and
  `egress_hosts`, and refuses an API `auth` of the scheme `header` whose header
  conformance reserves, as `conformance.Credential` refuses one in an `apply` entry.
  `conformance.DataDescription` checks a data description by the same rules.
- `release.yml` attaches `description.json` to each release: the description that
  `<program> describe` prints and that passes the `conformance.Description` check.
  `checksums.txt` lists its SHA-256 beside the archives.

### Changed

- `domain` of the run documents and of the explore inputs is the key of the workspace's type,
  which may have dots, such as `qory.marketing`. The new definition `type_key` of
  `definitions.schema.json` has its form. `software` stays valid, and `domains` of a
  description keeps its form.
- In the run list, the answer to `GET /v1/runs`, `workflow` of a row is the workflow that the
  run runs now or ran last. Before, it was the workflow that the run starts, which it still is
  until the first one starts. The query parameter `workflow` selects the runs that run or ran
  that workflow, or will start with it. Before, it selected the runs that start it.
  `run.workflow` of the run diagnostics stays the workflow that the run starts. Only
  descriptions of `runs.schema.json` and `diagnostics.schema.json` change.
- In the next-session request, `base` `merged` means that qory merged the base and pushed the
  merge. While a merge with no conflict is not pushed, qory leaves out `base` and
  `base_version`, in the request and in each entry of `change_requests`, and `draft_version`
  is the pushed head commit. After the push, the first request without `conflicted` has
  `merged`, with the `base_version` of the pushed merge, also when it is the request of a
  later session, `base_held` held the merge after that session, or a newer merge is not
  pushed yet. No member, value or rule of the schema changes.
- The `fixer` `instance_admin` of the run diagnostics also stands for a build that failed on
  Qory's side: `exit_reason` `build_platform_failed` or `environment_image_missing`. No value
  changed.
- The release rule in the README is a file layout at a release location: the tag
  `vX.Y.Z`, and the archives, `description.json` and `checksums.txt` at `<base>/<file>`. A
  GitHub release is one release location; a GitLab release, a Forgejo release and a plain
  https directory are the others. `release.yml` is the rule's producer for GitHub. The files
  and their names are unchanged.
- In `descriptions/litellm.json`, the `address` setting has the description "The proxy's
  https address without /v1." and `examples` `["https://litellm.example.com"]`, and no
  longer has the sentence on a proxy at a private network address.
- The `workflows` text of the run documents names qory's `config.schema.json` in place of
  `stack.schema.json`.
- A step's `output.text` in diagnostics has no length bound of its own; the document's
  8 MiB bound applies.
- In the run diagnostics, a step's `name` is qory's name with its first letter in upper
  case, and an image step's is Pull the images, in place of the image's reference.
- `shared_run` is true for every run with `access` `write` at a stage. The rule for a work
  item at the work stage of its process or a later one is gone. A run of a stage that its
  process marks, of a work item that has a change request, or with `change_requests` keeps
  it.
- The `stage` of findings, of their events, of `open_blocking` and of the
  `open_blocking_findings` refusal is a stage id, `st_` and 10 characters, in place of a stage
  name, because a stage name can repeat across processes. The first line of the
  `open_blocking_findings` message has the stage id, then the stage name in brackets, which
  Qory Apiary adds: `st_8w3k0q9t2v (build) has 2 open blocking findings.`
- The texts of `trigger` and `deliver` of the run documents and of `draft_version` of the
  next-session request say the run's process, in place of one process for each work item.
  `target_version` says that the machine checks out the branch in `write_place.ref`.
  `access` `write` gives a write credential for each collection that the run writes. The
  expected head of `push_head_changed` is the place's last recorded push.
- A run with any `access` may have `change_requests`, and the run checks them out. Only a
  run with `access` `write` may write to them.
- The texts of the schemas, the READMEs, the Go comments and the example data say "change
  request" where they said "draft". A destination may have no draft state. No member, value,
  rule or Go name changes. "draft" stays where it is the name of a member, such as
  `draft_version`, or the state of a pull request. The texts of the submit program contract
  follow: the program opens or updates the change request, as a draft where the forge has
  drafts, and `QORY_SUBMIT_DRAFT`, the `draft_` keys and the Go names keep their names.
- The `log.text` of the run diagnostics, `diagnostics.schema.json`, is at most 4 MiB, 4194304
  characters. The document is still at most 8 MiB, and `log.truncated` does not change.
- The descriptions of `build.environment_destination` and `build.environment_image` say the same
  rule: the build uses neither of them when the environment definition alone does not determine the
  environment image, or when the definition at the commit that it fetched is not the one that
  `environment_ref` names. The build then makes the target as one image. Before this change,
  `environment_image` had no such exception. The members and their rules do not change.
- The descriptions of `build.environment_destination` and `build.environment_image` now read: one
  workspace shares one environment image per CPU architecture among all of its targets with the same
  environment definition, and a pool of that architecture uses it. Qory Apiary keys the image
  by organisation, workspace, `environment_ref` and architecture. Before this change, the text said
  the image was shared among all targets of the organisation. The members and their rules do not
  change.
- `environment_ref` of a collection that is a git repository is the git object id of the tree
  `.devcontainer` at the head of the default branch, or, when there is no such tree, of the blob
  `.devcontainer.json`. For any other collection it stays whatever id the adapter uses. The
  members and their limits do not change, and Qory Apiary still reads no meaning into the
  value.
- The environment image is built in the run that needs it, not in a separate run. The
  documents of a run have a new optional member, `build`: an object with
  `environment_ref`, `image_destination`, exactly one of `environment_destination` and
  `environment_image`, and optionally `largest_prebuilt_image_bytes`. Each member has the
  rules that the top-level member of the same name had. `build` needs `target`, and so
  `access`. It builds the head of the default line of the place of `target`, which for a
  repository is the default branch, whatever `target_version` is. It never builds
  `target_version` or the work branch, so the branch of one ticket cannot change the
  cached image. Qory Apiary lists `/build` in `must_understand` whenever it sends `build`,
  so a qory that does not know `build` refuses the documents instead of starting without a
  build. The schema does not check that. A run with `build` reports its result with
  Forager's `dev.qory.run.built`. In Go, `contracts.Build` and `Documents.Build` are new.
  The end codes `prebuilt_image_too_large`, `environment_image_missing` and
  `prebuild_failed` keep their names and now describe the build in the run.
- The model list names Claude Fable 5.2, not Claude Fable 5.1. The ids are `claude-fable-5-2` in
  `descriptions/anthropic.json` and `descriptions/claude-subscription.json`, and
  `anthropic/claude-fable-5.2` in `descriptions/openrouter.json`. A session setting that
  names `claude-fable-5-1` needs the new id.
- `full_suite` moves into `type_settings`, a new member of the run documents and of the
  next-session answer for a session. `type_settings` is an object whose members this
  contract does not list. The process of the workspace type registers its schema, and
  the schema of the software factory requires `full_suite` in it. The run documents have
  it only for the step `workflow`. The answer for a session had `full_suite` as a required
  member and has `type_settings` as an optional one.
- A target has the ref of one of the adapter's collections, `collection`. It may have an
  `address` with `system` and `path`. Before, `system` and `path` were required. The place
  of a run in another system, such as an advertising profile, has a `collection` and no
  `address`. `ParseSubmitLines` and `ReadSubmitRun` check that an address is on the
  repository's system only where `system` is not empty. The other rules of an address
  stay. `run.target` of `diagnostics.schema.json` has the same two members, and still
  accepts a member it does not define. Its `address.system` and `address.path` have the
  rules of `$defs/target`. `$defs/address_path` is the path of an address: 1 to 200
  characters and no control character.
- The `pattern` of `$defs/url` in `definitions.schema.json` now refuses URLs that the
  description excludes and that only the `format` keyword refused. A host takes only the
  percent-encodings `%25` and `%80` to `%FF`, so `https://a%41.example/` fails the
  pattern. After the closing bracket of an IPv6 host, the URL may only end or continue
  with `:`, `/`, `?` or `#`, so `https://[::1]ab/x` and `https://[::1].5/x` fail it. The
  description is unchanged.
- `run_settings` has no `time_limit_minutes`. The time limit of session 1 is
  `time_limit_minutes` in the run documents, with the same limits, 1 to 1440 minutes.
  `contracts.RunSettings` has no `TimeLimitMinutes`.
- The module requires Forager at its main commit b6ac9f0
  (`v0.7.1-0.20261023001330-b6ac9f060456`), in place of v0.7.0.
- The contract describes `domains` as applying only to where work comes from: a
  credential of the `credential` role reaches a run in a workspace of any domain.
- The tier map of the run documents, `run_settings.tiers`, has the tiers `light`,
  `balanced` and `thinking`. `contracts.Tiers` has the member `Balanced`.
- When a node pool's starter created no machine for a dispatch, the machine log,
  `POST /v1/dispatches/<dispatch_id>/machine-log`, contains the error text of its attempt
  to create one, such as the error that the machine adapter wrote. The members of the
  machine log and revision 1 of the provisioner contract stay as they are.
- Qory Apiary refuses a `changes-submitted` reply, 400 `invalid_request`, when
  `address.url` breaks one of these rules, as in the submit program contract:
  - The host is the `system` of the entry's `target.address`, in lower case.
  - The address has no port, query or fragment.
  - The path is not empty or `/` alone.

  Where the target has no `address`, only the form of `$defs/url` applies. The schema
  accepts such a reply. The fixture
  `refused-by-apiary/changes-submitted-address-other-host.json` shows it.
- A reader that cannot read a refusal, or cannot meet its `must_understand`, acts on the
  status alone. On 403 or 409 it changes nothing and sends the request again. The
  integration refusal says to send it with backoff, and the provisioner refusal at the
  next check. In the integration refusal, such a 403 never counts as the connection ended.
  A machine-end is the exception in the provisioner refusal: it stops on a signed 400, 403
  or 404, read or not.
- A Go reader of a contract document matches a member name by exact case. Before this
  release, a member such as `MUST_UNDERSTAND` or `STATE` set the field of `must_understand`
  or `state`, because `encoding/json` ignores letter case. The schemas treat such a member
  as undefined, so the reader and the schema disagreed. Each `json` tag in the `contracts`
  package has the option `case:strict`. In the default build of Go 1.27, where the
  `jsonv2` experiment is on, `encoding/json` and `encoding/json/v2` both honour it.
  A program built with `GOEXPERIMENT=nojsonv2` reads these members regardless of case.
  `CheckMustUnderstand`, `Tier` and `HarnessSection` read the same way.
- A prose line (`$defs/line` of `description.schema.json`) refuses every control character
  (category Cc), U+2028 and U+2029. It also refuses every format character (category Cf)
  except U+200C and U+200D. Before this release, it refused a fixed list of characters.
  That list missed format characters such as the tag characters U+E0001 and U+E0020 to
  U+E007F. Emoji sequences and some scripts need U+200C and U+200D, so both stay allowed.
  - These members refer to `$defs/line`, so they have the rule: the lines of a description,
    the `vendor`, the `author_name` of a comment, and the `title` of a change request.
    The `title` of a subject and, in the explore inputs, the member `name` have it too.
  - The subject `id` of the run documents refers to `$defs/line` too. Before this release,
    it refused only control characters, U+2028 and U+2029.
  - These members have a copy of the pattern, because their length limit is above 300
    or they allow tab, line feed and carriage return: the failure `detail`, the account
    `title` of a grant, and the explore inputs `text`. `text` allows those three controls.
  - A change request title and the `author_name` of a comment also need a character that is
    not a space, U+200C or U+200D. Before this release, a value of U+200D alone was valid. A guide line of U+200D alone
    stays valid.
  - The rule follows the Unicode version of the Go toolchain that builds the program
    (Unicode 17.0.0 with Go 1.27.4). A later Unicode version can add characters to Cf.
    A validator on another Unicode version can accept them.
  - A validator that does not read `\p{Cc}` and `\p{Cf}`, such as an ECMA-262 engine
    without the `u` flag, cannot use these patterns as written.
  - `ParseSubmitLines` reads the title patterns from the schemas, so it has the same rule.
- The adapter sends a grant report again after every answer that is not final, until the
  `expires_at` of the linked connect return. These are `409 pass_unknown`,
  `403 connection_unknown`, `409 connection_suspended`, and a `403` or `409` that the
  adapter cannot read. It uses the backoff of `grant.schema.json`, also while the connection
  is suspended. After `expires_at`, the adapter stops sending the report and drops
  the grant, unless Qory Apiary's copy has it.
- Three texts called Forager's `auth`, `credential` and `dev.qory.run.exited` closed: the
  READMEs of the integration and run contracts, and `outcome.schema.json`. Forager's
  `auth`, `credential` and the data of `dev.qory.run.exited` are open. A reader ignores a
  member that their schema does not define, unless `must_understand` lists it. A reader
  refuses an unknown `scheme` or `format`. No member changed.
- The module requires Forager at the commit 3a8876d (`v0.7.1-0.20261120100355-3a8876d85c0d`),
  in place of 5e9ca86. From that commit, a reader of Forager's `auth`, `credential` and
  the data of `dev.qory.run.exited` ignores a member that their schema does not define,
  unless `must_understand` lists it.
- The module requires Forager at its main commit 42f0a41
  (`v0.7.1-0.20261203104452-42f0a413d231`), in place of 3a8876d. From that commit, an
  apply item of Forager's run configuration and credential answer has `methods`.
- The module requires `golang.org/x/text` v0.45.0, in place of v0.14.0. The new version has
  the fixes for GO-2026-5970 and GO-2026-6629. This module does not call the affected code.
- The run contract describes the numbers of workflow sessions. A workflow session after
  session 1 starts only after a next-session answer. qory can run an agent hook as a
  session between two workflow sessions. The hook session takes the next Forager session
  number, and qory sends no next-session request for it, so the `session` numbers in the
  requests can have gaps. The `session` numbers in the answers stay Qory Apiary's sequence
  numbers, with no gaps. The text is in the run contract README, `session` of
  `next-session-request.schema.json` and `next-session-answer.schema.json`, the request
  and `shared_run` descriptions of the run contract schemas, and the comments of
  `NextSessionRequest`, `NextSessionAnswer` and `Documents.SharedRun`. A request follows
  each workflow session that did not pause, not each session. No schema keyword changed.
- `max_lifetime_minutes` of the claim answer is an integer from 15 to 10080 (7 days), up
  from 1470. The schema accepts 10080 and refuses 10081. The contract stays at revision 1.
  The fixture `claim-answer/max-lifetime-minutes-10080.json` is valid, and
  `invalid/claim-answer-max-lifetime-minutes-1471.json` is now
  `invalid/claim-answer-max-lifetime-minutes-10081.json`.
- `previous.address` is the newest address that the adapter reported for the change request,
  from any earlier entry. An entry with no `previous` starts a new change request, and its
  version ids and those of the entries after it for the same `target.collection`, up to the next
  entry with no `previous`, name that change request. An entry of a version is not written again
  while its change request is accepted or closed. When the change request is opened again, the
  entry of its newest version is written again if `handed_over` or `verification` now differs
  from the value last written.
- The integration README and `description.schema.json` say that a reader also refuses a
  `must_understand` that lists a member it does not read. Their example pointer is
  `/roles/source/apply`, in place of `/roles/source/program`.

### Removed

- `runs_locked_checks` is no member of a workflow in `harness`, which this module had after
  0.3.0 and before this release. qory refuses it in the run documents. In Go,
  `HarnessWorkflow.RunsLockedChecks` is removed.
- `submit_module` is no member of the adapter's start-up (`adapter.schema.json`) or of the
  run documents (`documents.schema.json`), and `$defs/submit_module` and
  `$defs/harness_pinned_source` are gone. A run with a run code has no submit program; the
  forge's adapter opens the change request from the change_request entry. In Go,
  `SubmitModule`, `Adapter.SubmitModule` and `Documents.SubmitModule` are removed.
- The `severity` `needs-approval` of the run contract. A finding is `blocking` or
  `non-blocking`; a reader refuses `needs-approval`.
- The entry kind `watch` of the change feed (`changes.schema.json`), which this module had
  after 0.3.0 and before this release. Qory Apiary writes no such entry. In Go,
  `ChangeWatch` is removed.

### Fixed

- The run state `paused` is accepted by `diagnostics.schema.json` and listed in
  `runs.schema.json`. `outcome.schema.json` says a paused run has ended.
- `outcome.schema.json` says that the run's push proxy refuses a push that is not a plain
  push to one of the refs of the push credential.

## [0.3.0] - 2026-10-12

### Upgrading

- Require `github.com/qoryai/integrations` v0.3.0, and call the workflows at `@v0.3.0`.
- `release.yml` publishes nothing unless `<program> describe` prints a description that
  `conformance.Description` accepts, and the integration's `go.mod` requires this module
  at v0.3.0 or later.
- `conformance.Credential` refuses an `apply` entry of the scheme `header` whose header it
  reserves, and its refusal of an answer that Forager's schema refuses starts
  `credential: the gateway's schema refuses the answer:`. A test that matches the old
  text changes with it.

### Added

- Command `integration-conformance`, `cmd/integration-conformance`: reads one description
  on standard input and checks it with `conformance.Description`. It exits 0 when the
  description passes, 1 with the refusal on standard error when it does not, and 2 when
  it is given an argument or cannot read standard input.
- `release.yml` runs `<program> describe` and checks the description with
  `conformance.Description`, through `integration-conformance`, built within the
  integration's Go module, at the version of this module that the integration's `go.mod`
  requires. A describe that fails, a description the contract refuses, or a `go.mod` that
  does not require `github.com/qoryai/integrations` publishes nothing.
- `conformance.Credential` refuses an `apply` entry of the scheme `header` whose `header`
  is one it reserves: a name in `conformance/headers.json`'s `refused`, or one that starts
  with a prefix in its `refused_prefixes`, compared in lower case, such as `Cookie` or
  `X-Forwarded-Host`. Each such entry is refused separately, and the refusal names the
  entry's index and the header. The error has an `Unwrap() []error` method that returns
  the refusals. The text of every other refusal is unchanged, but for the one under
  Changed.

### Changed

- `go.yml` runs its job in `ghcr.io/qoryai/ci-images:golang-1.27`, by digest, in place of
  `docker.io/golang:1.27`: a copy of Docker Hub's official `golang:1.27` image, under the
  same digest, in a public package of qoryai's. It is pulled without a login, so a
  repository that calls `go.yml` grants no permission for it, and it is out of reach of
  the pull limits that Docker Hub and Amazon's copy set for pulls made without a login.
- The module requires `github.com/qoryai/forager` v0.7.0 in place of
  `github.com/qoryai/runner`, and `conformance.Credential` checks an answer against
  Forager's `credential.schema.json`, in `contracts/forager/v1`. Its refusal of an answer
  that schema refuses reads
  `credential: the gateway's schema refuses the answer: …`, where it read
  `credential: the runner's schema refuses the answer: …`.
- The contract, the README and the guide declare an integration under `gateway.integrations`
  in a machine's `~/.config/qory/forager.yaml`, which `qory` expands under
  `gateway.credentials`, where they said `integrations:` in `runner.yaml`. The program is
  installed on the machine where the gateway runs.
- The contract no longer reserves the role names `tool`, `work_source` and `output`, and no
  longer says how a control plane offers integrations by `domains`. What validates is
  unchanged.
- `go.yml` keeps Go's build cache between runs, next to the module cache: it restores the
  newest one saved for the same Go version, preferring the same `go.sum`, and each passing
  run saves the cache for its `go.sum`.

## [0.2.0] - 2026-09-30

### Upgrading

- Require `github.com/qoryai/integrations` v0.2.0, and call the workflows at `@v0.2.0`.
  The Go module proxy and the checksum database hold v0.1.0 as an earlier tree of this
  repository: `qory-github` under `github/`, and no `conformance` package. They keep that
  tree for good. So `go.mod` retracts v0.1.0, and v0.2.0 publishes the tree that the tag
  v0.1.0 on GitHub points at, the one described under 0.1.0 below. Nothing else changes.

## [0.1.0] - 2026-09-29

### Added

- The integration contract, `contracts/integration/v1`: `<program> describe` prints one
  JSON document, `description.schema.json`, with the integration's name, the domains it
  serves, its settings as a JSON Schema, a secret marked `writeOnly`, and the roles it
  plays, `credential` with the argument and the hosts of a runner definition. Every role
  is started as `<program> <role> --settings <json> -- [arguments]`, so a reader expands
  any declared integration into its definitions from its description alone; a `$` of the
  settings is written `$`. A secret is a top-level setting with a `<name>_file` in
  its place on a command line. A program exits 0 with one document on standard output, or
  non-zero with one line on standard error.
- Package `contracts`, which embeds the contract, its schema and its fixtures, and
  compiles the schema.
- Package `conformance`, which checks what a program prints: `Description` what
  `describe` printed, against the schema and the secret rule the schema cannot express;
  `Credential` a credential role's answer, against the runner's credential schema;
  `Failure` how a failed command ended, a status other than 0, nothing on standard output
  and one line on standard error.
- The workflows every Go integration calls: `go.yml`, its formatting, vet, tests, build
  and doc comments, and `release.yml`, which builds the program for Linux and macOS, amd64
  and arm64, and publishes the release by one rule, README §Release rule.
- The catalog of integrations in the README, `qory-github` first.
- `docs/writing-an-integration.md`, the guide: what an integration is, its roles, the
  contract in short, secrets, names, layout, testing, releasing and declaring it.

### Moved

- Each integration lives in a repository of its own: `qory-github` is in
  [qoryai/qory-github](https://github.com/qoryai/qory-github), and a new integration
  starts from [qoryai/integration-template](https://github.com/qoryai/integration-template).
  This repository keeps the contract, the module every integration imports, and the
  catalog.

[Unreleased]: https://github.com/qoryai/integrations/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/qoryai/integrations/releases/tag/v0.3.0
[0.2.0]: https://github.com/qoryai/integrations/releases/tag/v0.2.0
[0.1.0]: https://github.com/qoryai/integrations/releases/tag/v0.1.0

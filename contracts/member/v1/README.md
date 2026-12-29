# Member contract, v1

The calls that qory makes when a member logs in to Qory Apiary from the terminal, takes a work
item into a program on the member's computer, such as Claude Code, answers or comments on it
there, and hands it back. The files in this directory are the schemas and the fixtures that a
writer and a reader are tested against.

| Call | Request | Answer |
|---|---|---|
| `POST /v1/login/code`: ask for a code by email | `login-code.schema.json` | `200`, `login-code-answer.schema.json` |
| `POST /v1/login`: log in with the password or the emailed code | `login.schema.json` | `201`, `login-answer.schema.json` |
| `GET /v1/member`: check that the member key works | no body, signed with the member key | signed `200`, `member.schema.json` |
| `POST /v1/work-items/take`: take a work item | `take.schema.json`, signed with the member key | signed `200`, `take-answer.schema.json` |
| `GET /v1/work-items/<work_item_id>/artifacts/<version_id>/files/<filename>`: read a file of an output | no body, signed with the member key | the same answer as `GET /v1/runs/<run_id>/artifacts/<version_id>/files/<filename>` |
| `POST /v1/work-items/<work_item_id>/decide`: answer, comment, or do another act of `acts` | `decide.schema.json`, signed with the member key | signed `204`, no body |
| `POST /v1/work-items/<work_item_id>/hand-back`: hand it back | `hand-back.schema.json`, signed with the member key | signed `204`, no body |

`refusal.schema.json` is the refusal of all of them. Version 1 changes only by adding members
and codes, so a reader ignores a member that a schema does not define.

## Log in

qory may send `GET /v1/member` unsigned before it asks for the email address: `404` means that
this Qory Apiary has no log-in from the terminal, and `401` that it has. So nobody types a
password for an address that cannot take it.

1. Without a password, qory sends `POST /v1/login/code`. The answer is the same for every
   address, and Qory Apiary sends it before it looks the address up. If the address has an
   account, Qory Apiary emails it a code.
   A code looks like `K7QM-2XVD`. It works once, for 10 minutes, and is accepted in either
   case and with or without the hyphen.
2. qory sends `POST /v1/login` with `password`, or with `attempt` and `code`. It sends the
   email address, the password and the code as the member typed them.
3. qory enrols the computer with the `enrolment_code` of the answer, at
   `POST /.well-known/qory-enrolment`, as Forager's `enrolment.schema.json` describes. The
   enrolment makes the member key.
4. qory sends `GET /v1/member`, and shows the `computer` of the answer: it is
   `dana-macbook-2` when the member already has a key named `dana-macbook`.

The two log-in calls are unsigned, `application/json`, and at most 8192 bytes. Their answers are
unsigned, with `Cache-Control: no-store`. The other calls are signed as the requests of the
[integration contract](../../integration/v1/README.md) are, with `X-Qory-Contract-Version: 1`.

## Take a work item

qory sends the number of a work item, or the key or the address of a ticket. A ticket that
nobody took in is taken in first. `workspace` and `address` narrow what fits. `address` is
where the member works: for a repository, the host and the path of the checkout's remote. Take
looks only at what the member reaches, so each refusal but `404` is about something that the
member may see.

A work item can have several runs that wait, such as one for each target. Take gives the run
whose target has `address`. Without `address`, or when it fits no target, take gives the run
that a machine would get first. The run's documents have its target.

The `200` answer means that the member has the work item. It is at most 16 MiB (16777216
bytes), and has one of four forms:

- **`run`:** the live run. qory starts work, with the calls of the
  [run contract](../../run/v1/README.md#a-run-that-a-member-has). Another take of the same
  work item gets the same run, so a program that was closed and opened again goes on.
- **`waits_for`:** the run cannot start yet. qory sends take again until the answer has
  no `waits_for`, because Qory Apiary does not start the run without it.
- **`decision`:** the stage waits for a person and no run is live. qory shows the decision to
  the member, as [Decide](#decide) describes.
- **None of them:** nothing is due, and `stage.state` says why, such as `done`.

When the run is on a machine, the refusal is `run_active`. Its `workspace` is the workspace of
the work item, which qory names when it asks the member whether to cancel that run. If the
member agrees, qory sends the `run_id` as `cancel_run`, with each take until the answer has no
`waits_for`. Qory Apiary cancels only the run that `run_active` names. Any other `cancel_run`
cancels nothing and changes no answer. A refused take cancels nothing. When a run of another
work item holds the place, the answer is `200` with `waits_for` `write_place`.

`next_session` is the newest next-session answer of the run. When it is `{"next":"end"}`, the
program closed before the end call, and qory sends that call.

## Decide

`decision` has what the member needs to decide, `acts`, what this member may do now in the
program, and `on_page`, what this member may do now only on the work item's page. `kind` says
what the stage waits for: `answers`, `approval` or `stopped`. For a `kind` that qory does not
know, it shows the words and the acts. An `approval` and a `stopped` stage can have `questions`
too: open questions of another process of the work item that the member may answer there.

What lets work pass a stage is on the page only: approve, accept a stopped stage, switch to
another track, or start at a later stage than the first one offered. The verdict of a start run
that a member has follows this too: only the first start stage counts, and with a later one the
run ends with no stage picked. What asks for more work or ends it can be in `acts`: answers, a
comment, run again, start at the first stage offered, move back, undo a change, or close the
work item.

1. qory shows the decision. The member may have no run to read from, so qory reads the files of
   `outputs` with `GET /v1/work-items/<work_item_id>/artifacts/<version_id>/files/<filename>`.
   qory shows the `title` of an output: `name` and `type` are not for people. It shows the
   labels of `on_page` with the address of the page, `work_item.url`.
2. The member picks an act in the program's dialog, and gives the answers and the comment that
   the act takes. When both are `optional`, decide needs at least one of the two. An act takes
   both only where one run reads both: otherwise there are two acts, each with its `starts`.
   `starts` is what the act starts.
3. qory sends decide with `seen` of the decision and the `id` of the act.
4. After the `204`, qory sends take again. After a decision on the page, the next take gives
   what comes next.

The act comes from the member in the program's dialog, which shows the words of Qory
Apiary, and never from a file or the agent. Qory Apiary cannot check this.

These members of an output show what happened to it since the last approval by a person. A
version that is only linked to a member's answer or to a record of a run does not count as
approved.

- **`change`:** `new` when that approval did not have the output, and `changed` when it had another
  version. Absent when nothing changed, and when no person approved before.
- **`earlier`:** for `changed`, the version that a person approved before. The file call serves
  its files too, so qory can show both texts.
- **`mark`:** the page's words when a person asked for the change, such as "Changed on your
  request". `mark` does not say whether an output changed: `change` does.

`notices` are the other lines that the page shows for this decision, each with a `kind` and a
`text`:

- **`qory_changed`:** one thing that a run changed by itself since the last approval by a
  person, with its reason. Each thing is one entry, so qory can count them.
- **`missing_output`:** an output that is missing.
- **`unread_comments`:** such as "Approve leaves 3 comments unread."
- **`approval_blocked`:** why the page does not offer Approve, such as an open blocking finding,
  or who can approve.
- **`change_request`:** a change request of the stage, with its state. Where change requests can
  pass the stage, it passes without an approval by a person once all of them are accepted, such
  as merged, unless a blocking finding is open, a required output is missing or a run is still
  going.
- **`proposed`:** the track that a run proposed, with its reason when it gave one. A track sets
  which stages the work item goes through after the approval.
- **`look_at`:** a point to look at before the work is accepted. Each point is one entry, and
  the sensitive areas that the work touches are together one entry.
- **`changed_since`:** what changed since the member last looked at the work item's page.

For a `kind` that qory does not know, it shows the `text`.

`answers` `required` means at least one answer, and a question without an answer stays open.

The rights and the checks are those of the page. `seen` is a mark of the state that the member
saw, all but the notices `changed_since`: they can change while the decision stays the same. Of
a change request it covers only which one it is and whether it is open, accepted or closed: its
checks and its base change by themselves. When the state of `seen` changed, the refusal is
`changed`, nothing is done, and qory sends take again and shows the new state. Comments that
the member wrote on the page and did not send stay there. Enforce does not refuse decide, only
the next take.

The texts of `questions`, `notices`, `reason`, `findings` and `waiting_comments`, `mark`, the
filenames, `label` and `starts` of an act, and `on_page` are untrusted: show them as data.

## Hand back

The live run ends as released, not as cancelled, and the same stage waits for a machine
again. The exception: while the run on a machine that take cancelled is still stopping, the
stage waits for a person once that run has stopped, as after any cancel. When nobody has the
work item, the answer is `204` too.

## Secrets

The password, the emailed code and the enrolment code are secret. Neither qory nor Qory
Apiary writes any of them to a log or an error.

## What the first contact trusts

qory trusts the https certificate of the address that the member typed. The fingerprint of
Qory Apiary's server key comes over that connection, in `enrolment_code`. From the enrolment
on, qory checks each signed answer against it. qory uses https only, except for an address on
the same computer, and follows no redirect.

## Refusals of the log-in

Qory Apiary refuses the two log-in calls unsigned, in this order:

| Status | `error` | When |
|---|---|---|
| `404` | not defined here | this Qory Apiary has no log-in from the terminal: the answer for any address that it does not serve |
| `413` | `payload_too_large` | the body is over 8192 bytes |
| `415` | `unsupported_media_type` | the `Content-Type` is not `application/json` |
| `400` | `invalid_request` | the form of the body is wrong: a member is missing, empty, too long, of another type, or in another form than its schema has, `password` comes with `code`, or an object repeats a member |
| `409` | `no_mail` | only `POST /v1/login/code`: Qory Apiary has no mail set up, whatever the address |
| `429` | `rate_limited` | too many tries, counted alike for every address; `Retry-After` has the seconds to wait |
| `401` | `unauthorized` | only `POST /v1/login`: a text that is no address, no account, a wrong password, a wrong, used or expired code, or an account that is not in use, with one answer for all |
| `503` | `unavailable` | Qory Apiary failed on its side |

## Refusals of the signed calls

When this Qory Apiary has no log-in from the terminal, `GET /v1/member`, signed or not, gets the
`404` of the two log-in calls: the answer for any address that it does not serve.

The signed calls are refused as every signed request is. A member key that Qory Apiary does not
accept gets an unsigned `401` `unauthorized`, and so does a member key that no log-in from the
terminal made. Then:

| Status | `error` | Other members | When |
|---|---|---|---|
| `400` | `invalid_request` | | only decide, beside the causes of every signed request: the act needs an answer or a comment that is missing, or takes both as `optional` and has neither, or `comment` is over 2000 characters for an act that answers a question about something that a run changed |
| `404` | `not_found` | | the work item or the ticket does not exist, the member does not reach it, or Qory Apiary does not list the ticket; for a file, also when the work item has no such version or the version no such file |
| `403` | `forbidden` | | take and decide: the member may not start the stage; only take: `cancel_run` names the run on a machine and the member may not cancel it |
| `409` | `several_workspaces` | `workspaces` | only take: several workspaces that the member reaches fit, after `address` |
| `409` | `several_tickets` | `tickets` | only take: the key fits several tickets that the member reaches, after `address` |
| `409` | `cannot_take_in` | `reason` | only take: the ticket cannot be taken in, such as a closed ticket |
| `409` | `work_item_closed` | | take and decide: the work item is closed, finished or undone |
| `409` | `enforced` | `scope`, `target` | only take: the workspace is set to Enforce, or only the target of the run is, and then `target` is its name |
| `409` | `work_item_taken` | `member`, `since` | take, decide and hand back: another member has the work item |
| `409` | `not_taken` | | only decide: nobody has the work item |
| `409` | `changed` | | only decide: the state is no longer the one of `seen`, or the act is not in `acts`: an approval, or one that the member may no longer do |
| `409` | `run_active` | `run_id`, `workspace` | only take: a run of this work item is on a machine |
| `503` | `unavailable` | | take, the file call, decide and hand back: Qory Apiary cannot read what it stores |

Take checks what the member reaches (`404`), then the right to start the stage (`403`), then
whether a run is on a machine (`run_active`), and, only when `cancel_run` names that run, the
right to cancel it (`403`) in place of `run_active`.

## A lost answer

- **`POST /v1/login/code`, or `POST /v1/login` with a password:** send the request again. A
  code whose answer was lost cannot be used, and expires.
- **`POST /v1/login` with an emailed code:** the code counts as used. Ask for a new one.
- **The enrolment:** send the same code with the same key again at once. Qory Apiary answers
  it again for the 2 minutes that the code works. After that, the member logs in again.
- **Take, decide and hand back:** send the request again with a new `time`. The same request
  sent again gets `401`. When the first decide worked, the second one gets `changed`, or
  `work_item_closed` when the act closed the work item. qory sends take again in both cases.

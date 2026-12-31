# Application contract, v1

The calls with which an application connected to Qory Apiary, such as a shop, has work done in
Qory: it starts work items, follows them, answers at its gate, and reads the result. The files
in this directory are the schemas and the fixtures that a writer and a reader are tested
against.

Every path but the last starts with `/v1/application`, and every call but the last is signed.

| Call | Request | Answer |
|---|---|---|
| `GET /processes`: what the application may start | no body | `200`, `processes.schema.json` |
| `POST /work-items`: start a work item | `start.schema.json` | `201` or `200`, `start-answer.schema.json` |
| `GET /work-items/changes?after=<cursor>`: what changed | no body | `200`, `changes.schema.json` |
| `GET /work-items/<work_item_id>`: read a work item | no body | `200`, `work-item.schema.json` |
| `GET /work-items/<work_item_id>/artifacts/<version_id>/files/<filename>`: read a file of an output | no body | `200`, the bytes of the file |
| `POST /work-items/<work_item_id>/answer`: approve, or ask for changes | `answer.schema.json` | `204`, no body |
| `POST /work-items/<work_item_id>/close`: end a work item that is no longer needed | `close.schema.json` | `204`, no body |
| `GET /.well-known/qory-signing-keys`: read Qory's public keys | no body, unsigned | `200`, `signing-keys.schema.json` |

`refusal.schema.json` is the refusal of the signed calls. Version 1 changes only by adding
members and codes, so a reader ignores a member that a schema does not define.

A member of an organisation allows the application to start a process of a workspace, with a
highest number of starts a day. Each organisation, workspace and process is allowed separately,
and one key of the application serves all of them.

## Sign a request

Requests and answers are signed as those of the
[integration contract](../../integration/v1/definitions.schema.json) are, with
`X-Qory-Contract-Version: 1`. The Forager contract has the exact lines to sign, with examples:
[§The server](https://github.com/qoryai/forager/tree/v0.7.0/contracts/forager/v1#the-server),
"The request string" and "Signed answers". Three things differ for an application:

- **The key.** Make an Ed25519 key and keep the private half in the application's settings. All
  servers of the application can use the same one. Make another key for each Qory Apiary that
  the application is connected to. A person enters the public half in Qory Apiary, on the form
  of the connected application, as a JSON Web Key:

  ```json
  {"kty": "OKP", "crv": "Ed25519", "x": "ebVWLo_mVPlAeLES6KmLp5AfhTrmlb7X4OORC60ElmQ"}
  ```

  `X-Qory-Access-Key-Id` is the key's fingerprint: the first 16 bytes of the SHA-256 of the 32
  bytes of the public key, in base64url without padding, 22 characters. For the key in the
  example it is `ZbYGc9btiEvwHCwiLYKtoA`.
- **The instance id.** `X-Qory-Instance-Id` is an id for the running server, one for each: 1 to
  64 letters, digits, dots, underscores and hyphens, starting with a letter or a digit.
- **Qory's keys.** They are at `GET /.well-known/qory-signing-keys`, which returns `404` while no
  application is connected. When none of the keys that you have fits a signed answer, read them
  again, at most once a minute. A `401` is never signed, so it is no reason to read them.

Use an answer, also the bytes of a file, only after its signature fits a key of Qory. An
answer without a fitting signature changes nothing in the application, whatever its status:
send the request again later.

## An example

A shop wants a product text for a blue mug.

1. The shop reads `GET /v1/application/processes`. An entry has the ids to send, the JSON Schema
   of the input, and how many starts are left:

   ```json
   {
     "organisation": {"id": "0192f0c1-7d4e-7a2b-8c3d-4e5f6a7b8c9d", "name": "Example Org"},
     "workspace": {"id": "ws_0123456789abcdef", "name": "Product texts"},
     "process": {"id": "pr_6t2m9k4v0q", "name": "Write a product text"},
     "input": {"type": "product-facts", "title": "Product facts", "json_schema": {"type": "object"}},
     "limit": {"per_day": 20, "left": 13, "resets_at": "2026-12-02T00:00:00Z"}
   }
   ```

2. A person presses a button in the shop, and the shop sends `POST /v1/application/work-items`:

   ```json
   {
     "version": 1,
     "time": "2026-12-01T10:00:00Z",
     "workspace": "ws_0123456789abcdef",
     "process": "pr_6t2m9k4v0q",
     "reference": "blue-mug-text-1",
     "title": "Product text for the blue mug",
     "url": "https://shop.example.com/products/blue-mug",
     "input": {"name": "Blue mug", "language": "en", "facts": ["Holds 300 ml", "Dishwasher safe"]},
     "person": "0193a7d2-5b1c-7e4f-9a80-1b2c3d4e5f60"
   }
   ```

   The answer is `201` with the id, the number and the page of the work item.
3. The shop reads `GET /v1/application/work-items/changes?after=<cursor>` in a loop, with
   `cursor` of the answer before. After some minutes there is this entry:

   ```json
   {
     "organisation": "0192f0c1-7d4e-7a2b-8c3d-4e5f6a7b8c9d",
     "work_item_id": "wi_8Kx2mQ4vT9",
     "reference": "blue-mug-text-1",
     "state": "waiting",
     "at": "2026-12-01T10:07:40Z"
   }
   ```

4. The shop reads `GET /v1/application/work-items/wi_8Kx2mQ4vT9`. The answer has `seen` and the
   newest version of each output, here `av_7k2m9q4v1x8z3c5d` with the file `text.json`. The shop
   reads `/v1/application/work-items/wi_8Kx2mQ4vT9/artifacts/av_7k2m9q4v1x8z3c5d/files/text.json`
   and shows the text to a person.
5. The person asks for a change, and the shop sends the answer:

   ```json
   {
     "version": 1,
     "time": "2026-12-01T10:20:00Z",
     "seen": "s1.90b1c7e2fa",
     "person": "0193a7d2-5b1c-7e4f-9a80-1b2c3d4e5f60",
     "decision": "request_changes",
     "comment": "Say that it is dishwasher safe."
   }
   ```

6. The state is `working`, then `waiting` again, with a new version and a new `seen`. The person
   approves, and the shop sends `"decision": "approve"` with the new `seen`.
7. The state is `done`. The shop reads the work item and the file again, and has the text.

## Start

- **`reference`** is the application's name for the task, unique among all its work items. A start
  with a reference used before starts nothing: the answer is `200` with the work item that
  exists. Qory Apiary looks the reference up before it checks anything in the table under
  [Refusals](#refusals), and does not read the rest of the request.
- **`input`** is one JSON object. It has no files: send the address of a picture.
- **`person`** is `sub` of the person's sign-in with Qory. A start without it is refused with
  `person_unknown`.
- **The limit** counts the starts of a day in UTC. When none is left, the start is refused, and
  nothing waits in Qory.

A `POST` has the `Content-Type` `application/json`. `time` is UTC in whole seconds, at most 300
seconds from Qory's clock. `url` is an `https` address of at most 2048 characters.

## Follow the work

| `state` | Meaning |
|---|---|
| `working` | the work goes on in Qory |
| `waiting` | the work item waits at the application's gate: send an answer |
| `stopped` | a problem that a member solves in Qory Apiary |
| `done` | the process ended: the outputs are the result |
| `closed` | the work item was closed before its process ended |

A reader accepts another state too.

One feed has the entries of all organisations. The newest entry of a work item has its state.
Without `after`, the feed starts with its first entry. It keeps every entry, so a cursor stays
valid. Qory Apiary holds the request up to 25 seconds while there is nothing after the cursor.
It holds at most two requests of a key at once and answers a further one at once with no
entries, so let one server of the application read the feed.

## Answer

- **`seen`** is a mark of what the gate shows. Send it back unchanged. When the state is another
  one by then, the refusal is `changed`, and nothing is done: read the work item again.
- **`decision`** is `approve`, or `request_changes` with a `comment`. The comment starts the
  stage again.
- **`edits`** are for a person who changed the text before approving: for each changed output, its
  `name` and its whole new `content`. Each becomes the newest version of the output, and that
  version is approved. Only an output of one file, whose content is text or JSON, can be edited.
- **`person`** must be an active member of the organisation who can open the workspace. The
  right to answer comes from the application's permission, so check in the application who may
  decide.

A member can take back the permission to start a process. The work items that exist stay
readable, and the application can still approve them, with `edits` too, and close them. Refused
are a start (`not_found`) and `request_changes` (`forbidden`), because each starts a new run.

## A lost answer

Send the request again. The same request sent twice gets `401`, so give a `POST` a new `time`,
and each `GET` of a server a later `X-Qory-Timestamp`, in whole seconds, than the `GET` before.

- **Start:** send the same `reference`, as [Start](#start) describes.
- **Answer:** send the same `seen`, `person` and `decision`. When the first request worked, the
  second gets `204`, whatever the state is by then. Qory Apiary recognises it before it checks
  anything in the table under [Refusals](#refusals), and does not read `comment` and `edits`
  again.
- **Close:** `work_item_closed` means that the work item is closed or done, so there is nothing
  left to do.

## Sizes

| What | At most |
|---|---|
| the request of a start or an answer | 4 MiB (4194304 bytes) |
| `input`, and each `content` of `edits` | 1 MiB (1048576 bytes) |
| inside `input` | 10,000 entries in a list, 65,536 values in all, 65,536 bytes in a text, 32 levels |
| `title` | 1024 characters |
| `reference` | 200 characters |
| `comment` | 4000 characters |

## Refusals

A call is refused as every signed request is, as
[`refusal.schema.json`](../../integration/v1/refusal.schema.json) of the integration contract
lists: `400`, `401`, `413`, `415` and `429`. An `after` that is no cursor of the feed gets `400`
`invalid_request`. Then, in this order:

| Status | `error` | Other members | When |
|---|---|---|---|
| `404` | `not_found` | | the workspace, the process or the work item does not exist, or the application may not start the process: one answer for all. For a file, also when the work item has no such version or the version no such file |
| `400` | `input_invalid` | `at`, when there is a place | `input` breaks the JSON Schema of the process, or is over a limit under [Sizes](#sizes) |
| `400` | `edit_invalid` | `output`; `at`, when there is a place | an edit is for an output that cannot be edited, or its content breaks the schema of the output or is over 1 MiB |
| `403` | `person_unknown` | | a start has no `person`, or the person is no active member of the organisation or cannot open the workspace |
| `403` | `forbidden` | | `request_changes` after a member took back the permission |
| `409` | `limit_reached` | `resets_at` | no start of the day is left |
| `409` | `work_item_closed` | | answer and close: the work item is done or closed |
| `409` | `changed` | | answer: the state is no longer the one of `seen`, or the work item does not wait for the application |
| `503` | `unavailable` | | Qory Apiary could not read or store something: send the request again later |

`at` is a JSON Pointer ([RFC 6901](https://www.rfc-editor.org/rfc/rfc6901)) into `input` or
into `content` of the edit, such as `/pictures/0`. It is the first place that breaks the schema,
cut at 256 bytes. It is absent when there is no place, such as for a size.

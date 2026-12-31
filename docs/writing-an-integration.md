# Writing an integration

An integration is a program that connects Qory to one outside system. This page is what
you need to write one. The rules themselves are in the integration contract,
[contracts/integration/v1](../contracts/integration/v1/README.md). To start, create a
repository from the [integration template](https://github.com/qoryai/integration-template).

## What an integration is

- Each integration connects one system, and plays the roles that system needs.
- A role is a contract. The part of Qory that calls the program writes it. The program
  speaks it as written.
- So an integration can be written in any language, and live in any repository. Each
  integration is kept in a separate repository and released separately.
- The domains an integration works with are data of its description.

## Roles

| Role                | In a description      | Called by                                          |
| ------------------- | --------------------- | -------------------------------------------------- |
| credential adapter  | `credential`          | the gateway, outside the wall, per run             |
| source adapter      | `source`              | Qory Apiary; the adapter runs as a server          |
| application adapter | `application_adapter` | Qory Apiary; the adapter runs as a server          |
| model provider      | `model_provider`      | nothing; the description is built into Qory Apiary |

What each role does:

- **[credential adapter](../contracts/integration/v1/README.md#credential)**: mints an access
  token for what a run requests. It lists the hosts and paths the access token is used on.
  The gateway keeps the access token outside the session.
  Its contract is Forager's
  [§Credentials](https://github.com/qoryai/forager/tree/v0.7.0/contracts/forager/v1#credentials):
  one JSON document on standard output.
- **[source adapter](../contracts/integration/v1/README.md#source)**: connects a source of
  work, such as a tracker, to Qory Apiary.
- **[application adapter](../contracts/integration/v1/README.md#application-adapter)**: reads
  an external system for an application connected to Qory, with keys that a person enters.
- **[model provider](../contracts/integration/v1/README.md#model-provider)**: lists a
  provider's model APIs and models. It has no program: the description is a file in
  [`descriptions/`](../descriptions) of this repository, which is built into Qory Apiary.

The integration contract defines these four roles. A reader expands the roles it knows, and
leaves the others as they are.

## The contract in short

- `<program> describe` prints the integration's description: one JSON document. It
  contains:
  - the integration's name,
  - the domains it works with,
  - its settings, as a JSON Schema,
  - the roles it plays,
  - the hosts that its runs need to reach, `egress_hosts`.
- Every role that a reader starts is started the same way:

  ```sh
  # <json>: the settings, one word of the command line
  <program> <role> --settings <json> -- [the role's arguments]
  ```

- For the credential role, that command line is exactly the adapter of a gateway
  definition.
- Every integration speaks the contract, Qory's and yours alike.

The roles the gateway calls follow
[Forager's contracts](https://github.com/qoryai/forager/tree/v0.7.0/contracts/forager/v1):
§Credentials.

### Hosts

- `egress_hosts` lists every host that runs of the integration need to reach, each one
  exactly. Qory Apiary allows these hosts for the runs that use the integration, also where
  a deny rule covers them.
- List each of the credential role's `hosts` there again. If one is missing,
  `conformance.Description` fails, and the error contains the host to add:

  ```json
  "roles": {"credential": {"argument": "[A-Z]+", "hosts": ["tracker.acme.example"]}},
  "egress_hosts": ["tracker.acme.example"]
  ```

- If a host is known only from a setting, such as the URL in the setting `url`, add the entry
  `{"setting": "url"}`. The setting is of type `string` and is not marked `writeOnly`.
- Leave `egress_hosts` out only when no role needs an entry.
  [§Describe](../contracts/integration/v1/README.md#describe) lists the roles that need one.

### Secrets

- The settings go on a command line. The machine's other processes can see it. So a
  secret is refused there.
- The description marks a secret `writeOnly`. The mark is on a property of the settings
  themselves, never on one nested in another.
- A secret reaches the program as a file whose path the settings define: `<name>_file`.
  For example, `private_key_file` for the secret `private_key`. Only the program's user
  may read that file.
- A program refuses a `writeOnly` value on its command line. It reports which setting,
  never the value.

The contract has the rest, in [§Describe](../contracts/integration/v1/README.md#describe)
and [§Settings](../contracts/integration/v1/README.md#settings).

## Names

- A program Qory publishes is `qory-<name>`, in the repository `qoryai/qory-<name>`, built
  from its `cmd/qory-<name>/`.
- A program kept elsewhere takes a name without `qory` in it, such as `acme-tracker`
  ([TRADEMARKS.md](../TRADEMARKS.md)).
- A Go integration's package is at its repository's root, named after its system.

## Layout

Each integration is one repository. It contains:

- its README,
- its program, under `cmd/<program>/`,
- its description,
- its tests,
- its CI and release workflows, which call the shared ones in this repository.

The [integration template](https://github.com/qoryai/integration-template) has this
layout.

## Test it

The Go package `github.com/qoryai/integrations/conformance` checks what a program prints and
the description of a model provider:

- `conformance.Description`: what `describe` printed, against the contract's schema and
  the secret rule.
- `conformance.DataDescription`: the description of a model provider, a file of data that no
  program prints.
- `conformance.Credential`: a credential role's answer, against the gateway's schema;
  it also refuses an `apply` entry of the scheme `header` whose `header` is one it
  reserves, as `conformance/headers.json` lists them.
- `conformance.Failure`: how a failed command ended.

## Release it

Follow the [release rule](../README.md#release-rule), so your integration installs the
way any other does. A Go integration on GitHub calls
[`release.yml`](../.github/workflows/release.yml) on its tags.

## Declaring it

A machine's `forager.yaml` declares each integration under `gateway.integrations`, by
name:

- its settings,
- for a program kept elsewhere, `program:`: the program's path, or a name on the `PATH`.

`qory` then:

1. runs the program's `describe`,
2. checks the settings against the description,
3. turns each role it knows into the gateway's definition.

The credential role becomes a credential of the same name. A run's policy selects it:
`{name: github, argument: acme/shop}`.

- [qory-github's README](https://github.com/qoryai/qory-github#4-declare-the-integration)
  shows a declaration, and the policy that selects its credential.
- The integration contract shows
  [how a reader expands one](../contracts/integration/v1/README.md#declaring-an-integration)
  into the gateway's definition, including an integration Qory does not publish.

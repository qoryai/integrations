# Qory Integrations

This repository is part of [Qory](https://github.com/qoryai/qory). The Qory README lists every part and how to install Qory.

An integration is a program that connects Qory to an outside system, for example GitHub.
Each integration is kept in a separate repository. This repository contains what they
share: the contract they implement, a Go module for testing against it, and reusable CI
and release workflows.

| Path | What it is |
|---|---|
| [`contracts/integration/v1/`](contracts/integration/v1/README.md) | The integration contract: the `describe` command, how settings and secrets are passed, exit status |
| [`contracts/run/v1/`](contracts/run/v1/README.md) | The run contract: the run documents, the next-session exchange, the run's end; the rule for a member a reader does not define |
| [`contracts/member/v1/`](contracts/member/v1/README.md) | The member contract: the calls that qory makes when a member logs in from the terminal, takes a work item, answers or comments on it and hands it back |
| [`contracts/application/v1/`](contracts/application/v1/README.md) | The application contract: the calls with which an application connected to Qory Apiary starts work items, follows them, answers at its gate and reads the result |
| `contracts/` | Go package: embeds the contract and compiles its schema |
| `conformance/` | Go package: checks a program's output against the contracts, for use in tests |
| [`.github/workflows/go.yml`](.github/workflows/go.yml) | Reusable CI: gofmt, vet, test, build, doc comments |
| [`.github/workflows/release.yml`](.github/workflows/release.yml) | Reusable release: builds and publishes the program |

## Integrations

| Integration | Program | Roles | Repository |
|---|---|---|---|
| GitHub | `qory-github` | credential, source | [qoryai/qory-github](https://github.com/qoryai/qory-github) |

To list your integration, open a pull request that adds a row.

## Use an integration

1. Install the program, on its `PATH`, on the machine where the gateway runs: the machine
   that runs `qory run`, if `qory run` starts the gateway itself, or the machine that runs
   `qory gateway`, if the runs go through a separate gateway.
2. Declare it in `~/.config/qory/forager.yaml` on that machine. A machine whose runs go
   through a separate gateway declares none; the gateway's machine holds them:

   ```yaml
   gateway:
     integrations:
       github:                            # the key; the program defaults to qory-<key>
         settings: {"app_id": 123456, "private_key_file": "/home/dev/.config/qory/github-app.pem"}
       tracker:
         program: /opt/acme/bin/acme-tracker   # required when the program is not qory-<key>
         settings: {"project": "web"}
   ```

3. Select it in a run's policy by its key:

   ```yaml
   credentials:
     - {name: github, argument: acme/shop}
   ```

## How qory uses an integration

The only role that `qory` uses is `credential`. For it:

1. You declare the integration in `forager.yaml`.
2. The command that starts the gateway, `qory run` or `qory gateway`, runs
   `<program> describe` and checks your settings against it.
3. `qory` turns the declaration into a credential for
   [Forager](https://github.com/qoryai/forager)'s gateway.
4. Before the agent starts, the gateway runs `<program> credential` outside the agent's
   container. The program prints an access token.
5. The agent starts. It gets a placeholder, never the access token.
6. Five minutes before the access token expires, the gateway runs the program again.

In the agent's container:

- The variables the integration lists are set to a placeholder,
  `qory-sets-the-credential-outside-the-enclosure`. Tools that read them start and send
  the placeholder.
- The gateway's proxy replaces it with the access token on each request to the
  integration's hosts and paths.
- Under `enforce`, a request to another path on those hosts fails.

This applies when the agent runs in a container, behind Forager's wall. Without one, a
program that ignores the proxy is bound by nothing.

## Write an integration

1. On GitHub, create a repository from
   [qoryai/integration-template](https://github.com/qoryai/integration-template)
   (*Use this template*).
2. Follow its README: rename, implement, test, release.
3. Add a row to the table above.

An integration whose role a reader starts is started in two ways:

```sh
<program> describe                                  # its settings and roles, as JSON
<program> <role> --settings <json> -- [arguments]   # play a role, with those settings
```

The rules: the [contract](contracts/integration/v1/README.md). The guide:
[docs/writing-an-integration.md](docs/writing-an-integration.md).

Name your program without `qory` in it, for example `acme-tracker`. The `qory-` prefix
is reserved for programs Qory publishes ([TRADEMARKS.md](TRADEMARKS.md)).

## Roles

| Role | Called by | Contract |
|---|---|---|
| `credential` | the gateway, per run | [integration contract](contracts/integration/v1/README.md#credential) and Forager [§Credentials](https://github.com/qoryai/forager/tree/v0.7.0/contracts/forager/v1#credentials) |
| `source` | Qory Apiary; the adapter runs as a server | [integration contract](contracts/integration/v1/README.md#source) |
| `application_adapter` | Qory Apiary; the adapter runs as a server | [integration contract](contracts/integration/v1/README.md#application-adapter) |
| `model_provider` | nothing; the description is built into Qory Apiary | [integration contract](contracts/integration/v1/README.md#model-provider) |

## Test against the contract

```go
import "github.com/qoryai/integrations/conformance"

conformance.Description(stdout)            // output of `<program> describe`
conformance.Credential(stdout)             // output of `<program> credential ...`
conformance.Failure(code, stdout, stderr)  // a command that failed
```

Each returns an error that shows which rule the output breaks.

## Release rule

Every integration publishes releases the same way, so any of them installs by one rule.
For version X.Y.Z, tag `vX.Y.Z` and put these files in one release location, each at
`<base>/<file>`, where `<base>` is the address the release location serves its files
from:

- `<program>_X.Y.Z_<os>_<arch>.tar.gz` for `linux` and `darwin`, `amd64` and `arm64`,
  with the program at the archive's root.
- `description.json`, what `<program> describe` prints.
- `checksums.txt`, with the SHA-256 of each archive and of `description.json`.

`<program> describe` reports `"program_version": "X.Y.Z"`.

A release location is a GitHub release, a GitLab release, a Forgejo release or a plain
https directory. Qory Apiary installs from a plain https directory only where the
instance admin allows https sources.

`release.yml` publishes a GitHub release by this rule for a Go integration.

## Use the workflows

`.github/workflows/ci.yml` of an integration:

```yaml
on:
  push:
    branches: [main]
  pull_request:
jobs:
  go:
    uses: qoryai/integrations/.github/workflows/go.yml@v0.3.0
```

`.github/workflows/release.yml`:

```yaml
on:
  push:
    tags: ["v*"]
jobs:
  release:
    permissions:
      contents: write
    uses: qoryai/integrations/.github/workflows/release.yml@v0.3.0
    with:
      program: acme-tracker     # built from ./cmd/acme-tracker
```

The release fails unless `CHANGELOG.md` has a section `## [X.Y.Z] - YYYY-MM-DD`; that
section becomes the release notes. It also fails unless `<program> describe` prints a
description that `conformance.Description` accepts, checked with the version of this
module the integration's `go.mod` requires.

## Development

```sh
mise install        # Go 1.27.5
go test ./...
```

[CONTRIBUTING.md](CONTRIBUTING.md) has the full checks and the release process.

## Licence

Apache License 2.0; see [LICENSE](LICENSE) and [NOTICE](NOTICE). *Qory* is a trademark of
8wonders GmbH.

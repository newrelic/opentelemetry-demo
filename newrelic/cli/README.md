# New Relic OpenTelemetry Demo CLI

This CLI deploys the OpenTelemetry Astronomy Shop demo with New Relic, to
Kubernetes (Helm) or Docker Compose.

> [!NOTE]
> The CLI is being rebuilt in a series of pull requests. Browser monitoring,
> alerts and SLOs, New Relic sub-accounts and validation will be added back in
> the next ones. Until then, use the [scripts](../scripts) for them.

The CLI runs on a clone of this repository. It uses the Helm values and compose
files in `newrelic/` as they are, so to customise a deployment you edit those
files and re-run the CLI.

## Working directory

The CLI's working directory must be the `newrelic/` directory of the clone. All
the paths it uses, and its saved configuration, are relative to it. By default
this is the current directory, so run the CLI from `newrelic/`, or pass
`--working-dir <clone>/newrelic` to run it from anywhere else. If the directory
isn't `newrelic/`, the CLI fails without doing anything.

## Prerequisites

| Target | Required tools |
| :--- | :--- |
| `k8s` | `kubectl`, `helm`, and access to a cluster |
| `docker` | `docker` with Compose v2 |

Building the CLI needs [Go](https://go.dev/dl/).

## Build

Until the CLI is released as a binary, build it from source. From
`newrelic/cli`, put the binary in the parent `newrelic/` directory, so it runs
with the right working directory:

```bash
go build -o ../nr-otel-cli .
cd ..
./nr-otel-cli --help
```

To run it without building, from `newrelic/cli`, pass the parent directory as
the working directory:

```bash
go run . <action> <target> --working-dir ..
```

## Usage

```bash
./nr-otel-cli <action> <target> [flags]
```

| Action | Targets |
| :--- | :--- |
| `install` | `k8s`, `docker` |
| `uninstall` | `k8s`, `docker` |

Run `./nr-otel-cli` with no arguments in a terminal for an interactive menu.
Run `./nr-otel-cli <action> <target> --help` for the flags of each command.

`install` is idempotent, so you can run it again on an existing deployment to
apply changes, for example after editing the Helm values. Helm only changes
what differs, and Docker Compose recreates the containers.

`uninstall` keeps going when a step fails, so it removes as much as it can, then
lists the steps that failed and exits with an error. Run it again once you've
fixed the cause.

Every command prints the `helm`, `kubectl` or `docker` commands it runs, with
secrets masked. Their own output is only shown when they fail; add `--verbose`
to see all of it. Add `--dry-run` to print the commands without running them.

### Examples

Deploy to Kubernetes without prompts, for example in automation:

```bash
./nr-otel-cli install k8s --license-key "$NEW_RELIC_LICENSE_KEY"
```

Deploy with Docker Compose to the EU region:

```bash
./nr-otel-cli install docker --license-key "$NEW_RELIC_LICENSE_KEY" --region EU
```

## Configuration

Each flag can also be set with the environment variable shown in its `--help`,
for example `--license-key` with `NEW_RELIC_LICENSE_KEY`. Values are taken from,
in order:

1. flags
2. environment variables
3. the saved configuration in `newrelic/.nr-otel-demo.env`

When a required value is still missing, the CLI prompts for it in a terminal,
and fails otherwise.

For Docker, the region selects the endpoint the collector sends data to, which
the CLI passes to Docker Compose as `NEW_RELIC_OTLP_ENDPOINT`.

After each command, the CLI saves the values it used to
`newrelic/.nr-otel-demo.env` (gitignored, readable only by you), so later
commands don't need them again.

### Common flags

| Flag | Environment variable | Description |
| :--- | :--- | :--- |
| `--region` | `NEW_RELIC_REGION` | `US` (default), `EU` or `JP` |
| `--license-key` | `NEW_RELIC_LICENSE_KEY` | License key the demo sends data with (`install`) |
| `--openshift` | `IS_OPENSHIFT_CLUSTER` | Install for OpenShift; auto-detected when not set (`install k8s`) |
| `--verbose` | | Show the full output of `helm`, `kubectl` and `docker` |
| `--dry-run` | | Print the commands without running them |
| `--working-dir` | | The clone's `newrelic/` directory; defaults to the current directory |

# New Relic OpenTelemetry Demo CLI

This CLI deploys the OpenTelemetry Astronomy Shop demo with New Relic, to
Kubernetes (Helm) or Docker Compose, optionally with Browser monitoring and
with alerts and SLOs created by Terraform. It can also create a New Relic
sub-account for the demo.

The CLI runs on a clone of this repository. It uses the Helm values, compose
files and Terraform modules in `newrelic/` as they are, so to customise a
deployment you edit those files and re-run the CLI. It finds the repository
from the current directory, or from `--repo-dir`.

## Prerequisites

| Target | Required tools |
| :--- | :--- |
| `k8s` | `kubectl`, `helm`, and access to a cluster |
| `docker` | `docker` with Compose v2 |
| `account`, or `--enable-browser` | `terraform`, `curl`, `jq` and `bash` (on Windows, use WSL) |
| `--with-resources` | `terraform` |

Building the CLI needs [Go](https://go.dev/dl/).

## Build

From `newrelic/cli`:

```bash
go build -o nr-otel-cli .
```

Or run it without building: `go run . <command>`.

## Usage

```bash
nr-otel-cli <action> <target> [flags]
```

| Action | Targets |
| :--- | :--- |
| `install` | `k8s`, `docker`, `account` |
| `upgrade` | `k8s`, `docker`, `account` |
| `uninstall` | `k8s`, `docker`, `account` |
| `validate` | `k8s`, `docker`, `newrelic` |

Run `nr-otel-cli` with no arguments in a terminal for an interactive menu. Run
`nr-otel-cli <action> <target> --help` for the flags of each command.

Every command prints the `helm`, `kubectl`, `terraform` or `docker` commands it
runs, with secrets masked. Add `--dry-run` to print them without running them.

### Examples

Deploy to Kubernetes with an existing license key:

```bash
nr-otel-cli install k8s --license-key "$NEW_RELIC_LICENSE_KEY"
```

Create a sub-account, deploy to it with Browser monitoring, and add alerts and
SLOs. The sub-account's ID and license key are saved for the later commands:

```bash
nr-otel-cli install account --api-key NRAK-... --parent-account-id 1234567 \
  --subaccount-name "OTel Demo" --admin-group-name "Admin"
nr-otel-cli install docker --enable-browser --with-resources
```

Check the deployment reports to New Relic, then remove it:

```bash
nr-otel-cli validate k8s --cleanup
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

After each successful command, the CLI saves the values it used to
`newrelic/.nr-otel-demo.env` (gitignored, readable only by you). This includes
the license key and account ID of a sub-account created with `install account`,
and the Browser application details. Because environment variables take
precedence over the saved configuration, unset `NEW_RELIC_LICENSE_KEY` and
`NEW_RELIC_ACCOUNT_ID` in your shell to use the sub-account's values.

### Common flags

| Flag | Environment variable | Description |
| :--- | :--- | :--- |
| `--region` | `NEW_RELIC_REGION` | `US` (default), `EU` or `JP` |
| `--license-key` | `NEW_RELIC_LICENSE_KEY` | License key the demo sends data with (`k8s`, `docker`) |
| `--api-key` | `NEW_RELIC_API_KEY` | User API key for Terraform and `validate` |
| `--account-id` | `NEW_RELIC_ACCOUNT_ID` | Account the demo reports to |
| `--enable-browser` | `NEW_RELIC_ENABLE_BROWSER` | Add Browser monitoring to the frontend (`k8s`, `docker`) |
| `--with-resources` | `NEW_RELIC_WITH_RESOURCES` | Create alerts and SLOs for the demo (`k8s`, `docker`) |
| `--openshift` | `IS_OPENSHIFT_CLUSTER` | Install for OpenShift; auto-detected when not set (`k8s`) |
| `--yes`, `-y` | | Apply Terraform changes without confirmation; required without a terminal |
| `--repo-dir` | | Path to the clone, when not running inside it |

### Terraform

Terraform shows its plan and asks for confirmation before changing anything,
unless you pass `--yes`.

The `account` target takes `--parent-account-id`, `--subaccount-name` and
`--admin-group-name`. To also create a read-only user, add
`--readonly-user-email` and `--readonly-user-name`. Optional variables have
their own flags, such as `--admin-role-name`, and any other `TF_VAR_*`
environment variable is passed to Terraform, for example
`TF_VAR_low_throughput_alert_enabled=true` for `--with-resources`. See the
module READMEs under [`../terraform`](../terraform) for all variables.

`uninstall account` first destroys the alerts, SLOs and Browser application,
if they have Terraform state, since those live in the sub-account.

### Browser monitoring, alerts and SLOs

With `--enable-browser`, the CLI creates the Browser application with the
`nr_browser` Terraform module the first time (this needs `--api-key` and
`--account-id`), then passes its details to the frontend as
`NEW_RELIC_BROWSER_*` environment variables.

With `--with-resources`, the CLI applies the `nr_resources` Terraform module
after deploying (this needs `--api-key` and `--account-id`). The SLOs look up
the demo's services in New Relic, so the CLI first waits for their data, using
the same checks as `validate`. This adds a few minutes to the first install.

The Kubernetes and Docker deployments share the Browser application, alerts and
SLOs, so uninstalling either leaves them in place. Add `--remove-browser` or
`--remove-resources` to `uninstall k8s` or `uninstall docker` to delete them
too.

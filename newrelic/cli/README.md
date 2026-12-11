# New Relic OpenTelemetry Demo CLI

This CLI deploys the OpenTelemetry Astronomy Shop demo with New Relic, to
Kubernetes (Helm) or Docker Compose, optionally with Browser monitoring and
with alerts and SLOs created by Terraform. It can also create a New Relic
sub-account for the demo.

The CLI runs on a clone of this repository. It uses the Helm values, compose
files and Terraform modules in `newrelic/` as they are, so to customise a
deployment you edit those files and re-run the CLI.

## Working directory

The CLI's working directory must be the `newrelic/` directory of the clone. All
the paths it uses, its saved configuration and the Terraform state are relative
to it. By default this is the current directory, so run the CLI from
`newrelic/`, or pass `--working-dir <clone>/newrelic` to run it from anywhere
else. If the directory isn't `newrelic/`, the CLI fails without doing
anything.

## Prerequisites

| Target | Required tools |
| :--- | :--- |
| `k8s` | `kubectl`, `helm`, and access to a cluster |
| `docker` | `docker` with Compose v2 |
| `account`, and Browser monitoring (on by default) | `terraform`, `curl`, `jq` and `bash` (on Windows, use WSL) |
| Alerts and SLOs (on by default) | `terraform` |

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
| `install` | `k8s`, `docker`, `account` |
| `uninstall` | `k8s`, `docker`, `account` |
| `validate` | `k8s`, `docker`, `newrelic` |

Run `./nr-otel-cli` with no arguments in a terminal for an interactive menu.
Run `./nr-otel-cli <action> <target> --help` for the flags of each command.

`install` is idempotent, so you can run it again on an existing deployment or
sub-account to apply changes, for example after editing the Helm values or
turning Browser monitoring off. Helm and Terraform only change what differs,
and Docker Compose recreates the containers.

`uninstall` keeps going when a step fails, so it removes as much as it can, then
lists the steps that failed and exits with an error. Run it again once you've
fixed the cause.

Every command prints the `helm`, `kubectl`, `terraform` or `docker` commands it
runs, with secrets masked. Their own output is only shown when they fail; add
`--verbose` to see all of it. Add `--dry-run` to print the commands without
running them.

### Examples

Deploy to Kubernetes with Browser monitoring, alerts and SLOs, without
prompts, for example in automation:

```bash
./nr-otel-cli install k8s --license-key "$NEW_RELIC_LICENSE_KEY" \
  --api-key "$NEW_RELIC_API_KEY" --account-id "$NEW_RELIC_ACCOUNT_ID" \
  --auto-approve-terraform
```

Deploy only the demo, with just a license key:

```bash
./nr-otel-cli install docker --license-key "$NEW_RELIC_LICENSE_KEY" \
  --enable-browser=false --with-resources=false
```

Create a sub-account and deploy to it. The sub-account's ID and license key are
saved for the later commands:

```bash
./nr-otel-cli install account --api-key NRAK-... --parent-account-id 1234567 \
  --subaccount-name "OTel Demo" --admin-group-name "Admin"
./nr-otel-cli install docker
```

Check the deployment reports to New Relic, then remove it:

```bash
./nr-otel-cli validate k8s --cleanup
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

After each command, the CLI saves the values it used to
`newrelic/.nr-otel-demo.env` (gitignored, readable only by you). This includes
the license key and account ID of a sub-account created with `install account`.
Because environment variables take
precedence over the saved configuration, unset `NEW_RELIC_LICENSE_KEY` and
`NEW_RELIC_ACCOUNT_ID` in your shell to use the sub-account's values.

### Common flags

| Flag | Environment variable | Description |
| :--- | :--- | :--- |
| `--region` | `NEW_RELIC_REGION` | `US` (default), `EU` or `JP` |
| `--license-key` | `NEW_RELIC_LICENSE_KEY` | License key the demo sends data with (`k8s`, `docker`) |
| `--api-key` | `NEW_RELIC_API_KEY` | User API key for Terraform and `validate` |
| `--account-id` | `NEW_RELIC_ACCOUNT_ID` | Account the demo reports to |
| `--enable-browser` | `NEW_RELIC_ENABLE_BROWSER` | Add Browser monitoring to the frontend; on by default (`k8s`, `docker`) |
| `--with-resources` | `NEW_RELIC_WITH_RESOURCES` | Create alerts and SLOs for the demo; on by default (`k8s`, `docker`) |
| `--openshift` | `IS_OPENSHIFT_CLUSTER` | Install for OpenShift; auto-detected when not set (`k8s`) |
| `--auto-approve-terraform` | | Apply Terraform changes without asking for approval; required without a terminal |
| `--verbose` | | Show the full output of `helm`, `kubectl`, `docker` and `terraform`, including Terraform's full plan |
| `--working-dir` | | The clone's `newrelic/` directory; defaults to the current directory |

### Terraform

Before changing anything, the CLI saves a Terraform plan, shows a summary of
it, and asks for approval, then applies exactly that plan. The summary counts
the resources to add and destroy by type, and lists each resource to update or
replace. Add `--verbose` to see Terraform's full plan and output instead, with
Terraform asking for approval itself.

Pass `--auto-approve-terraform` to apply without asking. Without a terminal,
the CLI fails before deploying anything if a Terraform change would need
approval.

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

`install` adds Browser monitoring, alerts and SLOs by default. Both need
`--api-key` and `--account-id`, unless you bring your own Browser application
(see below); without them, the CLI fails before deploying. The demo itself only needs a license key,
so add `--enable-browser=false --with-resources=false` to deploy without them.
In a terminal, the CLI always asks, with the flag, environment variable or your
last answer as the default. Without a terminal, it uses that value, or turns
them on if none is set.

For Browser monitoring, the frontend gets the Browser application's details
as `NEW_RELIC_BROWSER_*` environment variables. To use your own Browser
application, set all five of them before running the CLI:
`NEW_RELIC_BROWSER_LICENSE_KEY`, `NEW_RELIC_BROWSER_APPLICATION_ID`,
`NEW_RELIC_BROWSER_ACCOUNT_ID`, `NEW_RELIC_BROWSER_TRUST_KEY` and
`NEW_RELIC_BROWSER_AGENT_ID`. The CLI then uses them as they are, without
Terraform or an API key, and never deletes that application. Otherwise, it
creates a Browser application with the `nr_browser` Terraform module the first
time, and reads its details from the Terraform state on every run.

For alerts and SLOs, the CLI applies the `nr_resources` Terraform module after
deploying. The SLOs look up the demo's services in New Relic, so the CLI first
waits for their data, using the same checks as `validate`. This adds a few
minutes to the first install.

The Kubernetes and Docker deployments share the Browser application, alerts and
SLOs, so turning them off on a later `install` leaves them in place, and the CLI
says so. `uninstall k8s` and `uninstall docker` ask whether to delete them too,
defaulting to no, or to yes if you add `--remove-browser` or
`--remove-resources`. Without a terminal, they're kept unless you add those
flags.

The Browser application, alerts and SLOs belong to the account they were
created in. If you deploy to a different account, for example after
`install account`, the CLI fails instead of reusing or changing them. Remove
them from the first account with `--account-id`, or turn them off.

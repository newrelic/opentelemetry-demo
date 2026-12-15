# New Relic OpenTelemetry Demo CLI

This CLI deploys the OpenTelemetry Astronomy Shop demo with New Relic, to
Kubernetes (Helm) or Docker Compose. It can also create a New Relic sub-account
for the demo with Terraform.

> [!NOTE]
> The CLI is being rebuilt in a series of pull requests. Browser monitoring,
> alerts and SLOs, and validation will be added back in the next ones. Until
> then, use the [scripts](../scripts) for them.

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
| `account` | `terraform`, `curl` and `jq` |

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

### New Relic sub-account

`install account` creates a sub-account with the Terraform module in
[`terraform/nr_account`](../terraform/nr_account), grants an existing group
admin access to it, and creates a license key for it. The sub-account's ID and
license key are saved, so a following `install k8s` or `install docker` deploys
to it without prompting.

Terraform plans each change first. The CLI shows a summary of the plan and asks
for approval before applying it, or you can add `--verbose` to see Terraform's
full plan and approve it there. Without a terminal, the CLI refuses to continue
unless you pass `--auto-approve-terraform`, which approves the changes without
asking. `uninstall account` plans and asks in the same way, and does nothing
when there is no Terraform state for the sub-account. Deleting the sub-account
also deletes everything in it.

The CLI doesn't have a flag for each Terraform variable. Set them in the
standard Terraform ways, which are applied in this order, the last one winning:

1. `TF_VAR_<name>` environment variables, for example `TF_VAR_subaccount_name`
2. `terraform.tfvars` and `terraform.tfvars.json` in the module's directory
3. `*.auto.tfvars` and `*.auto.tfvars.json` in the module's directory, in
   alphabetical order
4. files passed with `--var-file`, in the order given

`.gitignore` already ignores the `.tfvars` files in `terraform/`, so they can
hold values you don't want to commit. `--var-file` takes a path relative to the
directory you run the CLI from, and can be repeated.

`--api-key` and `--region`, when set, are passed to Terraform as
`TF_VAR_newrelic_api_key` and `TF_VAR_newrelic_region`, replacing any value of
those environment variables. The `.tfvars` files and `--var-file` still
override them. The module's required variables are in
[`variables.tf`](../terraform/nr_account/variables.tf): `newrelic_api_key`,
`newrelic_parent_account_id`, `subaccount_name` and `admin_group_name`. The CLI
doesn't prompt for them, so Terraform fails and names the one that's missing.
`uninstall account` needs the same values as `install account`.

### Examples

Deploy to Kubernetes without prompts, for example in automation:

```bash
./nr-otel-cli install k8s --license-key "$NEW_RELIC_LICENSE_KEY"
```

Deploy with Docker Compose to the EU region:

```bash
./nr-otel-cli install docker --license-key "$NEW_RELIC_LICENSE_KEY" --region EU
```

Create a sub-account without prompts, then deploy to it:

```bash
cat > account.tfvars <<'EOF'
newrelic_parent_account_id = 1234567
subaccount_name            = "OTel Demo"
admin_group_name           = "Admins"
EOF
./nr-otel-cli install account --auto-approve-terraform \
  --api-key "$NEW_RELIC_API_KEY" --var-file account.tfvars
./nr-otel-cli install k8s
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
`newrelic/.nr-otel-demo.env` (gitignored, readable only by you), so later
commands don't need them again.

### Flags

A required flag that is missing is prompted for in a terminal, and fails the
command otherwise. Every flag with an environment variable can be set with it
instead.

#### Common flags

These flags apply to every command.

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--region` | `NEW_RELIC_REGION` | No | `US` | `US`, `EU` or `JP` |
| `--verbose` | | No | off | Show the full output of `helm`, `kubectl`, `docker` and `terraform` |
| `--dry-run` | | No | off | Print the commands without running them |
| `--auto-approve-terraform` | | Without a terminal, for `account` | off | Apply Terraform changes without asking |
| `--working-dir` | | No | the current directory | The clone's `newrelic/` directory |

#### `install k8s` and `install docker`

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--license-key` | `NEW_RELIC_LICENSE_KEY` | Yes | | License key the demo sends data with |
| `--openshift` | `IS_OPENSHIFT_CLUSTER` | No | auto-detected | Install for OpenShift (`k8s` only) |

`uninstall k8s` and `uninstall docker` have no flags of their own.

#### `install account` and `uninstall account`

Both commands take the same flags, as Terraform needs the variables to destroy
the sub-account too.

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--api-key` | `NEW_RELIC_API_KEY` | Yes, here or in Terraform's configuration | | User API key, starting with `NRAK-`; passed to Terraform as `newrelic_api_key` |
| `--var-file` | | No | | Terraform variables file, applied after `terraform.tfvars` and `*.auto.tfvars`; can be repeated |

Every other variable of the module is set with Terraform's own configuration,
as described above. The module's required variables have no default, and the
others use the default in
[`variables.tf`](../terraform/nr_account/variables.tf).

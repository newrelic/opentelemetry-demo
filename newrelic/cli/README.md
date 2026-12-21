# New Relic OpenTelemetry Demo CLI

This CLI deploys the OpenTelemetry Astronomy Shop demo with New Relic, to
Kubernetes (Helm) or Docker Compose. It can also create a New Relic sub-account
for the demo with Terraform.

> [!NOTE]
> The CLI is being rebuilt in a series of pull requests. Alerts and SLOs, and
> validation will be added back in the next ones. Until then, use the
> [scripts](../scripts) for them.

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
| `browser` | `terraform`, `curl` and `jq` |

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
what differs, Docker Compose recreates the containers, and Terraform is
idempotent by design.

`uninstall` keeps going when a step fails, so it removes as much as it can, then
lists the steps that failed and exits with an error. Run it again once you've
fixed the cause.

### Targets

#### `k8s`

`install k8s` deploys the demo to the cluster of your current `kubectl` context,
after checking that the cluster is reachable. It adds the Helm repositories,
creates the `opentelemetry-demo` namespace and a secret with the license key,
and installs two Helm releases: the New Relic Kubernetes OpenTelemetry
collector and the OpenTelemetry Demo. It uses the chart versions in
[`k8s/chart-versions.yaml`](../k8s/chart-versions.yaml) and the values in
[`k8s/helm`](../k8s/helm). The region selects the collector's New Relic
endpoint. It adds [Browser monitoring](#browser-monitoring) to the frontend
if you ask for it. `uninstall k8s` removes both releases and the
namespace.

#### `docker`

`install docker` starts the demo with Docker Compose, using
[`docker/docker-compose.yml`](../docker/docker-compose.yml) and the `.env` and
`.env.override` files at the top of the repository. It pulls the images
again on every run and recreates the containers. The license key and the region's OTLP
endpoint are passed to Compose as environment variables. It adds
[Browser monitoring](#browser-monitoring) to the frontend if you ask for it.
`uninstall docker` stops the containers and removes them, together with
their volumes.

#### `account`

`install account` creates a sub-account with the Terraform module in
[`terraform/nr_account`](../terraform/nr_account), grants an existing group
admin access to it, and creates a license key for it. The license key is saved
in `newrelic/.nr-otel-demo.env`, so a following `install k8s` or
`install docker` deploys to the sub-account without prompting.

`install account` runs Terraform twice (once to create the account, and another
to create the license key), so it may prompt twice for missing required properties.
See [`terraform/nr_account`](../terraform/nr_account) for more info.

New Relic can take 5-10 minutes to apply the admin access grant, and refuses to
create the license key until then. When that happens, the CLI waits a minute and
tries again, up to 10 times, without asking for approval again after the first
attempt. If it still fails, check that the user of the API key is in the admin
group, and that the group's role can create license keys. Running
`install account` again is safe.

`uninstall account` deletes the sub-account, which also deletes everything in it.

#### `browser`

`install browser` creates a New Relic Browser application with the Terraform
module [`terraform/nr_browser`](../terraform/nr_browser), with Session Replay
enabled. It needs `--api-key` and the ID of the account to create it in,
`--account-id`, which is the sub-account's when you created it with
`install account`. The name of the application, `web_app_name`, is `frontend`
by default. The CLI saves the application's details in
`newrelic/.nr-otel-demo.env`, so a following `install k8s` or `install docker`
with `--enable-browser` uses them without prompting. `uninstall browser`
deletes the application, and removes the saved details if they are its own.
`uninstall account` also removes them when the application is in the account it
deletes.

### Browser monitoring

`install k8s` and `install docker` can add New Relic Browser monitoring, with
Session Replay, to the frontend. It is off unless you ask for it: pass
`--enable-browser`, or answer yes when a terminal asks, where the default
answer is no. These two commands never use Terraform. They take the Browser
application's details from flags, environment variables or the saved
configuration, as with the license key. In a terminal, the CLI asks for those
that are missing, and saves them. Otherwise it fails and names the missing
ones:

| Flag | Environment variable |
| :--- | :--- |
| `--browser-license-key` | `NEW_RELIC_BROWSER_LICENSE_KEY` |
| `--browser-app-id` | `NEW_RELIC_BROWSER_APPLICATION_ID` |
| `--browser-account-id` | `NEW_RELIC_BROWSER_ACCOUNT_ID` |
| `--browser-trust-key` | `NEW_RELIC_BROWSER_TRUST_KEY` |
| `--browser-agent-id` | `NEW_RELIC_BROWSER_AGENT_ID` |

They are those of your own Browser application, or of the one `install browser`
creates and saves. An application of your own needs Session Replay enabled
already, as only the Terraform module enables it.

A script in the frontend injects the Browser agent into its pages. It reads the
application's details from environment variables, and it is the same one for
both installs: [`browser/monkey-patch.js`](../browser/monkey-patch.js).
For Docker,
[`docker/docker-compose-browser.yaml`](../docker/docker-compose-browser.yaml)
mounts it and passes the variables on. For Kubernetes, the CLI passes
[`k8s/helm/nr-browser-agent.yaml`](../k8s/helm/nr-browser-agent.yaml) to Helm,
adds the script to its ConfigMap with `--set-file`, and sets the variables with
`--set-string`. To do the same without the CLI, export the five variables
as for Docker, then add these to the `helm upgrade` of the demo:

```shell
-f k8s/helm/nr-browser-agent.yaml \
--set-file 'components.frontend.mountedConfigMaps[0].data.monkey-patch\.js=browser/monkey-patch.js' \
--set-string "components.frontend.envOverrides[0].value=$NEW_RELIC_BROWSER_LICENSE_KEY" \
--set-string "components.frontend.envOverrides[1].value=$NEW_RELIC_BROWSER_APPLICATION_ID" \
--set-string "components.frontend.envOverrides[2].value=$NEW_RELIC_BROWSER_ACCOUNT_ID" \
--set-string "components.frontend.envOverrides[3].value=$NEW_RELIC_BROWSER_TRUST_KEY" \
--set-string "components.frontend.envOverrides[4].value=$NEW_RELIC_BROWSER_AGENT_ID"
```

The values are on the command line, so other users of the machine can see them
in the process list while Helm runs. The license key of a Browser application
is sent to every browser that loads the store, so it is not a secret in that
sense. Session Replay records 10% of the sessions, and all of those with
errors. The rates are in the script.

The Browser agent reports to `bam.nr-data.net`, New Relic's US endpoint, so
Browser monitoring only works with the US region for now, so leave it off for
EU or JP.

`uninstall k8s` and `uninstall docker` leave the Browser application in New
Relic. Use `uninstall browser` to delete one created with `install browser`.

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
./nr-otel-cli install account --tf-auto-approve \
  --api-key "$NEW_RELIC_API_KEY" --var-file account.tfvars
./nr-otel-cli install k8s
```

## Configuration

Each flag can also be set with the environment variable shown in its `--help`,
for example `--license-key` with `NEW_RELIC_LICENSE_KEY`. Values are taken from,
in order:

1. Command flags
2. Environment variables
3. The saved configuration in `newrelic/.nr-otel-demo.env`

When a required value is still missing, the CLI prompts for it in a terminal,
and fails otherwise.

After each command, the CLI saves the values it generated, such as the license
key and ID of a sub-account created by `install account`, and the values you
entered at a prompt, to `newrelic/.nr-otel-demo.env` (gitignored, readable only by
you), so later commands don't need them again. Values you pass as flags or
environment variables are not saved.

### Terraform

The CLI doesn't have a flag for each Terraform variable. Set them in the
standard Terraform ways. When a variable is set in several of them, the first
one in this order of preference wins:

1. Files passed with `--var-file` as a command flag; when the flag is repeated,
   later files win over earlier ones
2. `*.auto.tfvars` and `*.auto.tfvars.json` in the module's directory; files
   later in alphabetical order win over earlier ones
3. `terraform.tfvars` and `terraform.tfvars.json` in the module's directory
4. `TF_VAR_<name>` environment variables, for example `TF_VAR_subaccount_name`

`.gitignore` already ignores the `.tfvars` files in `newrelic/terraform/`, so
they can hold values you don't want to commit. `--var-file` takes a path
relative to the directory you run the CLI from, and can be repeated.

Terraform-based targets (`account` and `browser`) fail if `TF_VAR_newrelic_api_key` or
`TF_VAR_newrelic_region` are set to a value different from the CLI's API key or
region. The CLI takes these from `--api-key` and `--region`, from
`NEW_RELIC_API_KEY` and `NEW_RELIC_REGION`, or from the saved configuration, in
that order. The `browser` target also takes the account ID in the same way, from
`--account-id` and `NEW_RELIC_ACCOUNT_ID`, and checks it against
`TF_VAR_newrelic_account_id`. Unset one of them to continue. When only one side
has a value, Terraform gets that value, so the flags and the `NEW_RELIC_`
variables work as defaults for these Terraform variables.

In any case, the `.tfvars` files and `--var-file` override all of them. If you
use vars files, make sure the region in them is the one you deploy to, as
the license key only works in the region of its sub-account.

In a terminal, Terraform prompts for the required variables that no source
sets, and shows its plan and asks for approval before it applies or destroys
anything, unless you pass `--tf-auto-approve`.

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
| `--tf-auto-approve` | | Without a terminal, for `account` and `browser` | off | Apply Terraform changes without asking |
| `--working-dir` | | No | the current directory | The clone's `newrelic/` directory |

#### `install k8s` and `install docker`

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--license-key` | `NEW_RELIC_LICENSE_KEY` | Yes | | License key the demo sends data with |
| `--enable-browser` | `NEW_RELIC_ENABLE_BROWSER` | No | off, asked in a terminal | Add Browser monitoring to the frontend |
| `--browser-license-key` | `NEW_RELIC_BROWSER_LICENSE_KEY` | With `--enable-browser` | the one `install browser` saved | See [Browser monitoring](#browser-monitoring) |
| `--browser-app-id` | `NEW_RELIC_BROWSER_APPLICATION_ID` | With `--enable-browser` | the one `install browser` saved | |
| `--browser-account-id` | `NEW_RELIC_BROWSER_ACCOUNT_ID` | With `--enable-browser` | the one `install browser` saved | |
| `--browser-trust-key` | `NEW_RELIC_BROWSER_TRUST_KEY` | With `--enable-browser` | the one `install browser` saved | |
| `--browser-agent-id` | `NEW_RELIC_BROWSER_AGENT_ID` | With `--enable-browser` | the one `install browser` saved | |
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

#### `install browser` and `uninstall browser`

Both commands take the same flags, as Terraform needs the variables to destroy
the application too.

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--api-key` | `NEW_RELIC_API_KEY` | Yes, here or in Terraform's configuration | | User API key, starting with `NRAK-`; passed to Terraform as `newrelic_api_key` |
| `--account-id` | `NEW_RELIC_ACCOUNT_ID` | Yes, here or in Terraform's configuration | the sub-account of `install account` | Account to create the Browser application in; passed to Terraform as `newrelic_account_id` |
| `--var-file` | | No | | Terraform variables file, applied after `terraform.tfvars` and `*.auto.tfvars`; can be repeated |

# OpenTelemetry Astronomy Shop Demo with New Relic

![image](./images/newrelic+otel.png)

This repository contains a fork of the OpenTelemetry Astronomy Shop, a microservice-based distributed system intended to illustrate the implementation of OpenTelemetry in a near real-world environment.  It includes customizations for use with the New Relic platform.

## Table of Contents

- [Quick start](#quick-start)
- [Getting the CLI](#getting-the-cli)
- [Prerequisites](#prerequisites)
- [Usage](#usage)
- [Configuration](#configuration)
- [Installing without the CLI](#installing-without-the-cli)
- [Validating the install](#validating-the-install)
- [Accessing the FlagD UI](#accessing-the-flagd-ui)
- [Failure scenario messages](#failure-scenario-messages)
- [Known issues with Docker](#known-issues-with-docker)
- [Troubleshooting](#troubleshooting)
- [Development](#development)

## Quick start

You need a New Relic license key. If you don't have an account, you can get one for [free](https://newrelic.com/signup). With the [CLI](#getting-the-cli) in the `newrelic/` directory of a clone of this repository:

```bash
# Run the demo with Docker Compose
./nr-otel-demo install docker --license-key "$NEW_RELIC_LICENSE_KEY"

# Or deploy it to the cluster of your current kubectl context
./nr-otel-demo install k8s --license-key "$NEW_RELIC_LICENSE_KEY"
```

The license key is required. You can pass it with `--license-key`, or set the `NEW_RELIC_LICENSE_KEY` environment variable. In a terminal you can leave it out, and the CLI asks for it and saves it for the next commands. Without a terminal, for example in a script, it fails when the key is missing. The app can take 2 to 5 minutes to start and appear in New Relic. When you are done, run `./nr-otel-demo uninstall docker` or `./nr-otel-demo uninstall k8s`.

If you would rather not use the CLI, follow the [manual installation guide](./MANUAL_INSTALL.md).

## Getting the CLI

The CLI deploys the demo with New Relic to Kubernetes (Helm) or Docker Compose. It can also create a New Relic sub-account, a Browser application, and alerts and SLOs for the demo with Terraform, and check that the demo is reporting to New Relic.

The CLI runs on a clone of this repository. It uses the Helm values and compose files in `newrelic/` as they are, so to customise a deployment you edit those files and re-run the CLI. This means that **the CLI has to match the files it runs on**: use a release together with the checkout of the same version.

### Releases

Binaries are published as [GitHub releases](https://github.com/newrelic/opentelemetry-demo/releases), for Linux and macOS (`amd64` and `arm64`) and Windows (`amd64`), as `nr-otel-demo_<version>_<os>_<arch>.tar.gz` (`.zip` on Windows) with a `checksums.txt` file.

- **Tagged releases** are named `nr-otel-demo/vX.Y.Z`. To use one, check out the same tag of the repository: `git checkout nr-otel-demo/vX.Y.Z`.
- **The `edge` build**, `nr-otel-demo/edge`, is a rolling pre-release of the latest `main`, rebuilt on every change to the CLI. Use it if you work from a `main` checkout.

Put the binary in the `newrelic/` directory of your clone, or pass that directory with `--working-dir`. For example, with the [GitHub CLI](https://cli.github.com/):

```bash
cd newrelic
gh release download nr-otel-demo/edge --repo newrelic/opentelemetry-demo \
  --pattern 'nr-otel-demo_edge_darwin_arm64.tar.gz' --output - | tar -xz
./nr-otel-demo --help
```

### Build from source

You need [Go](https://go.dev/dl/). From `newrelic/cli`, put the binary in the parent `newrelic/` directory, so it runs with the right working directory:

```bash
go build -o ../nr-otel-demo .
cd ..
./nr-otel-demo --help
```

To run it without building, from `newrelic/cli`, pass the parent directory as the working directory:

```bash
go run . <action> <target> --working-dir ..
```

### Working directory

The CLI's working directory must be the `newrelic/` directory of the clone. All the paths it uses, and its saved configuration, are relative to it. By default this is the current directory, so run the CLI from `newrelic/`, or pass `--working-dir <clone>/newrelic` to run it from anywhere else. If the directory isn't `newrelic/`, the CLI fails without doing anything.

A released binary also checks that the clone is at the commit it was built from, so it never runs with mismatched Terraform modules or chart versions. Check out the release tag, for example `nr-otel-demo/v0.1.0`, or bypass the check with `--skip-version-check` or `NR_OTEL_DEMO_SKIP_VERSION_CHECK=1`. A clone without `.git` only prints a warning. `nr-otel-demo --version` shows the release and commit.

## Prerequisites

You need a New Relic license key from your New Relic account.

| Command | Required tools |
| :--- | :--- |
| `k8s` | `kubectl`, `helm`, and access to a cluster |
| `docker` | `docker` with Compose v2 |
| `account` | `terraform`, `curl` and `jq` |
| `browser` | `terraform`, `curl` and `jq` |
| `resources` | `terraform` |

The Terraform commands are optional: the demo runs with a license key you already have. They also need a New Relic User API key, and [Terraform](https://www.terraform.io/downloads) 1.9 or later.

### Kubernetes requirements

> **NOTE**: If you are installing into an **OpenShift** cluster, please [complete steps 1 - 5 in the OpenTelemetry Demo helm chart README](https://github.com/open-telemetry/opentelemetry-helm-charts/tree/main/charts/opentelemetry-demo#openshift) prior to installation.

For our testing, we used a [Minikube](https://minikube.sigs.k8s.io/docs/start/) cluster with 4 CPUs and 8GB Memory.  The official demo docs state:

- Kubernetes 1.24+
- 6 GB of free RAM for the application
- Helm 3.14+ (for Helm installation method only)

For more details, see the Kubernetes Deployment docs [here](https://opentelemetry.io/docs/demo/kubernetes-deployment/).

### Docker requirements

For our testing, we used [Docker Desktop](https://www.docker.com/products/docker-desktop/).  The official demo docs state:

- Docker
- [Docker Compose](https://docs.docker.com/compose/install/) v2.0.0+
- Make (option)
- 6 GB of RAM for the application

For more details, see the Docker Deployment docs [here](https://opentelemetry.io/docs/demo/docker-deployment/).

## Usage

```bash
./nr-otel-demo <action> <target> [flags]
```

| Action | Targets |
| :--- | :--- |
| `install` | `account`, `browser`, `docker`, `k8s`, `resources` |
| `uninstall` | `account`, `browser`, `docker`, `k8s`, `resources` |
| `validate` | `docker`, `k8s`, `newrelic` |

Run `./nr-otel-demo` with no arguments in a terminal for an interactive menu.
Run `./nr-otel-demo <action> <target> --help` for the flags of each command.

`install` is idempotent, so you can run it again on an existing deployment to
apply changes, for example after editing the Helm values. Helm only changes
what differs, Docker Compose recreates the containers, and Terraform is
idempotent by design.

`uninstall` keeps going when a step fails, so it removes as much as it can, then
lists the steps that failed and exits with an error. Run it again once you've
fixed the cause.

`validate k8s` and `validate docker` wait for the pods to be ready or the
containers to be running, pause 30 seconds for data to arrive, and then check New Relic for data arriving by
executing some NRQL queries. `validate newrelic` only does the check.

### Targets

#### `k8s`

`install k8s` deploys the demo to the cluster of your current `kubectl` context,
after checking that the cluster is reachable. It adds the Helm repositories,
creates the `opentelemetry-demo` namespace and a secret with the license key,
and installs two Helm releases: the New Relic Kubernetes OpenTelemetry
collector and the OpenTelemetry Demo. It uses the chart versions in
[`k8s/chart-versions.yaml`](./k8s/chart-versions.yaml) and the values in
[`k8s/helm`](./k8s/helm). The region selects the collector's New Relic
endpoint. It adds [Browser monitoring](#enabling-new-relic-browser) to the frontend
if you ask for it. `uninstall k8s` removes both releases and the
namespace.

#### `docker`

`install docker` starts the demo with Docker Compose, using
[`docker/docker-compose.yml`](./docker/docker-compose.yml) and the `.env` and
`.env.override` files at the top of the repository. It pulls the images
again on every run and recreates the containers. The license key and the region's OTLP
endpoint are passed to Compose as environment variables. It adds
[Browser monitoring](#enabling-new-relic-browser) to the frontend if you ask for it.
`uninstall docker` stops the containers and removes them, together with
their volumes.

#### `account`

`install account` creates a sub-account with the Terraform module in
[`terraform/nr_account`](./terraform/nr_account), grants an existing group
admin access to it, and creates a license key for it. The license key is saved
in `newrelic/.nr-otel-demo.env`, so a following `install k8s` or
`install docker` deploys to the sub-account without prompting.

`install account` runs Terraform twice (once to create the account, and another
to create the license key), so it may prompt twice for missing required properties.
See [`terraform/nr_account`](./terraform/nr_account) for more info.

New Relic can take 5-10 minutes to apply the admin access grant, and refuses to
create the license key until then. When that happens, the CLI waits a minute and
tries again, up to 10 times, without asking for approval again after the first
attempt. If it still fails, check that the user of the API key is in the admin
group, and that the group's role can create license keys. Running
`install account` again is safe.

`uninstall account` deletes the sub-account, which also deletes everything in it.

#### `browser`

`install browser` creates a New Relic Browser application with the Terraform
module [`terraform/nr_browser`](./terraform/nr_browser), with Session Replay
enabled. Its variables are set with Terraform's own configuration: the User API
key, the ID of the account to create it in, and the name of the application,
`web_app_name`, which is `frontend` by default. The CLI saves the application's details in
`newrelic/.nr-otel-demo.env`, so a following `install k8s` or `install docker`
with `--browser-enabled` uses them without prompting. `uninstall browser`
deletes the application, and removes the saved details if they are its own.
`uninstall account` also removes them when the application is in the account it
deletes.

#### `resources`

`install resources` creates New Relic alerts and SLOs for the demo with the
Terraform module [`terraform/nr_resources`](./terraform/nr_resources). Its
variables are set with Terraform's own configuration: the User API key, the ID
of the account where the demo reports, and the thresholds you want to change.
The SLOs look up the demo's services in New Relic, so the demo has to be
deployed and reporting data first. If it isn't, the CLI says so after
Terraform fails: run `validate` and then `install resources` again.
`uninstall resources` deletes them.

#### Enabling New Relic Browser

`install k8s` and `install docker` can add New Relic Browser monitoring, with
Session Replay, to the frontend. It is off unless you pass
`--browser-enabled`, or answer yes when a terminal asks. Those commands take the Browser
application's details from flags, environment variables or `newrelic/.nr-otel-demo.env`.
In a terminal, the CLI asks for those that are missing, and saves them. Otherwise it
fails and names the missing ones (see [config](#install-k8s-and-install-docker)).

If you want to use a new New Relic Browser for your deployment, you'll have to first
create it, e.g.:

```bash
# Create browser app and save configuration in newrelic/.nr-otel-demo.env
./nr-otel-demo install browser

# Enable New Relic Browser agent using config in newrelic/.nr-otel-demo.env
./nr-otel-demo install k8s --browser-enabled
```

Alternatively, if you prefer to reuse an existing app, you can enter each of the
details in an interactive prompt, or pass the required
[config](#install-k8s-and-install-docker).

`uninstall k8s` and `uninstall docker` leave the Browser application in New
Relic. Use `uninstall browser` to delete one created with `install browser`.

### Examples

Deploy to Kubernetes without prompts, for example in automation:

```bash
./nr-otel-demo install k8s --license-key "$NEW_RELIC_LICENSE_KEY"
```

Deploy with Docker Compose, check New Relic and remove it again:

```bash
./nr-otel-demo install docker --license-key "$NEW_RELIC_LICENSE_KEY"
./nr-otel-demo validate docker --api-key "$NEW_RELIC_API_KEY" --account-id 1234567 \
  && ./nr-otel-demo uninstall docker
```

Deploy with Docker Compose to the EU region:

```bash
./nr-otel-demo install docker --license-key "$NEW_RELIC_LICENSE_KEY" --region EU
```

Create a sub-account without prompts, then deploy to it:

```bash
cat > account.tfvars <<'EOF'
newrelic_parent_account_id = 1234567
subaccount_name            = "OTel Demo"
admin_group_name           = "Admins"
EOF
TF_VAR_newrelic_api_key="$NEW_RELIC_API_KEY" \
  ./nr-otel-demo install account --tf-auto-approve --var-file account.tfvars
./nr-otel-demo install k8s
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

After each command, the CLI saves some values to `newrelic/.nr-otel-demo.env`
(gitignored, readable only by you), so later commands don't need them again:

- Values you type at a prompt, including secrets: the license key, and the User
  API key and account ID that `validate` asks for. Your answer to the
  `--browser-enabled` question is saved too.
- Values the CLI generates: the license key of a sub-account created by
  `install account`, and the details of a Browser application created by
  `install browser`.

Values you pass as flags or environment variables are never saved, so a value
you use once doesn't stay. To keep one, enter it at a prompt, or add it to that
file yourself.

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

`.gitignore` ignores the `.tfvars` files in `newrelic/terraform/`, so
they can hold values you don't want to commit. `--var-file` takes a path
relative to the directory you run the CLI from, and can be repeated.

The User API key, `newrelic_api_key`, is set only in these ways, and the CLI
has no flag for it. Terraform prompts for it in a terminal when none of them
sets it.

Terraform-based targets (`account`, `browser` and `resources`) fail if
`TF_VAR_newrelic_region` is set to a value different from the CLI's region. The
CLI takes it from `--region`, from `NEW_RELIC_REGION`, or from the saved
configuration, in that order. Unset one of them to continue. When only one side
has a value, Terraform gets that value, so the flag and the `NEW_RELIC_REGION`
variable work as a default for this Terraform variable.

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
| `--working-dir` | | No | the current directory | The clone's `newrelic/` directory |
| `--skip-version-check` | `NR_OTEL_DEMO_SKIP_VERSION_CHECK` | No | off | Run even when the clone isn't at the commit the binary was built from |

#### `install k8s` and `install docker`

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--license-key` | `NEW_RELIC_LICENSE_KEY` | Yes | | License key the demo sends data with |
| `--browser-enabled` | `NEW_RELIC_BROWSER_ENABLED` | No | off | Add Browser monitoring to the frontend |
| `--browser-license-key` | `NEW_RELIC_BROWSER_LICENSE_KEY` | With `--browser-enabled` | | License key of the Browser application, as in `licenseKey` of its JavaScript snippet; it is sent to every browser that loads the store |
| `--browser-app-id` | `NEW_RELIC_BROWSER_APPLICATION_ID` | With `--browser-enabled` | | ID of the Browser application (`applicationID`) |
| `--browser-account-id` | `NEW_RELIC_BROWSER_ACCOUNT_ID` | With `--browser-enabled` | | ID of the account the Browser application is in (`accountID`) |
| `--browser-trust-key` | `NEW_RELIC_BROWSER_TRUST_KEY` | With `--browser-enabled` | | Trust key of the Browser application's account (`trustKey`) |
| `--browser-agent-id` | `NEW_RELIC_BROWSER_AGENT_ID` | With `--browser-enabled` | | Agent ID of the Browser application (`agentID`) |
| `--openshift` | `IS_OPENSHIFT_CLUSTER` | No | auto-detected | Install for OpenShift (`k8s` only) |

`uninstall k8s` and `uninstall docker` have no flags of their own.

#### `install resources` and `uninstall resources`

Both commands take the same flags, as Terraform needs the variables to destroy
the alerts and SLOs too.

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--tf-auto-approve` | | Without a terminal | off | Apply Terraform changes without asking |
| `--var-file` | | No | | Terraform variables file, applied after `terraform.tfvars` and `*.auto.tfvars`; can be repeated |

#### `install browser` and `uninstall browser`

Both commands take the same flags, as Terraform needs the variables to destroy
the application too.

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--tf-auto-approve` | | Without a terminal | off | Apply Terraform changes without asking |
| `--var-file` | | No | | Terraform variables file, applied after `terraform.tfvars` and `*.auto.tfvars`; can be repeated |

#### `install account` and `uninstall account`

Both commands take the same flags, as Terraform needs the variables to destroy
the sub-account too.

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--tf-auto-approve` | | Without a terminal | off | Apply Terraform changes without asking |
| `--var-file` | | No | | Terraform variables file, applied after `terraform.tfvars` and `*.auto.tfvars`; can be repeated |

Every other variable of the module is set with Terraform's own configuration,
as described above. The module's required variables have no default, and the
others use the default in
[`variables.tf`](./terraform/nr_account/variables.tf).

#### `validate k8s`, `validate docker` and `validate newrelic`

| Flag | Environment variable | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `--api-key` | `NEW_RELIC_API_KEY` | Yes | | User API key, starting with `NRAK-`, to query New Relic |
| `--account-id` | `NEW_RELIC_ACCOUNT_ID` | Yes | | ID of the account the demo reports to |

### Customizing the installation

To change the Kubernetes deployment, edit the values in [`k8s/helm/opentelemetry-demo.yaml`](./k8s/helm/opentelemetry-demo.yaml). See the supported values in the [OpenTelemetry Demo Helm chart](https://github.com/open-telemetry/opentelemetry-helm-charts/tree/main/charts/opentelemetry-demo#chart-parameters). After you save your changes, run `install k8s` again to redeploy the components that changed. The same goes for the Docker deployment and [`docker/docker-compose.yml`](./docker/docker-compose.yml).

## Installing without the CLI

The [manual installation guide](./MANUAL_INSTALL.md) lists the commands the CLI runs, for Kubernetes, Docker and the Terraform modules, so you can run them yourself.

## Validating the install

Check the container logs for the OTel Collector to ensure there aren't any errors related to data collection or shipping telemetry to the New Relic platform. After a few minutes, you should see a list of the Astronomy Shop services in the `Services - OpenTelemetry` menu under the `All Entities` view.  

![all_otel_entities](./images/all_otel_entities.png)

If you click on the `Frontend` service, you should see data populated in the Summary page.

![frontend_service](./images/frontend_service.png)

After the containers or pods are running, it can take 2 to 5 minutes for the data to flow through the OpenTelemetry collector to New Relic. To check on the collector, run `kubectl logs deployment/otel-collector -n opentelemetry-demo` on Kubernetes, or `docker logs -f $(docker ps | grep otel-collector | awk '{print $1}')` on Docker.

`validate k8s` and `validate docker` check this for you, as described in [Usage](#usage).

## Accessing the FlagD UI

You can enable / disable various feature flags provided by the community using the Flagd UI.  In order to access the Flagd UI, you'll need to set up port-forwarding to your local machine.  Here's an example command you can use:

```bash
kubectl -n opentelemetry-demo port-forward svc/frontend-proxy 8080:8080
```

If port `8080` is already in use on your local machine, use a different port like `9999` or another that you know will be open.  For example:

```bash
kubectl -n opentelemetry-demo port-forward svc/frontend-proxy 9999:8080
```

After setting up port forwarding, you can access the Flagd UI at [http://localhost:8080/feature](http://localhost:8080/feature).

![flagdui](./images/flagdui.png)

## Failure scenario messages

The collector `transform/flag_scenarios` processor (`newrelic/docker/config/otel-config-docker.yaml` and `newrelic/k8s/helm/nr-k8s-otel-collector.yaml`) rewrites the log bodies emitted by flagd failure scenarios (`adManualGc`, `adHighCpu`, `kafkaQueueProblems`, `productCatalogLockContention`, `intlShippingSlowdown`) into production-style errors. For `productCatalogFailure` it rewrites the span status message and span event name instead.

The processor uses `error_mode: ignore` and matches on `service.name` plus the original message text, so telemetry that does not match, or a statement that fails, passes through unchanged. To cover another scenario, add a statement group to the processor. A statement that fails to parse stops the collector at startup, so run the collector `validate` command on the config before deploying.

## Known issues with Docker

You may see errors in the OTel Collector logs related to the `dockerstats` receiver.  It appears that this is related to running the demo on a Mac.  More info [here.](https://github.com/open-telemetry/opentelemetry-demo/issues/1677)

## Troubleshooting

In some cases, the `flagd` pod may consistently be OOMKilled regardless of how much memory you provide it.  We have found that reverting to version `2.0.0` of the `flagd-ui` container resolves the issue.  Run the following patch command in your cluster to do so:

```bash
kubectl patch deployment flagd -n opentelemetry-demo -p '{"spec":{"template":{"spec":{"containers":[{"name":"flagd-ui","image":"ghcr.io/open-telemetry/demo:2.0.0-flagd-ui"}]}}}}'
```

## Development

Run `go test ./...` from `newrelic/cli`. The tests don't call `kubectl`, `docker`, `terraform` or the network, except for a fake `terraform` script. They cover the commands, the flags, the saved configuration and the New Relic checks.

Pushing a tag named `nr-otel-demo/vX.Y.Z` builds the binaries and publishes a release. Every change to the CLI on `main` updates the `edge` build.

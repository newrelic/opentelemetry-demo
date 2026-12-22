# New Relic Browser Module

This Terraform module creates a New Relic Browser application, with Session Replay enabled, and a Browser license key for the OpenTelemetry Demo's frontend.

## Purpose

Use this module to:

1. Create a Browser application for the demo's frontend
2. Enable Session Replay on it, which the Terraform provider can't do
3. Create the Browser ingest key (license key) the frontend's Browser agent reports with

You can instead use a Browser application you already have. The demo only needs the details of one, and this module is the quickest way to get them.

## Prerequisites

- Terraform >= 1.0.0
- New Relic account where the Browser application will be created
- New Relic User API Key
- `jq` command-line JSON processor (used by the Session Replay script)
- `curl` (usually pre-installed)

**Important**:

- The `newrelic_region` must be the region of the account, `US`, `EU` or `JP`
- The Browser application is created with the SPA loader

## Usage

Navigate to this directory and apply directly:

```bash
cd newrelic/terraform/nr_browser

# Set variables (see below)
# Initialize Terraform
terraform init

# Create the Browser application, its license key, and enable Session Replay
terraform apply
```

After the apply, read the Browser license key and the application's details:

```bash
terraform output -raw browser_license_key
terraform output -raw browser_js_config | jq
```

The demo's frontend reads these as the `NEW_RELIC_BROWSER_*` variables. To see how to pass them to Kubernetes and Docker, see the [manual installation guide](../../MANUAL_INSTALL.md#browser-monitoring).

**Using the CLI**: `nr-otel-demo install browser` and `nr-otel-demo uninstall browser` run this module, with the same variables, and `install browser` saves the application's details for the next `install k8s` and `install docker`. Variables you don't set are prompted for by Terraform interactively. To run Terraform yourself, see the [manual installation guide](../../MANUAL_INSTALL.md#nr_browser).

## Variables

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| newrelic_api_key | New Relic User API Key | `string` | n/a | yes |
| newrelic_account_id | ID of the account where the Browser application is created | `string` | n/a | yes |
| newrelic_region | New Relic region (US, EU, or JP) | `string` | `"US"` | no |
| web_app_name | Name of the Browser application. The ingest key is named `Browser Key - <web_app_name>` | `string` | `"frontend"` | no |

Set variables using environment variables (recommended):

- `TF_VAR_newrelic_api_key` - Your User API Key
- `TF_VAR_newrelic_account_id` - The account to create the application in
- `TF_VAR_newrelic_region` - Region (US, EU, or JP, defaults to US)
- `TF_VAR_web_app_name` - Name of the application (defaults to "frontend")

Or use a `.tfvars` file:

```hcl
# terraform.tfvars
newrelic_api_key    = "your-api-key"
newrelic_account_id = "1234567"
newrelic_region     = "US"
web_app_name        = "frontend"
```

## Outputs

| Name | Description | Sensitive |
|------|-------------|:---------:|
| browser_license_key | The Browser ingest key (license key) the agent reports with | no |
| browser_js_config | JSON with the details of the application's JavaScript snippet: the application ID, account ID, trust key and agent ID | no |

The `browser_js_config` JSON has the application ID at `.info.applicationID`, and the account ID, trust key and agent ID at `.loader_config.accountID`, `.loader_config.trustKey` and `.loader_config.agentID`. The Browser license key is not a secret, since every page the frontend serves includes it.

## How It Works

This module uses a hybrid approach:

1. **Terraform Resources** manage the lifecycle of:
   - The Browser application (`newrelic_browser_application`), with the SPA loader
   - The Browser ingest key (`newrelic_api_access_key`)

2. **Shell Script** handles an operation the Terraform provider doesn't support:
   - `enable_session_replay.sh`: Enables Session Replay on the application through NerdGraph, recording 10% of the sessions and all of those with errors. It runs when the application is created, and again if the application is replaced or the region changes

The frontend's own agent settings, which use the same rates, are in [`browser/monkey-patch.js`](../../browser/monkey-patch.js). To change the rates, change them in both places.

## Cleanup

```bash
terraform destroy
```

New Relic doesn't delete a Browser application that reported data in the last 12 hours, so `terraform destroy` fails with `The agent must not have reporting data for 12 hours before deletion is permitted` while the demo is still running or has only just stopped. Terraform destroys the other resources first, so the ingest key is removed and only the application is left in the state. Stop the demo, wait 12 hours from the last data, and run `terraform destroy` again.

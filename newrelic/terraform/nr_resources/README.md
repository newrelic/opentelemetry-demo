# New Relic Resources Module

This Terraform module creates New Relic resources to showcase New Relic capabilities with the OpenTelemetry Demo.

> [!WARNING]
> **Work in Progress**: This module is under active development. Resources and functionality may change. Currently only SLOs are implemented, with alerts, dashboards, teams, and other resources planned for future releases.

## Purpose

This module demonstrates various New Relic features and capabilities including:

- **Alerts** - Creates alerts for the Astronomy apps. Expect these to be tuned over time. Web and Infrastructure based alerts to be added.
- **Service Level Objectives (SLOs)** - Currently creates an SLO for the checkout service
- **Future additions** - Dashboards, teams, scorecards, and other resources to showcase New Relic's observability platform

## Prerequisites

- The OpenTelemetry Demo must be deployed and reporting data to New Relic
- New Relic User API Key
- Account ID where the demo is deployed

## Usage

Navigate to this directory and apply directly:

```bash
cd newrelic/terraform/nr_resources

# Set Terraform variables (all provider config via TF_VAR_*)
export TF_VAR_newrelic_api_key="your-user-api-key"
export TF_VAR_newrelic_region="US"  # or "EU" (optional, defaults to "US")
export TF_VAR_newrelic_account_id="1234567"  # Your New Relic account ID
export TF_VAR_checkout_service_name="checkout"  # Optional, defaults to "checkout"

# Initialize and apply
terraform init
terraform plan (optional)
terraform apply
```

## Variables

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| newrelic_api_key | New Relic User API Key | `string` | n/a | yes |
| newrelic_region | New Relic region (US or EU) | `string` | `"US"` | no |
| newrelic_account_id | The New Relic account ID where the demo is deployed | `string` | n/a | yes |
| checkout_service_name | Name of the checkout service entity | `string` | `"checkout"` | no |
| postgres_exclusive_lock_threshold | Number of AccessExclusiveLock locks on astronomy_db above which the PostgreSQL lock-contention alert fires | `number` | `0` | no |
| node_cpu_threshold | Node CPU busy percent (100 minus idle, from host metrics) above which the node CPU alert fires | `number` | `85` | no |
| metric_alert_overrides | Per-service overrides merged into `metric_alert_map`, keyed by `service_name` | `map(map(number))` | `{}` | no |
| span_alert_overrides | Per-service overrides merged into `span_alert_map`, keyed by `service_name` | `map(map(number))` | `{}` | no |

Set variables using environment variables (recommended):

- `TF_VAR_newrelic_api_key` - Your User API Key
- `TF_VAR_newrelic_region` - Region (US or EU, defaults to US)
- `TF_VAR_newrelic_account_id` - Your New Relic account ID
- `TF_VAR_checkout_service_name` - Service name (optional)

Or use a `.tfvars` file:

```hcl
# terraform.tfvars
newrelic_api_key      = "your-api-key"
newrelic_region       = "US"
newrelic_account_id   = "1234567"
checkout_service_name = "checkout"
```

### Overriding per-service thresholds

`metric_alert_overrides` and `span_alert_overrides` change selected fields of `metric_alert_map` and `span_alert_map` without copying the whole map. Key each entry by `service_name`. Fields you leave out keep their defaults.

```hcl
metric_alert_overrides = {
  "product-catalog" = { throughput_upper_threshold = 6000 }
}
span_alert_overrides = {
  "image-provider" = { throughput_upper_threshold = 4000, latency_threshold = 25 }
}
```

`install-nr-resources.sh` passes a file to Terraform as `-var-file` when `TF_VAR_FILE` is set:

```bash
TF_VAR_FILE=/path/to/overrides.tfvars ./newrelic/scripts/install-nr-resources.sh
```

## What Gets Created

### Alerts

#### Metric Based

Initially, we have metrics only for the following services: ad, cart, checkout, frontend, product-catalog, and shipping.

Alerts:

- **Error rate anomaly** - Faceted by service name
- **Throughput anomaly** - Faceted by service name
- **Latency anomaly** - Faceted by service name
- **Error rate threshold** - Faceted by service name, for now.

Source: metric_alerts.tf

#### Span Based

Covers Alerts for services where only span data is available.

- **Error rate anomaly** - Faceted by service name
- **Throughput anomaly** - Faceted by service name
- **Latency anomaly** - Faceted by service name
- **Error rate threshold** - Faceted by service name, for now.

Source: span_alerts.tf

#### Kubernetes

Alerts in the _Astronomy Shop Kubernetes Health_ policy.

- **Pod Not Ready**
- **Deployment Replicas Unavailable**
- **Container OOMKilled**
- **Readiness Probe Failing**
- **Node CPU High** - Fires when node CPU busy percent exceeds `node_cpu_threshold` (default 85)

Source: k8s_alerts.tf

### Service Level Objectives (SLOs)

Currently, this module creates an SLO for the checkout service with:

- **Target**: 99.5% availability
- **Time Window**: 1-day rolling window
- **Metric**: Server-side spans without errors

Source: slos.tf

### Future Resources

This module will be expanded to include additional New Relic resources such as:

- Alert policies and conditions
- Custom dashboards
- Teams and user management
- Service scorecards
- Synthetic monitors
- And more...

## Troubleshooting

### "Entity not found" error

If you get an error that the entity cannot be found:

1. Verify the demo is deployed and running:

   ```bash
   kubectl get pods -n opentelemetry-demo
   ```

2. Check if the checkout service is reporting to New Relic:
   - Go to New Relic UI → All Entities → Services - OpenTelemetry
   - Look for "checkout"

3. Wait longer - it can take 2-5 minutes for data to appear

4. Verify you're using the correct account ID:

   ```bash
   # If using nr_account module
   cd ../nr_account
   terraform output account_id
   ```

### Different service name

If your checkout service has a different name in New Relic, set the variable:

```bash
export TF_VAR_checkout_service_name="your-service-name"
terraform apply
```

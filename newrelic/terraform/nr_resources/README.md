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

The module requires Terraform 1.9 or later.

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| newrelic_api_key | New Relic User API Key | `string` | n/a | yes |
| newrelic_region | New Relic region (US or EU) | `string` | `"US"` | no |
| newrelic_account_id | The New Relic account ID where the demo is deployed | `string` | n/a | yes |
| checkout_service_name | Name of the checkout service entity | `string` | `"checkout"` | no |
| postgres_exclusive_lock_threshold | Number of AccessExclusiveLock locks on astronomy_db above which the PostgreSQL lock-contention alert fires | `number` | `0` | no |
| node_cpu_threshold | Node CPU busy percent (100 minus idle, from host metrics) above which the node CPU alert fires | `number` | `85` | no |
| kafka_consumer_lag_threshold | Consumer lag (messages) above which the Kafka consumer-lag alert fires | `number` | `100` | no |
| kafka_producer_rate_threshold | Orders-topic production rate (messages/min) above which the Kafka producer-spike alert fires | `number` | `60` | no |
| kafka_dead_consumer_members_threshold | Member count below which the Kafka dead-consumer alert fires | `number` | `1` | no |
| alert_defaults | Shared alert timing, see [Alert timing and thresholds](#alert-timing-and-thresholds) | `object` | `{}` | no |
| metric_alert_thresholds | Overrides for metric alert services, keyed by service name | `map(object)` | `{}` | no |
| span_alert_thresholds | Overrides for span alert services, keyed by service name | `map(object)` | `{}` | no |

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

### Alert timing and thresholds

`alert_defaults` sets the timing that alerts share: `threshold_duration` (60), `threshold_occurrences` (`"at_least_once"`), `aggregation_window` (30), `aggregation_delay` (30), `fill_option` (`"last_value"`), `expiration_duration` (300, Kubernetes and PostgreSQL alerts only) and `violation_time_limit_seconds` (259200). To change one, pass an object of the same shape in a `.tfvars` file.

A service in `metric_alert_thresholds` or `span_alert_thresholds` can set its own timing with these optional fields:

| Field | When unset | Used by |
|-------|------------|---------|
| `threshold_duration` | `alert_defaults` value | Metric latency and high throughput, span latency |
| `threshold_occurrences` | `alert_defaults` value | Metric latency and high throughput, span latency |
| `aggregation_window` | `alert_defaults` value | Metric latency and high throughput |
| `fill_option` | The alert's own fill setting | Metric error rate, latency and high throughput, span latency |
| `expiration_duration` | No expiration | Metric error rate, latency and high throughput, span latency |

Longer durations and windows make alerts slower to fire. Keep that in mind before a game day.

`metric_alert_thresholds` and `span_alert_thresholds` change selected fields of one service. Keys are service names, such as `currency`. Set only the fields you want to change. A key that is not a service in the catalogue is ignored, and `terraform plan` prints a warning that lists the unknown keys.

```hcl
span_alert_thresholds = {
  currency = {
    latency_threshold = 700
  }
}
```

Set the same value from the shell with `TF_VAR_span_alert_thresholds`:

```bash
export TF_VAR_span_alert_thresholds='{ currency = { latency_threshold = 700 } }'
./nr-otel-demo install resources
```

To keep the values in a file, put them in a `*.auto.tfvars` file in `newrelic/terraform/nr_resources`. Terraform loads it automatically, including when the CLI runs it. To use another file, pass it with the CLI's `--var-file`, or run Terraform directly with `-var-file`.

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

#### PostgreSQL

- **PostgreSQL Lock Contention (astronomy-db)** - Fires when the number of `AccessExclusiveLock` locks on `astronomy_db` exceeds `postgres_exclusive_lock_threshold` (default 0)

Source: metric_alerts.tf

#### Kafka

- **Kafka Consumer Lag (fraud-detection / orders)** - Fires when `fraud-detection` lag on `orders` exceeds `kafka_consumer_lag_threshold` (default 100)
- **Kafka Producer Rate Spike (orders topic)** - Fires when the `orders` production rate exceeds `kafka_producer_rate_threshold` messages per minute (default 60)
- **Kafka Dead Consumer Group** - Fires when any consumer group's `members` drops below `kafka_dead_consumer_members_threshold` (default 1)

Source: metric_alerts.tf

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

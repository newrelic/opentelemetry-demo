provider "newrelic" {
  api_key    = var.newrelic_api_key
  account_id = var.newrelic_account_id
  region     = upper(var.newrelic_region)
}

## Reusable variables
locals {
  web_title_template = "{{tags.appName}} [{{conditionName}}] {{priority}}"

  metric_alerts = {
    for k, v in var.metric_alert_map : k => merge(v, { for f, val in try(var.metric_alert_overrides[k], {}) : f => val if val != null })
  }
  span_alerts = {
    for k, v in var.span_alert_map : k => merge(v, { for f, val in try(var.span_alert_overrides[k], {}) : f => val if val != null })
  }
}

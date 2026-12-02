provider "newrelic" {
  api_key    = var.newrelic_api_key
  account_id = var.newrelic_account_id
  region     = upper(var.newrelic_region)
}

## Reusable variables
locals {
  web_title_template         = "{{tags.appName}} [{{conditionName}}] {{priority}}"
  aggregation_window         = 30
  aggregation_delay          = 30
  threshold_duration         = 60
  service_threshold_duration = 300

  metric_alert_map_effective = {
    for k, v in var.metric_alert_map : k => merge(v, lookup(var.metric_alert_overrides, v.service_name, {}))
  }
  span_alert_map_effective = {
    for k, v in var.span_alert_map : k => merge(v, lookup(var.span_alert_overrides, v.service_name, {}))
  }
}

## Span Alert Policy
resource "newrelic_alert_policy" "span_alert_policy" {
  name                = "Astronomy Service Span Health"
  incident_preference = "PER_CONDITION_AND_TARGET"
}

##############################
## Span Threshold Alerts
## 

# Low Throughput
resource "newrelic_nrql_alert_condition" "span_service_low_throughput" {
  for_each   = local.span_alerts
  account_id = var.newrelic_account_id
  policy_id  = newrelic_alert_policy.span_alert_policy.id

  type                         = "static"
  name                         = "${each.value.service_title_name} Low Throughput"
  enabled                      = var.low_throughput_alert_enabled
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT count(*) FROM Span WHERE service.name = '${each.value.service_name}' AND span.kind = 'server' FACET service.name, entity.guid"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "below"
    threshold             = each.value.throughput_lower_threshold
    threshold_duration    = var.alert_defaults.threshold_duration
    threshold_occurrences = var.alert_defaults.threshold_occurrences
  }

  fill_option        = "none"
  aggregation_window = var.alert_defaults.aggregation_window
  aggregation_method = "event_flow"
  aggregation_delay  = var.alert_defaults.aggregation_delay
  title_template     = "[{{conditionName}}] {{priority}}"
}

# High Throughput
resource "newrelic_nrql_alert_condition" "span_service_high_throughput" {
  for_each   = local.span_alerts
  account_id = var.newrelic_account_id
  policy_id  = newrelic_alert_policy.span_alert_policy.id

  type                         = "static"
  name                         = "${each.value.service_title_name} High Throughput"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT count(*) FROM Span WHERE service.name = '${each.value.service_name}' AND span.kind = 'server' FACET service.name, entity.guid"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "above"
    threshold             = each.value.throughput_upper_threshold
    threshold_duration    = var.alert_defaults.threshold_duration
    threshold_occurrences = var.alert_defaults.threshold_occurrences
  }

  fill_option        = "last_value"
  aggregation_window = var.alert_defaults.aggregation_window
  aggregation_method = "event_flow"
  aggregation_delay  = var.alert_defaults.aggregation_delay
  title_template     = "[{{conditionName}}] {{priority}}"
}

# Latency
resource "newrelic_nrql_alert_condition" "span_service_latency" {
  for_each   = local.span_alerts
  account_id = var.newrelic_account_id
  policy_id  = newrelic_alert_policy.span_alert_policy.id

  type                         = "static"
  name                         = "${each.value.service_title_name} Latency"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds


  nrql {
    query           = "SELECT percentile(duration.ms, 95) FROM Span WHERE service.name = '${each.value.service_name}' AND span.kind = 'server' FACET service.name, entity.guid"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "above"
    threshold             = each.value.latency_threshold
    threshold_duration    = coalesce(each.value.threshold_duration, var.alert_defaults.threshold_duration)
    threshold_occurrences = coalesce(each.value.threshold_occurrences, var.alert_defaults.threshold_occurrences)
  }

  fill_option                    = coalesce(each.value.fill_option, var.alert_defaults.fill_option)
  aggregation_window             = var.alert_defaults.aggregation_window
  aggregation_method             = "event_flow"
  aggregation_delay              = var.alert_defaults.aggregation_delay
  title_template                 = "[{{conditionName}}] {{priority}}"
  expiration_duration            = each.value.expiration_duration
  close_violations_on_expiration = each.value.expiration_duration != null ? true : null
}

# Errors
resource "newrelic_nrql_alert_condition" "span_service_error_percent" {
  for_each                     = local.span_alerts
  account_id                   = var.newrelic_account_id
  policy_id                    = newrelic_alert_policy.span_alert_policy.id
  type                         = "static"
  name                         = "${each.value.service_title_name} High Error Percent"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT percentage(count(*), WHERE otel.status_code = 'ERROR') FROM Span WHERE service.name = '${each.value.service_name}' AND span.kind = 'server' FACET service.name, entity.guid"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "above"
    threshold             = each.value.error_percent_threshold
    threshold_duration    = var.alert_defaults.threshold_duration
    threshold_occurrences = var.alert_defaults.threshold_occurrences
  }
  fill_option        = "last_value"
  aggregation_window = var.alert_defaults.aggregation_window
  aggregation_method = "event_flow"
  aggregation_delay  = var.alert_defaults.aggregation_delay
  title_template     = "[{{conditionName}}] {{priority}}"
}


##
## Tags
##


resource "newrelic_entity_tags" "tag_span_service_error_rate" {
  for_each = local.span_alerts
  guid     = newrelic_nrql_alert_condition.span_service_error_percent[each.key].entity_guid

  tag {
    key    = "data-type"
    values = ["span"]
  }
  tag {
    key    = "golden-signal"
    values = ["errors"]
  }
}

resource "newrelic_entity_tags" "tag_span_service_latency" {
  for_each = local.span_alerts
  guid     = newrelic_nrql_alert_condition.span_service_latency[each.key].entity_guid

  tag {
    key    = "data-type"
    values = ["span"]
  }
  tag {
    key    = "golden-signal"
    values = ["latency"]
  }
}

resource "newrelic_entity_tags" "tag_span_service_low_throughput" {
  for_each = local.span_alerts
  guid     = newrelic_nrql_alert_condition.span_service_low_throughput[each.key].entity_guid

  tag {
    key    = "data-type"
    values = ["span"]
  }
  tag {
    key    = "golden-signal"
    values = ["throughput"]
  }
}

resource "newrelic_entity_tags" "tag_span_service_high_throughput" {
  for_each = local.span_alerts
  guid     = newrelic_nrql_alert_condition.span_service_high_throughput[each.key].entity_guid


  tag {
    key    = "data-type"
    values = ["span"]
  }
  tag {
    key    = "golden-signal"
    values = ["throughput"]
  }
}
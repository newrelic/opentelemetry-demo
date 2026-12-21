## Metric Alert Policy
resource "newrelic_alert_policy" "metric_alert_policy" {
  name                = "Astronomy Service Metric Health"
  incident_preference = "PER_CONDITION_AND_TARGET"
}


##############################
## Metric Threshold Alerts 
##

## Errors
resource "newrelic_nrql_alert_condition" "service_error_rate" {
  for_each   = local.metric_alerts
  account_id = var.newrelic_account_id
  policy_id  = newrelic_alert_policy.metric_alert_policy.id

  type                         = "static"
  name                         = "${each.value.service_title_name} Error Rate"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT (sum(apm.service.error.count['count']) / count(apm.service.transaction.duration)) * 100 FROM Metric WHERE service.name = '${each.value.service_name}' AND (transactionType = 'Web') FACET service.name, entity.guid"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "above"
    threshold             = each.value.error_rate_threshold
    threshold_duration    = var.alert_defaults.threshold_duration
    threshold_occurrences = var.alert_defaults.threshold_occurrences
  }
  fill_option = coalesce(each.value.fill_option, "none")
  fill_value  = coalesce(each.value.fill_option, "none") == "static" ? 0 : null

  expiration_duration            = each.value.expiration_duration
  close_violations_on_expiration = each.value.expiration_duration != null ? true : null

  aggregation_window = var.alert_defaults.aggregation_window
  aggregation_method = "event_flow"
  aggregation_delay  = var.alert_defaults.aggregation_delay
  title_template     = "[{{conditionName}}] {{priority}}"
}

## Latency
resource "newrelic_nrql_alert_condition" "service_latency" {
  for_each                     = local.metric_alerts
  account_id                   = var.newrelic_account_id
  policy_id                    = newrelic_alert_policy.metric_alert_policy.id
  type                         = "static"
  name                         = "${each.value.service_title_name} Latency"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT percentile(convert(apm.service.transaction.duration, unit, 'ms'), 95) FROM Metric WHERE service.name = '${each.value.service_name}' AND (transactionType = 'Web') FACET service.name, entity.guid"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "above"
    threshold             = each.value.latency_threshold
    threshold_duration    = coalesce(each.value.threshold_duration, var.alert_defaults.threshold_duration)
    threshold_occurrences = coalesce(each.value.threshold_occurrences, var.alert_defaults.threshold_occurrences)
  }
  fill_option                    = coalesce(each.value.fill_option, var.alert_defaults.fill_option)
  aggregation_window             = coalesce(each.value.aggregation_window, var.alert_defaults.aggregation_window)
  aggregation_method             = "event_flow"
  aggregation_delay              = var.alert_defaults.aggregation_delay
  title_template                 = "[{{conditionName}}] {{priority}}"
  expiration_duration            = each.value.expiration_duration
  close_violations_on_expiration = each.value.expiration_duration != null ? true : null
}

## Low Throughput
resource "newrelic_nrql_alert_condition" "service_low_throughput" {
  for_each                     = local.metric_alerts
  account_id                   = var.newrelic_account_id
  policy_id                    = newrelic_alert_policy.metric_alert_policy.id
  type                         = "static"
  name                         = "${each.value.service_title_name} Low Throughput"
  enabled                      = var.low_throughput_alert_enabled
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT sum(apm.service.transaction.duration['count']) FROM Metric WHERE service.name = '${each.value.service_name}' AND (transactionType = 'Web') FACET service.name, entity.guid"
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

## High Throughput
resource "newrelic_nrql_alert_condition" "service_high_throughput" {
  for_each                     = local.metric_alerts
  account_id                   = var.newrelic_account_id
  policy_id                    = newrelic_alert_policy.metric_alert_policy.id
  type                         = "static"
  name                         = "${each.value.service_title_name} High Throughput"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT sum(apm.service.transaction.duration['count']) FROM Metric WHERE service.name = '${each.value.service_name}' AND (transactionType = 'Web') FACET service.name, entity.guid"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "above"
    threshold             = each.value.throughput_upper_threshold
    threshold_duration    = coalesce(each.value.threshold_duration, var.alert_defaults.threshold_duration)
    threshold_occurrences = coalesce(each.value.threshold_occurrences, var.alert_defaults.threshold_occurrences)
  }
  fill_option                    = coalesce(each.value.fill_option, "none")
  aggregation_window             = coalesce(each.value.aggregation_window, var.alert_defaults.aggregation_window)
  aggregation_method             = "event_flow"
  aggregation_delay              = var.alert_defaults.aggregation_delay
  title_template                 = "[{{conditionName}}] {{priority}}"
  expiration_duration            = each.value.expiration_duration
  close_violations_on_expiration = each.value.expiration_duration != null ? true : null
}

##############################
## Kafka Alerts
##

resource "newrelic_nrql_alert_condition" "kafka_consumer_lag" {
  account_id                   = var.newrelic_account_id
  policy_id                    = newrelic_alert_policy.metric_alert_policy.id
  type                         = "static"
  name                         = "Kafka Consumer Lag (fraud-detection / orders)"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT latest(kafka.consumer_group.lag) FROM Metric WHERE topic = 'orders' AND `group` = 'fraud-detection' FACET `group`, topic"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "above"
    threshold             = var.kafka_consumer_lag_threshold
    threshold_duration    = var.alert_defaults.threshold_duration
    threshold_occurrences = var.alert_defaults.threshold_occurrences
  }
  fill_option        = "last_value"
  aggregation_window = var.alert_defaults.aggregation_window
  aggregation_method = "event_flow"
  aggregation_delay  = var.alert_defaults.aggregation_delay
  title_template     = "[{{conditionName}}] {{priority}}"
}

## Producer-rate-spike alert: checkout floods the orders topic when the flag is on.
## kafka.prod.msg.count is the broker's per-topic message counter (from the Kafka JMX rules);
## baseline is a few msgs/min, the scenario bursts ~100 messages per checkout.
resource "newrelic_nrql_alert_condition" "kafka_producer_rate_spike" {
  account_id                   = var.newrelic_account_id
  policy_id                    = newrelic_alert_policy.metric_alert_policy.id
  type                         = "static"
  name                         = "Kafka Producer Rate Spike (orders topic)"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT rate(sum(kafka.prod.msg.count), 1 minute) FROM Metric WHERE topic = 'orders' FACET topic"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "above"
    threshold             = var.kafka_producer_rate_threshold
    threshold_duration    = var.alert_defaults.threshold_duration
    threshold_occurrences = var.alert_defaults.threshold_occurrences
  }
  fill_option        = "none"
  aggregation_window = var.alert_defaults.aggregation_window
  aggregation_method = "event_flow"
  aggregation_delay  = var.alert_defaults.aggregation_delay
  title_template     = "[{{conditionName}}] {{priority}}"
}

##############################
## PostgreSQL Alerts
##

resource "newrelic_nrql_alert_condition" "postgres_lock_contention" {
  account_id                   = var.newrelic_account_id
  policy_id                    = newrelic_alert_policy.metric_alert_policy.id
  type                         = "static"
  name                         = "PostgreSQL Lock Contention (astronomy-db)"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT max(postgresql.database.locks) FROM Metric WHERE mode = 'AccessExclusiveLock' AND db.namespace = 'astronomy_db' FACET entity.guid"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "above"
    threshold             = var.postgres_exclusive_lock_threshold
    threshold_duration    = var.alert_defaults.threshold_duration
    threshold_occurrences = var.alert_defaults.threshold_occurrences
  }
  fill_option                    = "none"
  expiration_duration            = var.alert_defaults.expiration_duration
  close_violations_on_expiration = true
  aggregation_window             = var.alert_defaults.aggregation_window
  aggregation_method             = "event_flow"
  aggregation_delay              = var.alert_defaults.aggregation_delay
  title_template                 = "[{{conditionName}}] {{priority}}"
}

## Alert when any Kafka consumer group has no active members.
resource "newrelic_nrql_alert_condition" "kafka_dead_consumer_group" {
  account_id                   = var.newrelic_account_id
  policy_id                    = newrelic_alert_policy.metric_alert_policy.id
  type                         = "static"
  name                         = "Kafka Dead Consumer Group"
  enabled                      = true
  violation_time_limit_seconds = var.alert_defaults.violation_time_limit_seconds

  nrql {
    query           = "SELECT latest(kafka.consumer_group.members) FROM Metric WHERE kafka.cluster.name = 'otel-demo-kafka' FACET `group`"
    data_account_id = var.newrelic_account_id
  }

  critical {
    operator              = "below"
    threshold             = var.kafka_dead_consumer_members_threshold
    threshold_duration    = var.alert_defaults.threshold_duration
    threshold_occurrences = "at_least_once"
  }
  fill_option        = "last_value"
  aggregation_window = var.alert_defaults.aggregation_window
  aggregation_method = "event_flow"
  aggregation_delay  = var.alert_defaults.aggregation_delay
  title_template     = "[{{conditionName}}] {{priority}}"
}

##
## Tags for Metric Alert Conditions
##

resource "newrelic_entity_tags" "tag_metric_service_error_rate" {
  for_each = local.metric_alerts
  guid     = newrelic_nrql_alert_condition.service_error_rate[each.key].entity_guid

  tag {
    key    = "data-type"
    values = ["metric"]
  }
  tag {
    key    = "golden-signal"
    values = ["errors"]
  }
}

resource "newrelic_entity_tags" "tag_metric_service_latency" {
  for_each = local.metric_alerts
  guid     = newrelic_nrql_alert_condition.service_latency[each.key].entity_guid

  tag {
    key    = "data-type"
    values = ["metric"]
  }
  tag {
    key    = "golden-signal"
    values = ["latency"]
  }
}

resource "newrelic_entity_tags" "tag_metric_service_low_throughput" {
  for_each = local.metric_alerts
  guid     = newrelic_nrql_alert_condition.service_low_throughput[each.key].entity_guid

  tag {
    key    = "data-type"
    values = ["metric"]
  }
  tag {
    key    = "golden-signal"
    values = ["throughput"]
  }
}

resource "newrelic_entity_tags" "tag_metric_service_high_throughput" {
  for_each = local.metric_alerts
  guid     = newrelic_nrql_alert_condition.service_high_throughput[each.key].entity_guid


  tag {
    key    = "data-type"
    values = ["metric"]
  }
  tag {
    key    = "golden-signal"
    values = ["throughput"]
  }
}
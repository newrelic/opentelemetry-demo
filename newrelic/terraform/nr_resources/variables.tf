# Provider configuration variables
variable "newrelic_api_key" {
  description = "New Relic User API Key"
  type        = string
  sensitive   = true
}

variable "newrelic_region" {
  description = "New Relic region (US, EU, or JP)"
  type        = string
  default     = "US"

  validation {
    condition     = contains(["US", "EU", "JP"], upper(var.newrelic_region))
    error_message = "Region must be 'US', 'EU', or 'JP'."
  }
}

# Module variables
variable "newrelic_account_id" {
  description = "The New Relic account ID where the OpenTelemetry Demo is deployed"
  type        = string
}

variable "web_app_name" {
  description = "Name of the frontend web application in New Relic"
  type        = string
  default     = "frontend"
}

##
## Whether or not Service low throughput alerts are enabled.
## By default this is off as it can be noisy for a gameday environment.
##
variable "low_throughput_alert_enabled" {
  description = "Whether the low throughput alert is enabled"
  type        = bool
  default     = false
}

variable "kafka_consumer_lag_threshold" {
  description = "Consumer lag (messages) above which the Kafka consumer-lag alert fires"
  type        = number
  default     = 100
}

variable "kafka_producer_rate_threshold" {
  description = "Orders-topic production rate (messages/min) above which the Kafka producer-spike alert fires"
  type        = number
  default     = 60
}

variable "postgres_exclusive_lock_threshold" {
  description = "Number of AccessExclusiveLock locks on astronomy_db above which the PostgreSQL lock-contention alert fires"
  type        = number
  default     = 0
}

variable "node_cpu_threshold" {
  description = "Node CPU busy percent (100 minus idle, from host metrics) above which the node CPU alert fires"
  type        = number
  default     = 85
}

variable "kafka_dead_consumer_members_threshold" {
  description = "Member count below which the Kafka dead-consumer alert fires"
  type        = number
  default     = 1
}


##
## Default timing and fill values for alert conditions. Used for every entry
## that does not set its own value in the alert catalogue or the thresholds below.
##
variable "alert_defaults" {
  description = "Default timing and fill values for alert conditions"
  type = object({
    threshold_duration           = optional(number, 60)
    threshold_occurrences        = optional(string, "at_least_once")
    aggregation_window           = optional(number, 30)
    aggregation_delay            = optional(number, 30)
    fill_option                  = optional(string, "last_value")
    expiration_duration          = optional(number, 300)
    violation_time_limit_seconds = optional(number, 259200)
  })
  default = {}
}

##
## Per-service overrides for the metric alert catalogue in main.tf locals, keyed by service_name.
## Only set the fields to change; unset fields keep the catalogue value.
##
variable "metric_alert_thresholds" {
  description = "Per-service overrides for the metric alert catalogue, keyed by service_name"
  type = map(object({
    throughput_lower_threshold = optional(number)
    throughput_upper_threshold = optional(number)
    latency_threshold          = optional(number)
    error_rate_threshold       = optional(number)
    threshold_duration         = optional(number)
    threshold_occurrences      = optional(string)
    aggregation_window         = optional(number)
    fill_option                = optional(string)
    expiration_duration        = optional(number)
  }))
  default = {}
}

##
## Per-service overrides for the span alert catalogue in main.tf locals, keyed by service_name.
## Only set the fields to change; unset fields keep the catalogue value.
##
variable "span_alert_thresholds" {
  description = "Per-service overrides for the span alert catalogue, keyed by service_name"
  type = map(object({
    throughput_lower_threshold = optional(number)
    throughput_upper_threshold = optional(number)
    latency_threshold          = optional(number)
    error_percent_threshold    = optional(number)
    threshold_duration         = optional(number)
    threshold_occurrences      = optional(string)
    aggregation_window         = optional(number)
    fill_option                = optional(string)
    expiration_duration        = optional(number)
  }))
  default = {}
}

provider "newrelic" {
  api_key    = var.newrelic_api_key
  account_id = var.newrelic_account_id
  region     = upper(var.newrelic_region)
}

## Reusable variables
locals {
  web_title_template = "{{tags.appName}} [{{conditionName}}] {{priority}}"

  # Ensures every catalogue entry has the optional attributes; null means "use the resource's fallback".
  alert_optional_fields = {
    threshold_duration    = null
    threshold_occurrences = null
    aggregation_window    = null
    fill_option           = null
    expiration_duration   = null
  }

  metric_services = {
    ad = {
      service_name               = "ad"
      service_title_name         = "Ad Service"
      throughput_lower_threshold = 100
      throughput_upper_threshold = 400
      latency_threshold          = 10
      error_rate_threshold       = 0.01
    }
    cart = {
      service_name               = "cart"
      service_title_name         = "Cart Service"
      throughput_lower_threshold = 300
      throughput_upper_threshold = 600
      latency_threshold          = 50
      error_rate_threshold       = 0.01
    }
    checkout = {
      service_name               = "checkout"
      service_title_name         = "Checkout Service"
      throughput_lower_threshold = 1
      throughput_upper_threshold = 30
      latency_threshold          = 1000
      error_rate_threshold       = 0.55
    }
    frontend = {
      service_name               = "frontend"
      service_title_name         = "Frontend Service"
      throughput_lower_threshold = 1000
      throughput_upper_threshold = 4000
      latency_threshold          = 50
      error_rate_threshold       = 0.1
    }
    "product-catalog" = {
      service_name               = "product-catalog"
      service_title_name         = "Product Catalog Service"
      throughput_lower_threshold = 150
      throughput_upper_threshold = 600
      latency_threshold          = 50
      error_rate_threshold       = 0.1
    }
    shipping = {
      service_name               = "shipping"
      service_title_name         = "Shipping Service"
      throughput_lower_threshold = 15000
      throughput_upper_threshold = 25000
      latency_threshold          = 2000
      error_rate_threshold       = 0.1
    }
  }

  span_services = {
    accounting = {
      service_name               = "accounting"
      service_title_name         = "Accounting Service"
      throughput_lower_threshold = 0
      throughput_upper_threshold = 200
      latency_threshold          = 150000
      error_percent_threshold    = 20
    }
    currency = {
      service_name               = "currency"
      service_title_name         = "Currency Service"
      throughput_lower_threshold = 50
      throughput_upper_threshold = 300
      latency_threshold          = 50
      error_percent_threshold    = 0.1
    }
    email = {
      service_name               = "email"
      service_title_name         = "Email Service"
      throughput_lower_threshold = 0
      throughput_upper_threshold = 100
      latency_threshold          = 250
      error_percent_threshold    = 0.1
    }
    "fraud-detection" = {
      service_name               = "fraud-detection"
      service_title_name         = "Fraud Detection Service"
      throughput_lower_threshold = 0
      throughput_upper_threshold = 50
      latency_threshold          = 700000
      error_percent_threshold    = 30
    }
    "frontend-proxy" = {
      service_name               = "frontend-proxy"
      service_title_name         = "Frontend Proxy Service"
      throughput_lower_threshold = 4000
      throughput_upper_threshold = 10000
      latency_threshold          = 3000
      error_percent_threshold    = 5
    }
    "image-provider" = {
      service_name               = "image-provider"
      service_title_name         = "Image Provider Service"
      throughput_lower_threshold = 200
      throughput_upper_threshold = 800
      latency_threshold          = 10
      error_percent_threshold    = 0.01
    }
    payment = {
      service_name               = "payment"
      service_title_name         = "Payment Service"
      throughput_lower_threshold = 40
      throughput_upper_threshold = 160
      latency_threshold          = 600
      error_percent_threshold    = 10
    }
    "product-reviews" = {
      service_name               = "product-reviews"
      service_title_name         = "Product Reviews Service"
      throughput_lower_threshold = 0
      throughput_upper_threshold = 5
      latency_threshold          = 80000
      error_percent_threshold    = 100
    }
    quote = {
      service_name               = "quote"
      service_title_name         = "Quote Service"
      throughput_lower_threshold = 1
      throughput_upper_threshold = 100
      latency_threshold          = 50
      error_percent_threshold    = 1
    }
    recommendation = {
      service_name               = "recommendation"
      service_title_name         = "Recommendation Service"
      throughput_lower_threshold = 100
      throughput_upper_threshold = 800
      latency_threshold          = 20
      error_percent_threshold    = 1
    }
    agent = {
      service_name               = "agent"
      service_title_name         = "Agent Service"
      throughput_lower_threshold = 0
      throughput_upper_threshold = 200
      latency_threshold          = 5000
      error_percent_threshold    = 5
    }
  }

  metric_alerts = {
    for k, v in local.metric_services : k => merge(local.alert_optional_fields, v, { for f, val in try(var.metric_alert_thresholds[k], {}) : f => val if val != null })
  }
  span_alerts = {
    for k, v in local.span_services : k => merge(local.alert_optional_fields, v, { for f, val in try(var.span_alert_thresholds[k], {}) : f => val if val != null })
  }
}

check "alert_threshold_keys" {
  assert {
    condition     = length(setsubtract(keys(var.span_alert_thresholds), keys(local.span_services))) == 0
    error_message = "Unknown span_alert_thresholds keys: ${join(", ", setsubtract(keys(var.span_alert_thresholds), keys(local.span_services)))}. Use a service name from span_services."
  }
  assert {
    condition     = length(setsubtract(keys(var.metric_alert_thresholds), keys(local.metric_services))) == 0
    error_message = "Unknown metric_alert_thresholds keys: ${join(", ", setsubtract(keys(var.metric_alert_thresholds), keys(local.metric_services)))}. Use a service name from metric_services."
  }
}

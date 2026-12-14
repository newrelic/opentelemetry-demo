## Renames for_each keys from keyN to service_name so existing conditions and tags are moved, not recreated.
moved {
  from = newrelic_nrql_alert_condition.service_low_throughput["key1"]
  to   = newrelic_nrql_alert_condition.service_low_throughput["ad"]
}
moved {
  from = newrelic_nrql_alert_condition.service_high_throughput["key1"]
  to   = newrelic_nrql_alert_condition.service_high_throughput["ad"]
}
moved {
  from = newrelic_nrql_alert_condition.service_latency["key1"]
  to   = newrelic_nrql_alert_condition.service_latency["ad"]
}
moved {
  from = newrelic_nrql_alert_condition.service_error_rate["key1"]
  to   = newrelic_nrql_alert_condition.service_error_rate["ad"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_low_throughput["key1"]
  to   = newrelic_entity_tags.tag_metric_service_low_throughput["ad"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_high_throughput["key1"]
  to   = newrelic_entity_tags.tag_metric_service_high_throughput["ad"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_latency["key1"]
  to   = newrelic_entity_tags.tag_metric_service_latency["ad"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_error_rate["key1"]
  to   = newrelic_entity_tags.tag_metric_service_error_rate["ad"]
}
moved {
  from = newrelic_nrql_alert_condition.service_low_throughput["key2"]
  to   = newrelic_nrql_alert_condition.service_low_throughput["cart"]
}
moved {
  from = newrelic_nrql_alert_condition.service_high_throughput["key2"]
  to   = newrelic_nrql_alert_condition.service_high_throughput["cart"]
}
moved {
  from = newrelic_nrql_alert_condition.service_latency["key2"]
  to   = newrelic_nrql_alert_condition.service_latency["cart"]
}
moved {
  from = newrelic_nrql_alert_condition.service_error_rate["key2"]
  to   = newrelic_nrql_alert_condition.service_error_rate["cart"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_low_throughput["key2"]
  to   = newrelic_entity_tags.tag_metric_service_low_throughput["cart"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_high_throughput["key2"]
  to   = newrelic_entity_tags.tag_metric_service_high_throughput["cart"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_latency["key2"]
  to   = newrelic_entity_tags.tag_metric_service_latency["cart"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_error_rate["key2"]
  to   = newrelic_entity_tags.tag_metric_service_error_rate["cart"]
}
moved {
  from = newrelic_nrql_alert_condition.service_low_throughput["key3"]
  to   = newrelic_nrql_alert_condition.service_low_throughput["checkout"]
}
moved {
  from = newrelic_nrql_alert_condition.service_high_throughput["key3"]
  to   = newrelic_nrql_alert_condition.service_high_throughput["checkout"]
}
moved {
  from = newrelic_nrql_alert_condition.service_latency["key3"]
  to   = newrelic_nrql_alert_condition.service_latency["checkout"]
}
moved {
  from = newrelic_nrql_alert_condition.service_error_rate["key3"]
  to   = newrelic_nrql_alert_condition.service_error_rate["checkout"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_low_throughput["key3"]
  to   = newrelic_entity_tags.tag_metric_service_low_throughput["checkout"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_high_throughput["key3"]
  to   = newrelic_entity_tags.tag_metric_service_high_throughput["checkout"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_latency["key3"]
  to   = newrelic_entity_tags.tag_metric_service_latency["checkout"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_error_rate["key3"]
  to   = newrelic_entity_tags.tag_metric_service_error_rate["checkout"]
}
moved {
  from = newrelic_nrql_alert_condition.service_low_throughput["key4"]
  to   = newrelic_nrql_alert_condition.service_low_throughput["frontend"]
}
moved {
  from = newrelic_nrql_alert_condition.service_high_throughput["key4"]
  to   = newrelic_nrql_alert_condition.service_high_throughput["frontend"]
}
moved {
  from = newrelic_nrql_alert_condition.service_latency["key4"]
  to   = newrelic_nrql_alert_condition.service_latency["frontend"]
}
moved {
  from = newrelic_nrql_alert_condition.service_error_rate["key4"]
  to   = newrelic_nrql_alert_condition.service_error_rate["frontend"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_low_throughput["key4"]
  to   = newrelic_entity_tags.tag_metric_service_low_throughput["frontend"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_high_throughput["key4"]
  to   = newrelic_entity_tags.tag_metric_service_high_throughput["frontend"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_latency["key4"]
  to   = newrelic_entity_tags.tag_metric_service_latency["frontend"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_error_rate["key4"]
  to   = newrelic_entity_tags.tag_metric_service_error_rate["frontend"]
}
moved {
  from = newrelic_nrql_alert_condition.service_low_throughput["key5"]
  to   = newrelic_nrql_alert_condition.service_low_throughput["product-catalog"]
}
moved {
  from = newrelic_nrql_alert_condition.service_high_throughput["key5"]
  to   = newrelic_nrql_alert_condition.service_high_throughput["product-catalog"]
}
moved {
  from = newrelic_nrql_alert_condition.service_latency["key5"]
  to   = newrelic_nrql_alert_condition.service_latency["product-catalog"]
}
moved {
  from = newrelic_nrql_alert_condition.service_error_rate["key5"]
  to   = newrelic_nrql_alert_condition.service_error_rate["product-catalog"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_low_throughput["key5"]
  to   = newrelic_entity_tags.tag_metric_service_low_throughput["product-catalog"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_high_throughput["key5"]
  to   = newrelic_entity_tags.tag_metric_service_high_throughput["product-catalog"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_latency["key5"]
  to   = newrelic_entity_tags.tag_metric_service_latency["product-catalog"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_error_rate["key5"]
  to   = newrelic_entity_tags.tag_metric_service_error_rate["product-catalog"]
}
moved {
  from = newrelic_nrql_alert_condition.service_low_throughput["key6"]
  to   = newrelic_nrql_alert_condition.service_low_throughput["shipping"]
}
moved {
  from = newrelic_nrql_alert_condition.service_high_throughput["key6"]
  to   = newrelic_nrql_alert_condition.service_high_throughput["shipping"]
}
moved {
  from = newrelic_nrql_alert_condition.service_latency["key6"]
  to   = newrelic_nrql_alert_condition.service_latency["shipping"]
}
moved {
  from = newrelic_nrql_alert_condition.service_error_rate["key6"]
  to   = newrelic_nrql_alert_condition.service_error_rate["shipping"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_low_throughput["key6"]
  to   = newrelic_entity_tags.tag_metric_service_low_throughput["shipping"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_high_throughput["key6"]
  to   = newrelic_entity_tags.tag_metric_service_high_throughput["shipping"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_latency["key6"]
  to   = newrelic_entity_tags.tag_metric_service_latency["shipping"]
}
moved {
  from = newrelic_entity_tags.tag_metric_service_error_rate["key6"]
  to   = newrelic_entity_tags.tag_metric_service_error_rate["shipping"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key1"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["accounting"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key1"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["accounting"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key1"]
  to   = newrelic_nrql_alert_condition.span_service_latency["accounting"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key1"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["accounting"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key1"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["accounting"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key1"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["accounting"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key1"]
  to   = newrelic_entity_tags.tag_span_service_latency["accounting"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key1"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["accounting"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key2"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["currency"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key2"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["currency"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key2"]
  to   = newrelic_nrql_alert_condition.span_service_latency["currency"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key2"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["currency"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key2"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["currency"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key2"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["currency"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key2"]
  to   = newrelic_entity_tags.tag_span_service_latency["currency"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key2"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["currency"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key3"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["email"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key3"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["email"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key3"]
  to   = newrelic_nrql_alert_condition.span_service_latency["email"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key3"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["email"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key3"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["email"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key3"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["email"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key3"]
  to   = newrelic_entity_tags.tag_span_service_latency["email"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key3"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["email"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key4"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["fraud-detection"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key4"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["fraud-detection"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key4"]
  to   = newrelic_nrql_alert_condition.span_service_latency["fraud-detection"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key4"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["fraud-detection"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key4"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["fraud-detection"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key4"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["fraud-detection"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key4"]
  to   = newrelic_entity_tags.tag_span_service_latency["fraud-detection"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key4"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["fraud-detection"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key5"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["frontend-proxy"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key5"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["frontend-proxy"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key5"]
  to   = newrelic_nrql_alert_condition.span_service_latency["frontend-proxy"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key5"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["frontend-proxy"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key5"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["frontend-proxy"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key5"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["frontend-proxy"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key5"]
  to   = newrelic_entity_tags.tag_span_service_latency["frontend-proxy"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key5"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["frontend-proxy"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key6"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["image-provider"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key6"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["image-provider"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key6"]
  to   = newrelic_nrql_alert_condition.span_service_latency["image-provider"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key6"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["image-provider"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key6"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["image-provider"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key6"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["image-provider"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key6"]
  to   = newrelic_entity_tags.tag_span_service_latency["image-provider"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key6"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["image-provider"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key7"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["payment"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key7"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["payment"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key7"]
  to   = newrelic_nrql_alert_condition.span_service_latency["payment"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key7"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["payment"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key7"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["payment"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key7"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["payment"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key7"]
  to   = newrelic_entity_tags.tag_span_service_latency["payment"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key7"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["payment"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key8"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["product-reviews"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key8"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["product-reviews"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key8"]
  to   = newrelic_nrql_alert_condition.span_service_latency["product-reviews"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key8"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["product-reviews"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key8"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["product-reviews"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key8"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["product-reviews"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key8"]
  to   = newrelic_entity_tags.tag_span_service_latency["product-reviews"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key8"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["product-reviews"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key9"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["quote"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key9"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["quote"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key9"]
  to   = newrelic_nrql_alert_condition.span_service_latency["quote"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key9"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["quote"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key9"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["quote"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key9"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["quote"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key9"]
  to   = newrelic_entity_tags.tag_span_service_latency["quote"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key9"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["quote"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key10"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["recommendation"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key10"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["recommendation"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key10"]
  to   = newrelic_nrql_alert_condition.span_service_latency["recommendation"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key10"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["recommendation"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key10"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["recommendation"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key10"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["recommendation"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key10"]
  to   = newrelic_entity_tags.tag_span_service_latency["recommendation"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key10"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["recommendation"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_low_throughput["key11"]
  to   = newrelic_nrql_alert_condition.span_service_low_throughput["agent"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_high_throughput["key11"]
  to   = newrelic_nrql_alert_condition.span_service_high_throughput["agent"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_latency["key11"]
  to   = newrelic_nrql_alert_condition.span_service_latency["agent"]
}
moved {
  from = newrelic_nrql_alert_condition.span_service_error_percent["key11"]
  to   = newrelic_nrql_alert_condition.span_service_error_percent["agent"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_low_throughput["key11"]
  to   = newrelic_entity_tags.tag_span_service_low_throughput["agent"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_high_throughput["key11"]
  to   = newrelic_entity_tags.tag_span_service_high_throughput["agent"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_latency["key11"]
  to   = newrelic_entity_tags.tag_span_service_latency["agent"]
}
moved {
  from = newrelic_entity_tags.tag_span_service_error_rate["key11"]
  to   = newrelic_entity_tags.tag_span_service_error_rate["agent"]
}

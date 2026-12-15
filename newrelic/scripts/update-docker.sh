#!/usr/bin/env bash
# -----------------------------------------------------------------------------
# update-docker.sh
#
# Purpose:
#   Updates the Docker Compose configuration for the OpenTelemetry Demo
#   by copying, modifying, and customizing the original file for New Relic
#   compatibility.
#
# How to run:
#   ./update-docker.sh
#   (Run from the newrelic/scripts directory)
#
# Dependencies:
#   - Docker
#   - yq (YAML processor)
#   - Access to the project source and Docker Compose files
# -----------------------------------------------------------------------------
set -euo pipefail

source "$(dirname "$0")/common.sh"
check_tool_installed docker
check_tool_installed yq

# Merge upstream's core/full/observability compose files into one, since NR always
# runs the full stack. yq eval-all deep-merges without resolving ${VAR} interpolation.
yq eval-all 'select(fileIndex==0) * select(fileIndex==1) * select(fileIndex==2) * select(fileIndex==3)' \
  "${DOCKER_COMPOSE_SOURCE_PATHS[@]}" > "$NR_DOCKER_COMPOSE_PATH"

yq eval -i '(.services[] | select(.build.context == "./") | .build.context) = "../../"' "$NR_DOCKER_COMPOSE_PATH"

# yq's deep merge replaces lists, so overlay files drop the base environment lists; union them by variable name, later files win.
# shellcheck disable=SC2016
F0="${DOCKER_COMPOSE_SOURCE_PATHS[0]}" F1="${DOCKER_COMPOSE_SOURCE_PATHS[1]}" F2="${DOCKER_COMPOSE_SOURCE_PATHS[2]}" F3="${DOCKER_COMPOSE_SOURCE_PATHS[3]}" \
  yq eval -i '[load(strenv(F0)), load(strenv(F1)), load(strenv(F2)), load(strenv(F3))] as $d | .services |= with_entries(.key as $s | ([$d[].services[$s].environment // []] | flatten | reverse | unique_by(split("=")[0]) | reverse) as $e | if ($e | length) > 0 then .value.environment = $e else . end)' "$NR_DOCKER_COMPOSE_PATH"

# delete containers that are not required
yq eval -i 'del(.services.grafana)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.jaeger)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.prometheus)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.opensearch)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.frontendTests)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.traceBasedTests)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.tracetest-server)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.tracetest-postgres)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.frontend-proxy.depends_on.jaeger)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.frontend-proxy.depends_on.grafana)' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i 'del(.services.otel-collector.depends_on)' "$NR_DOCKER_COMPOSE_PATH"

# add environment variables required by the OpenTelemetry Collector
# Single quotes required below: ${...} are yq template variables, not shell variables.
# shellcheck disable=SC2016
yq eval -i '.services.otel-collector.environment += [ "NEW_RELIC_LICENSE_KEY=${NEW_RELIC_LICENSE_KEY}" ]' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i '.services.otel-collector.environment += [ "NEW_RELIC_OTLP_ENDPOINT" ]' "$NR_DOCKER_COMPOSE_PATH"

CONTRIB_VERSION=$(yq '.images.collector.tag' "$NR_K8S_VALUES_PATH")
if [[ "$CONTRIB_VERSION" == "null" ]] || [[ -z "$CONTRIB_VERSION" ]]; then
  echo "Error: could not read collector tag from $NR_K8S_VALUES_PATH"
  exit 1
fi
CONTRIB_VERSION="$CONTRIB_VERSION" yq eval -i '.services.otel-collector.image = "ghcr.io/open-telemetry/opentelemetry-collector-releases/opentelemetry-collector-contrib:" + strenv(CONTRIB_VERSION)' "$NR_DOCKER_COMPOSE_PATH"

yq eval -i '.services.otel-collector.environment += [ "KAFKA_ADDR" ]' "$NR_DOCKER_COMPOSE_PATH"
# shellcheck disable=SC2016
yq eval -i '.services.otel-collector.environment += [ "KAFKA_CLUSTER_NAME=${KAFKA_CLUSTER_NAME:-otel-demo-kafka}" ]' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i '.services.otel-collector.environment += [ "OTEL_COLLECTOR_HOST", "OTEL_COLLECTOR_PORT_HTTP", "AD_PROMETHEUS_PORT" ]' "$NR_DOCKER_COMPOSE_PATH"

# update the command used to launch the collector to point to the NR-specific config
yq eval -i '.services.otel-collector.command[0] = "--config=/etc/otelcol-config.yml" ' "$NR_DOCKER_COMPOSE_PATH"
# Regex: drops the upstream full, observability and extras config args, whose files are not mounted in this setup.
yq eval -i 'del(.services.otel-collector.command[] | select(test("otelcol-config-(full|observability|extras)")))' "$NR_DOCKER_COMPOSE_PATH"

# shellcheck disable=SC2016
yq eval -i '.services.otel-collector.volumes = [ "${HOST_FILESYSTEM:-/}:/hostfs:ro", "${DOCKER_SOCK:-/var/run/docker.sock}:/var/run/docker.sock:ro", "../docker/config/otel-config-docker.yaml:/etc/otelcol-config.yml", "./logs:/logs", "./checkpoint:/checkpoint" ]' "$NR_DOCKER_COMPOSE_PATH"
# shellcheck disable=SC2016
yq eval -i '.services.flagd.volumes = [ "${SRC_DIR:-../../src}/flagd:/etc/flagd" ]' "$NR_DOCKER_COMPOSE_PATH"
# shellcheck disable=SC2016
yq eval -i '.services.flagd-ui.volumes = [ "${SRC_DIR:-../../src}/flagd:/app/data" ]' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i '.services.ad.volumes = [ "../../otel-config.yml:/otel-config.yml" ]' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i '.services.astronomy-db.volumes = [ "../../src/postgresql/init.sql:/docker-entrypoint-initdb.d/init.sql" ]' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i '.services.agent.volumes = [ "../../src/agent/fixtures:/app/fixtures" ]' "$NR_DOCKER_COMPOSE_PATH"

# add ports used by the OpenTelemetry Collector
yq eval -i '.services.otel-collector.ports += [ "8888" ]' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i '.services.otel-collector.ports += [ "13133" ]' "$NR_DOCKER_COMPOSE_PATH"

# Kafka broker: custom JMX rules and G1 collector from the New Relic self-hosted Kafka docs, plus the
# broker.id and kafka.cluster.name resource attributes that create the Kafka broker entity.
# Single quotes required below: ${...} are yq template variables, not shell variables.
# shellcheck disable=SC2016
yq eval -i '.services.kafka.environment += [ "KAFKA_NODE_ID=${KAFKA_NODE_ID:-1}", "KAFKA_OPTS=-javaagent:/tmp/opentelemetry-javaagent.jar -XX:+UseG1GC -Dotel.jmx.enabled=true -Dotel.jmx.config=/etc/kafka/jmx-custom-config.yaml -Dotel.instrumentation.runtime-telemetry.enabled=false" ]' "$NR_DOCKER_COMPOSE_PATH"
# shellcheck disable=SC2016
yq eval -i 'with(.services.kafka.environment[] | select(test("^OTEL_RESOURCE_ATTRIBUTES=")); . += ",kafka.cluster.name=${KAFKA_CLUSTER_NAME:-otel-demo-kafka},broker.id=${KAFKA_NODE_ID:-1}")' "$NR_DOCKER_COMPOSE_PATH"
yq eval -i '.services.kafka.volumes = [ "../docker/config/kafka-jmx-custom-config.yaml:/etc/kafka/jmx-custom-config.yaml:ro" ]' "$NR_DOCKER_COMPOSE_PATH"

# Kafka consumer: kafka.cluster.name resource attribute and producer propagation, as in the docs' Java app setup
yq eval -i '.services.fraud-detection.environment += [ "OTEL_INSTRUMENTATION_KAFKA_PRODUCER_PROPAGATION_ENABLED=true" ]' "$NR_DOCKER_COMPOSE_PATH"
# shellcheck disable=SC2016
yq eval -i 'with(.services.fraud-detection.environment[] | select(test("^OTEL_RESOURCE_ATTRIBUTES=")); . += ",kafka.cluster.name=${KAFKA_CLUSTER_NAME:-otel-demo-kafka}")' "$NR_DOCKER_COMPOSE_PATH"

echo "Completed updating ./docker/docker-compose.yml for the OpenTelemetry demo app!"

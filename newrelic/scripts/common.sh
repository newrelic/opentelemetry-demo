#!/bin/bash
set -euo pipefail

# General variables
SCRIPT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" &> /dev/null && pwd)
SRC_DIR=${SRC_DIR:-"$SCRIPT_DIR/../../src"} #.env.override
TS=$(date +"%Y%m%d_%H%M%S")
TS_FULL=$(date +"%Y-%m-%d %H:%M:%S")

# Kubernetes variables
# Chart versions live in k8s/chart-versions.yaml, which the CLI also reads.
CHART_VERSIONS_PATH=${CHART_VERSIONS_PATH:-"$SCRIPT_DIR/../k8s/chart-versions.yaml"}
# Regex: prints the quoted value of the given top-level key.
read_chart_version() {
  sed -n "s/^$1: \"\(.*\)\"$/\1/p" "$CHART_VERSIONS_PATH"
}
OTEL_DEMO_CHART_VERSION=$(read_chart_version otelDemoChartVersion)
NR_K8S_CHART_VERSION=$(read_chart_version nrK8sChartVersion)
if [[ -z "$OTEL_DEMO_CHART_VERSION" || -z "$NR_K8S_CHART_VERSION" ]]; then
  echo "Error: $CHART_VERSIONS_PATH must set otelDemoChartVersion and nrK8sChartVersion."
  exit 1
fi
OTEL_DEMO_VALUES_PATH=${OTEL_DEMO_VALUES_PATH:-"$SCRIPT_DIR/../k8s/helm/opentelemetry-demo.yaml"}
OTEL_DEMO_RENDER_PATH=${OTEL_DEMO_RENDER_PATH:-"$SCRIPT_DIR/../k8s/rendered/opentelemetry-demo.yaml"}
NR_K8S_VALUES_PATH=${NR_K8S_VALUES_PATH:-"$SCRIPT_DIR/../k8s/helm/nr-k8s-otel-collector.yaml"}
NR_K8S_RENDER_PATH=${NR_K8S_RENDER_PATH:-"$SCRIPT_DIR/../k8s/rendered/nr-k8s-otel-collector.yaml"}

# Docker variables
# Upstream v3.0.0 split the old monolithic docker-compose.yml into these layered
# files; NR's compose always runs the full stack, so update-docker.sh merges all three.
DOCKER_COMPOSE_SOURCE_PATHS=(
  "$SCRIPT_DIR/../../compose.yaml"
  "$SCRIPT_DIR/../../compose.full.yaml"
  "$SCRIPT_DIR/../../compose.observability.yaml"
  "$SCRIPT_DIR/../../compose.agent.yaml"
)
NR_DOCKER_COMPOSE_PATH=${NR_DOCKER_COMPOSE_PATH:-"$SCRIPT_DIR/../docker/docker-compose.yml"}

# Tracks the last upstream tag merge-upstream.sh successfully synced with.
# This repo only allows squash merges, which drop the second parent of a
# merge commit, so git ancestry (rev-list main..upstream) can't be trusted
# to detect "already synced" - a committed marker file survives squashing
# since it's just file content, not commit graph structure.
UPSTREAM_SYNC_TAG_PATH=${UPSTREAM_SYNC_TAG_PATH:-"$SCRIPT_DIR/.upstream-sync-tag"}

# Check if required tools are installed and error out if not
check_tool_installed() {
    if ! command -v "$1" &> /dev/null; then
        echo "Error: $1 is not installed or not in PATH."
        exit 1
    fi
}

# Check if a file exists and error out if not
check_file_exists() {
    if [ ! -f "$1" ]; then
        echo "Error: File $1 does not exist."
        exit 1
    fi
}

# Ensure Helm repository is added and updated
ensure_helm_repo() {
  local repo_name=$1
  local repo_url=$2
  if [[ $(helm repo list) == *"$repo_name"* ]]; then
    echo "Helm repository '$repo_name' is already added."
  else
    helm repo add "$repo_name" "$repo_url"
  fi
  if ! helm repo update "$repo_name"; then
    echo "Error: Failed to update $repo_name Helm repository."
    exit 1
  fi
}

function sed_i() {
  if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS/BSD: needs the empty string argument
    sed -i '' "$@"
  else
    # Linux/GNU: standard -i
    sed -i "$@"
  fi
}

function parse_repo_owner() {
  local origin_repo_url
  origin_repo_url=$(git config --get remote.origin.url)
  local ssh_regex='^git@github.com:([^/]+)/([^.]+)(\.git)?$'
  local https_regex='^https://github.com/([^/]+)/([^.]+)(\.git)?$'

  if [[ $origin_repo_url =~ $ssh_regex ]]; then
    echo "${BASH_REMATCH[1]}"
  elif [[ $origin_repo_url =~ $https_regex ]]; then
    echo "${BASH_REMATCH[1]}"
  else
    echo "unable to parse repository owner from URL: $origin_repo_url"
    exit 1
  fi
}

# Manual installation

The [`nr-otel-demo` CLI](./README.md) is the recommended way to install the demo. This guide lists the commands it runs, for when you can't or don't want to use it. It follows the same steps, with the same files, so what you get is the same.

All paths are relative to the `newrelic/` directory of a clone of this repository. Check out the version of the repository you want to install, as the Helm values, the compose files and the chart versions all come from it.

- [Kubernetes](#kubernetes)
- [Docker](#docker)
- [Browser monitoring](#browser-monitoring)
- [Terraform modules](#terraform-modules)
- [Checking that the demo reports to New Relic](#checking-that-the-demo-reports-to-new-relic)
- [Uninstalling](#uninstalling)

## Kubernetes

You need `kubectl`, `helm` 3.14 or later, and a cluster. The demo is installed with two Helm releases in the `opentelemetry-demo` namespace: the New Relic Kubernetes OpenTelemetry collector (`nr-k8s-otel-collector`) and the OpenTelemetry Demo (`otel-demo`). If you would rather not use Helm, the rendered manifests are in [`k8s/rendered`](./k8s/rendered).

The chart versions are in [`k8s/chart-versions.yaml`](./k8s/chart-versions.yaml), and the values in [`k8s/helm`](./k8s/helm).

1. Set your license key, and the region of your account, `us`, `eu` or `jp`:

   ```bash
   export NEW_RELIC_LICENSE_KEY="<your license key>"
   export NEW_RELIC_REGION=us
   ```

2. Add the Helm repositories:

   ```bash
   helm repo add newrelic https://helm-charts.newrelic.com --force-update
   helm repo add open-telemetry https://open-telemetry.github.io/opentelemetry-helm-charts --force-update
   helm repo update newrelic open-telemetry
   ```

3. Create the namespace and the secret with the license key:

   ```bash
   kubectl create namespace opentelemetry-demo
   kubectl -n opentelemetry-demo create secret generic newrelic-license-key \
     --from-literal=license-key="$NEW_RELIC_LICENSE_KEY"
   ```

4. Install the collector. Use the `nrK8sChartVersion` of `k8s/chart-versions.yaml` as the version:

   ```bash
   helm upgrade --install nr-k8s-otel-collector newrelic/nr-k8s-otel-collector \
     --version "$(sed -n 's/^nrK8sChartVersion: "\(.*\)"$/\1/p' k8s/chart-versions.yaml)" \
     -n opentelemetry-demo \
     -f k8s/helm/nr-k8s-otel-collector.yaml \
     --set global.region="$NEW_RELIC_REGION"
   ```

5. Install the demo. Use the `otelDemoChartVersion` of `k8s/chart-versions.yaml` as the version:

   ```bash
   helm upgrade --install otel-demo open-telemetry/opentelemetry-demo \
     --version "$(sed -n 's/^otelDemoChartVersion: "\(.*\)"$/\1/p' k8s/chart-versions.yaml)" \
     -n opentelemetry-demo \
     -f k8s/helm/opentelemetry-demo.yaml
   ```

6. Wait 2 to 5 minutes for the pods to start and the data to arrive in New Relic, and open the store:

   ```bash
   kubectl -n opentelemetry-demo port-forward svc/frontend-proxy 8080:8080
   ```

   The store is at <http://localhost:8080>.

To apply a change to the values, edit `k8s/helm/opentelemetry-demo.yaml` and run step 5 again. Helm only changes what differs.

### OpenShift

Complete [the OpenShift steps of the OpenTelemetry Demo Helm chart](https://github.com/open-telemetry/opentelemetry-helm-charts/tree/main/charts/opentelemetry-demo#openshift) first. Then add `--set provider=OPEN_SHIFT` to step 4, and `--set serviceAccount.create=false --set serviceAccount.name=opentelemetry-demo` to step 5.

### Browser monitoring on Kubernetes

With a Browser application, see [Browser monitoring](#browser-monitoring), and the variables it sets exported:

1. Create the secret `newrelic-browser` before step 5:

   ```bash
   kubectl -n opentelemetry-demo create secret generic newrelic-browser \
     --from-literal=license-key="$NEW_RELIC_BROWSER_LICENSE_KEY" \
     --from-literal=application-id="$NEW_RELIC_BROWSER_APPLICATION_ID" \
     --from-literal=account-id="$NEW_RELIC_BROWSER_ACCOUNT_ID" \
     --from-literal=trust-key="$NEW_RELIC_BROWSER_TRUST_KEY" \
     --from-literal=agent-id="$NEW_RELIC_BROWSER_AGENT_ID" \
     --from-literal=beacon="$NEW_RELIC_BROWSER_BEACON"
   ```

2. Add these arguments to the `helm upgrade` of step 5:

   ```bash
   -f k8s/helm/nr-browser-agent.yaml \
   --set-file 'components.frontend.mountedConfigMaps[0].data.monkey-patch\.js=browser/monkey-patch.js'
   ```

The values file sets the frontend's variables from that secret, and the script, which is the same as the one for Docker, goes into the frontend's ConfigMap.

## Docker

You need Docker with Compose v2. The demo runs with [`docker/docker-compose.yml`](./docker/docker-compose.yml) and the `.env` and `.env.override` files at the top of the repository.

1. Set your license key and the OTLP endpoint of your region:

   ```bash
   export NEW_RELIC_LICENSE_KEY="<your license key>"
   export NEW_RELIC_OTLP_ENDPOINT=https://otlp.nr-data.net:4318
   ```

   For the EU region, use `https://otlp.eu01.nr-data.net:4318`, and for Japan `https://otlp.jp.nr-data.net:4318`.

2. Start the containers:

   ```bash
   docker compose --env-file ../.env --env-file ../.env.override \
     -f docker/docker-compose.yml \
     up --pull always --force-recreate --remove-orphans --detach
   ```

3. Wait 2 to 5 minutes for the data to arrive in New Relic. The store is at <http://localhost:8080>.

### Browser monitoring on Docker

With a Browser application, see [Browser monitoring](#browser-monitoring), and its variables exported, add its compose file to the command of step 2:

```bash
docker compose --env-file ../.env --env-file ../.env.override \
  -f docker/docker-compose.yml \
  -f docker/docker-compose-browser.yaml \
  up --pull always --force-recreate --remove-orphans --detach
```

## Browser monitoring

A script in the frontend, [`browser/monkey-patch.js`](./browser/monkey-patch.js), injects the New Relic Browser agent, with Session Replay, into its pages. It reads the details of a Browser application from environment variables, and it is the same for Kubernetes and Docker.

| Variable | Description |
| :--- | :--- |
| `NEW_RELIC_BROWSER_LICENSE_KEY` | License key of the Browser application (`licenseKey` of its JavaScript snippet). It is sent to every browser that loads the store |
| `NEW_RELIC_BROWSER_APPLICATION_ID` | ID of the Browser application (`applicationID`) |
| `NEW_RELIC_BROWSER_ACCOUNT_ID` | ID of the account the application is in (`accountID`) |
| `NEW_RELIC_BROWSER_TRUST_KEY` | Trust key of that account (`trustKey`) |
| `NEW_RELIC_BROWSER_AGENT_ID` | Agent ID of the application (`agentID`) |
| `NEW_RELIC_BROWSER_BEACON` | The endpoint the agent reports to. It is `bam.nr-data.net` for the US region, `bam.eu01.nr-data.net` for EU and `bam.jp.nr-data.net` for JP, and the script defaults to the US one |

You can use a Browser application of your own, or create one with the [`nr_browser`](#nr_browser) Terraform module. The module enables Session Replay on the application, which records 10% of the sessions, and all of those with errors. With your own application, Session Replay has to be enabled on it already.

## Terraform modules

The modules in [`terraform`](./terraform) are optional. You can run the demo with a license key you already have.

You need [Terraform](https://www.terraform.io/downloads) 1.9 or later (the `nr_resources` module needs it), `curl` and `jq`, and a New Relic User API key. Set the variables of a module in the usual Terraform ways: `TF_VAR_<name>` environment variables, a `terraform.tfvars` file in the module's directory, or `-var-file`. Terraform asks for the required ones that you don't set. The `.tfvars` files in `terraform/` are ignored by Git. Every module takes `newrelic_api_key`, and `newrelic_region`, which is `US`, `EU` or `JP` and must be the region of your account.

The commands are the same for all of them, with the module's directory as `<module>`:

```bash
terraform -chdir=terraform/<module> init -upgrade
terraform -chdir=terraform/<module> apply
terraform -chdir=terraform/<module> output -raw <output>
terraform -chdir=terraform/<module> destroy
```

### nr_account

[`nr_account`](./terraform/nr_account) creates a sub-account, grants an existing group admin access to it, optionally creates a read-only user, and creates a license key for the sub-account. Its variables are in [`variables.tf`](./terraform/nr_account/variables.tf), and `newrelic_parent_account_id`, `subaccount_name` and `admin_group_name` are required. The read-only user is created only if you set `readonly_user_email`, and then `readonly_user_name` is required too.

The license key can only be created after the sub-account exists and the grant is in place, so apply in two steps:

```bash
terraform -chdir=terraform/nr_account init -upgrade
terraform -chdir=terraform/nr_account apply -target=newrelic_account_management.subaccount
terraform -chdir=terraform/nr_account apply
```

New Relic can take 5 to 10 minutes to apply the grant, and the second `apply` fails with `FORBIDDEN` until it does. Wait, and apply again. Then read the license key and the account ID, and use the key in the installation:

```bash
export NEW_RELIC_LICENSE_KEY="$(terraform -chdir=terraform/nr_account output -raw license_key)"
terraform -chdir=terraform/nr_account output -raw account_id
```

### nr_browser

[`nr_browser`](./terraform/nr_browser) creates a Browser application and its ingest key, and enables Session Replay. It needs `newrelic_account_id`, the account to create it in, and takes `web_app_name`, which is `frontend` by default. After `apply`, export the details for the [Browser variables](#browser-monitoring):

```bash
export NEW_RELIC_BROWSER_LICENSE_KEY="$(terraform -chdir=terraform/nr_browser output -raw browser_license_key)"
JS_CONFIG="$(terraform -chdir=terraform/nr_browser output -raw browser_js_config)"
export NEW_RELIC_BROWSER_APPLICATION_ID="$(echo "$JS_CONFIG" | jq -r '.info.applicationID')"
export NEW_RELIC_BROWSER_ACCOUNT_ID="$(echo "$JS_CONFIG" | jq -r '.loader_config.accountID')"
export NEW_RELIC_BROWSER_TRUST_KEY="$(echo "$JS_CONFIG" | jq -r '.loader_config.trustKey')"
export NEW_RELIC_BROWSER_AGENT_ID="$(echo "$JS_CONFIG" | jq -r '.loader_config.agentID')"
export NEW_RELIC_BROWSER_BEACON=bam.nr-data.net
```

Use the endpoint of your region for `NEW_RELIC_BROWSER_BEACON`, as listed above.

### nr_resources

[`nr_resources`](./terraform/nr_resources) creates alerts and SLOs for the demo. It needs `newrelic_account_id`, the account where the demo reports, and its other variables set thresholds. The SLOs look up the demo's services in New Relic, so run it after the demo is deployed and [reporting data](#checking-that-the-demo-reports-to-new-relic). If Terraform says `no entities found`, wait for the services to report and apply again.

## Checking that the demo reports to New Relic

Wait for the workloads to be ready:

```bash
# Kubernetes
kubectl wait --for=condition=Ready pod --all --field-selector=status.phase!=Succeeded \
  -n opentelemetry-demo --timeout=300s

# Docker
docker compose --env-file ../.env --env-file ../.env.override -f docker/docker-compose.yml ps
```

Then wait a few minutes and run these NRQL queries in the query builder of New Relic. Each one has to return a count above zero, and the last has to return at least 10 services, each with spans:

```sql
FROM Span SELECT count(*) WHERE instrumentation.provider = 'opentelemetry' AND service.namespace = 'opentelemetry-demo' AND entity.name = 'frontend' AND name = 'GET' SINCE 3 minutes ago
FROM Span SELECT count(*) WHERE instrumentation.provider = 'opentelemetry' AND service.namespace = 'opentelemetry-demo' AND entity.name = 'cart' AND name = 'POST /oteldemo.CartService/AddItem' SINCE 3 minutes ago
FROM Span SELECT count(*) WHERE instrumentation.provider = 'opentelemetry' AND service.namespace = 'opentelemetry-demo' AND entity.name = 'product-catalog' AND name = 'oteldemo.ProductCatalogService/GetProduct' SINCE 3 minutes ago
FROM Span SELECT count(*) WHERE instrumentation.provider = 'opentelemetry' AND service.namespace = 'opentelemetry-demo' FACET service.name SINCE 3 minutes ago LIMIT MAX
```

You can also look for the demo's services under `All Entities`, in `Services - OpenTelemetry`.

## Uninstalling

Kubernetes:

```bash
helm uninstall otel-demo -n opentelemetry-demo
helm uninstall nr-k8s-otel-collector -n opentelemetry-demo
kubectl delete namespace opentelemetry-demo
```

Docker, with the same variables and files as when installing, and any value for the license key:

```bash
NEW_RELIC_LICENSE_KEY=unused docker compose --env-file ../.env --env-file ../.env.override \
  -f docker/docker-compose.yml down -v
```

The Terraform modules, in the reverse order of creating them, each with its own variables:

```bash
terraform -chdir=terraform/nr_resources destroy
terraform -chdir=terraform/nr_browser destroy
terraform -chdir=terraform/nr_account destroy
```

Deleting the sub-account deletes everything in it. New Relic doesn't delete a Browser application that reported data in the last 12 hours, so `destroy` of `nr_browser` fails until then. Run it again later.

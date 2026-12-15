<img src="./logo.png" height="130" align="right" alt="Dynatrace logo">

# Steadybit extension-dynatrace

A [Steadybit](https://www.steadybit.com/) extension for [Dynatrace](https://www.dynatrace.com/).

Learn about the capabilities of this extension in
our [Reliability Hub](https://hub.steadybit.com/extension/com.steadybit.extension_dynatrace).

## Configuration

| Environment Variable                       | Helm value                                         | Meaning                                                                                                                                                                                                                                                     | Required | Default                                                   |
|--------------------------------------------|----------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|----------|-----------------------------------------------------------|
| `STEADYBIT_EXTENSION_API_BASE_URL`         | `dynatrace.apiBaseUrl`                             | The Dynatrace API base URL, ending in `/api` and without a trailing slash, like `https://{your-environment-id}.live.dynatrace.com/api` (SaaS) or `https://{your-domain}/e/{your-environment-id}/api` (Managed), see [Dynatrace Managed](#dynatrace-managed) | yes      |                                                           |
| `STEADYBIT_EXTENSION_UI_BASE_URL`          | `dynatrace.uiBaseUrl`                              | The Dynatrace UI base URL, without a trailing slash, like `https://{your-environment-id}.apps.dynatrace.com/ui` (SaaS) or `https://{your-domain}/e/{your-environment-id}` (Managed)                                                                         | yes      |                                                           |
| `STEADYBIT_EXTENSION_UI_PROBLEMS_PATH`     | `dynatrace.uiProblemsPath`                         | The Dynatrace UI path to the problem details page. The extension will render the link to the problems like this `{uiBaseUrl}{uiProblemsPath};pid={problemId}`. The default fits SaaS; Dynatrace Managed needs `/#problems/problemdetails`                   | no       | /apps/dynatrace.classic.problems/#problems/problemdetails |
| `STEADYBIT_EXTENSION_API_TOKEN`            | `dynatrace.apiToken` or `dynatrace.existingSecret` | The Dynatrace [API Token](https://docs.dynatrace.com/docs/dynatrace-api/basics/dynatrace-api-authentication#create-token), see the required scopes below                                                                                                    | yes      |                                                           |
| `STEADYBIT_EXTENSION_INSECURE_SKIP_VERIFY` | `dynatrace.insecureSkipVerify`                     | To not check certificate for on-prem dynatrace installations, see [Importing your own certificates](#importing-your-own-certificates)                                                                                                                       | no       | false                                                     |

Beyond the settings above, this extension supports the configuration common to all Steadybit
extensions:

- [extension-kit](https://github.com/steadybit/extension-kit#environment-variables) — HTTP and
  health ports, TLS and mutual TLS, unix domain socket, logging, and pprof.
- [Target Filtering](https://github.com/steadybit/discovery-kit/blob/main/docs/target-filtering.md) —
  stop the extension reporting targets you do not want.
- [Group Matching](https://github.com/steadybit/discovery-kit/blob/main/docs/target-enrichment.md#group-matching) —
  tag discovered targets with a group, so enrichment rules only match within it.

When installed as linux package this configuration is in`/etc/steadybit/extension-dynatrace`.

## Dynatrace Managed

For a Dynatrace Managed (on-premises) installation every URL contains the environment, `/e/{your-environment-id}`:

| Helm value                 | Dynatrace Managed                                      |
|----------------------------|--------------------------------------------------------|
| `dynatrace.apiBaseUrl`     | `https://{your-domain}/e/{your-environment-id}/api`    |
| `dynatrace.uiBaseUrl`      | `https://{your-domain}/e/{your-environment-id}`        |
| `dynatrace.uiProblemsPath` | `/#problems/problemdetails`                            |

- If the API is reached through an Environment ActiveGate, the API base URL is
  `https://{your-activegate}:9999/e/{your-environment-id}/api`.
- The API base URL ends in `/api`, not `/api/v2`: the extension appends the `/v2/...` paths itself.
  Leave off the trailing slash of both base URLs, it would end up doubled in every request and link.
- The default `uiProblemsPath` points to the Dynatrace SaaS apps, which do not exist in Managed. Without
  overriding it, the experiments still work but the links to problems are broken. To check the value, open a
  problem in the Dynatrace UI: its URL is `{uiBaseUrl}{uiProblemsPath};pid={problemId}`.
- A Managed installation often uses a certificate from an internal CA, see
  [Importing your own certificates](#importing-your-own-certificates).

## Dynatrace permissions

The extension requires the following scopes:
- `entities.read`
- `events.ingest`
- `settings.write` (if you want to use the "Create Maintenance Window" action)
- `problems.read` (if you want to use the "Check Problem" action)

## Installation

### Kubernetes

Detailed information about agent and extension installation in kubernetes can also be found in
our [documentation](https://docs.steadybit.com/install-and-configure/install-agent/install-on-kubernetes).

#### Recommended (via agent helm chart)

All extensions provide a helm chart that is also integrated in the
[helm-chart](https://github.com/steadybit/helm-charts/tree/main/charts/steadybit-agent) of the agent.

You must provide additional values to activate this extension.

```
--set extension-dynatrace.enabled=true \
--set extension-dynatrace.dynatrace.apiBaseUrl={{YOUR_API_BASE_URL}} \
--set extension-dynatrace.dynatrace.uiBaseUrl={{YOUR_UI_BASE_URL}} \
--set extension-dynatrace.dynatrace.apiToken={{YOUR_API_TOKEN}} \
--set extension-dynatrace.dynatrace.insecureSkipVerify=false \
```

Additional configuration options can be found in
the [helm-chart](https://github.com/steadybit/extension-dynatrace/blob/main/charts/steadybit-extension-dynatrace/values.yaml) of the
extension.

#### Alternative (via own helm chart)

If you need more control, you can install the extension via its
dedicated [helm-chart](https://github.com/steadybit/extension-dynatrace/blob/main/charts/steadybit-extension-dynatrace).

```bash
helm repo add steadybit-extension-dynatrace https://steadybit.github.io/extension-dynatrace
helm repo update
helm upgrade steadybit-extension-dynatrace \
  --install \
  --wait \
  --timeout 5m0s \
  --create-namespace \
  --namespace steadybit-agent \
  --set dynatrace.apiBaseUrl={{YOUR_API_BASE_URL}} \
  --set dynatrace.uiBaseUrl={{YOUR_UI_BASE_URL}} \
  --set dynatrace.apiToken={{YOUR_API_TOKEN}} \
  steadybit-extension-dynatrace/steadybit-extension-dynatrace`
```

## Importing your own certificates

You may want to import your own certificates for connecting to a Dynatrace installation with self-signed certificates or certificates from an internal CA. This can be done in two ways:

### Option 1: Using InsecureSkipVerify

The extension provides the `insecureSkipVerify` option which disables TLS certificate verification. This is suitable for testing but not recommended for production environments.

```yaml
dynatrace:
  insecureSkipVerify: true
```

### Option 2: Mounting custom certificates

Mount a volume with your custom certificates and reference it in `extraVolumeMounts` and `extraVolumes` in the helm chart.

This example uses a config map to store the `*.crt`-files:

```shell
kubectl create configmap -n steadybit-agent dynatrace-self-signed-ca --from-file=./self-signed-ca.crt
```

```yaml
extraVolumeMounts:
  - name: extra-certs
    mountPath: /etc/ssl/extra-certs
    readOnly: true
extraVolumes:
  - name: extra-certs
    configMap:
      name: dynatrace-self-signed-ca
extraEnv:
  - name: SSL_CERT_DIR
    value: /etc/ssl/extra-certs:/etc/ssl/certs
```

### Linux package

Use
our [agent-linux.sh script](https://docs.steadybit.com/install-and-configure/install-agent/install-on-linux-hosts)
to install the extension on your Linux machine. The script will download the latest version of the extension and install
it using the package manager.

After installing, configure the extension by editing `/etc/steadybit/extension-dynatrace` and then restart the service.

## Extension registration

Make sure that the extension is registered with the agent. In most cases this is done automatically. See
the [documentation](https://docs.steadybit.com/install-and-configure/install-agent/extension-registration) for more
information about extension registration and how to verify.

## Proxy

To communicate to Dynatrace via a proxy, set the environment variable `HTTPS_PROXY` (or `HTTP_PROXY` for a
Dynatrace reached via `http`). Hosts listed in `NO_PROXY` are reached directly.
This can be set via helm using the extraEnv variable

```bash
--set "extraEnv[0].name=HTTPS_PROXY" \
--set "extraEnv[0].value=http://user:pwd@proxy.example.com:8888"
```

## Version and revision

The version and revision of the extension:
- are printed during the startup of the extension
- are added as a Docker label to the image
- are available via the `version.txt`/`revision.txt` files in the root of the image

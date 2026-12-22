# alert-board

The alert-board API server.

**Homepage:** <https://github.com/ostendorf-cloud/alert-board>

The chart installs the API server as one Deployment with a Service. Both probes are on, the container is hardened by default, and the chart can create an Ingress or a Gateway API HTTPRoute, a ServiceAccount and a NetworkPolicy.

Install it from the OCI registry once a release has published it, or from the checkout:

```sh
helm install my-release charts/alert-board --namespace my-namespace --create-namespace
helm test my-release --namespace my-namespace
```

The server answers on port 8080 and serves its metrics on port 9090, which the Service does not expose. Set `networkPolicyMetricsFrom` to let a scraper reach them.

The value `extraEnv` takes the `OTEL_*` variables of OpenTelemetry, for example `OTEL_EXPORTER_OTLP_ENDPOINT` to send the metrics over OTLP.

## Source Code

* <https://github.com/ostendorf-cloud/alert-board>

## Requirements

Kubernetes: `>=1.30.0-0`

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| additionalAnnotations | object | `{}` | Annotations added to the metadata of every resource and of the pods. An annotation of the pod or resource wins on the same key. |
| additionalLabels | object | `{}` | Labels added to the metadata of every resource and of the pods. A label of the pod or of the chart wins on the same key. |
| affinity | object | `{}` | Affinity of the pod. |
| extraEnv | list | `[]` | More environment variables of the server, in the form of a container `env` list. An entry may use `valueFrom`. `OTEL_*` variables configure the telemetry, for example `[{name: OTEL_EXPORTER_OTLP_ENDPOINT, value: "http://collector.example.com:4318"}]` sends the metrics over OTLP. |
| extraVolumeMounts | list | `[]` | More volume mounts of the container, in the form of a container `volumeMounts` list. |
| extraVolumes | list | `[]` | More volumes of the pod, in the form of a pod `volumes` list. |
| fullnameOverride | string | `""` | Replaces the whole resource name. |
| hardeningEnabled | bool | `true` | Hardening of the pod and the container: non-root user 65532, read-only root file system, no capabilities, no privilege escalation and the seccomp profile `RuntimeDefault`. With `false` the chart uses `podSecurityContext` and `securityContext` as they are. |
| httpRouteAnnotations | object | `{}` | Annotations of the HTTPRoute. |
| httpRouteEnabled | bool | `false` | Create a Gateway API HTTPRoute. The chart does not create the Gateway. It needs `ingressHost`. |
| httpRouteParentRefs | list | `[]` | Parent references of the HTTPRoute, for example `[{name: gateway, namespace: infra}]`. |
| imageDigest | string | `""` | Digest of the API image, for example `sha256:...`. It replaces the tag. |
| imagePullPolicy | string | `"IfNotPresent"` | Pull policy of the API image. |
| imagePullSecrets | list | `[]` | Names of existing image pull Secrets, for example `[{name: registry-pull}]`. |
| imageRepository | string | `"ghcr.io/ostendorf-cloud/alert-board-api"` | Repository of the API image. |
| imageTag | string | `""` | Tag of the API image. Empty means the `appVersion` of the chart. |
| ingressAnnotations | object | `{}` | Annotations of the Ingress, for example the ones of the certificate issuer. |
| ingressClassName | string | `""` | Class of the Ingress. Empty uses the default class of the cluster. |
| ingressEnabled | bool | `false` | Create an Ingress. It needs `ingressHost`. |
| ingressHost | string | `""` | Host name of the Ingress and the HTTPRoute. |
| ingressPath | string | `"/"` | Path of the Ingress and the HTTPRoute. The server answers below `/api/v1`, so the path stays `/`. |
| ingressTlsSecret | string | `""` | Name of the Secret with the TLS certificate. Empty creates no TLS section. |
| logLevel | string | `"info"` | Log level: `debug`, `info`, `warn` or `error` (`API_LOG_LEVEL`). |
| nameOverride | string | `""` | Replaces the chart name in resource names. |
| networkPolicyEnabled | bool | `false` | Create a NetworkPolicy. It limits ingress only. |
| networkPolicyIngressFrom | list | `[]` | Peers that may reach the HTTP port, in the form of `NetworkPolicy` `from` entries. Empty allows every source. |
| networkPolicyMetricsFrom | list | `[]` | Peers that may reach the metrics port, in the form of `NetworkPolicy` `from` entries. Empty creates no rule for the port, so no source may reach it. |
| nodeSelector | object | `{}` | Node selector of the pod. |
| podAnnotations | object | `{}` | Annotations of the pod. |
| podLabels | object | `{}` | Labels of the pod, added to the labels of the chart. |
| podSecurityContext | object | `{}` | Pod security context. Used only with `hardeningEnabled: false`. |
| priorityClassName | string | `""` | Name of the PriorityClass of the pod. Empty sets none. |
| replicaCount | int | `1` | Number of pods. The server keeps no state, so more than one is fine. |
| resources | object | `{}` | Resource requests and limits of the container. Empty by default, for example `{requests: {cpu: 50m, memory: 32Mi}, limits: {memory: 128Mi}}`. |
| securityContext | object | `{}` | Container security context. Used only with `hardeningEnabled: false`. |
| serviceAccountAnnotations | object | `{}` | Annotations of the ServiceAccount. |
| serviceAccountCreate | bool | `true` | Create a ServiceAccount. The pod mounts no token. |
| serviceAccountName | string | `""` | Name of the ServiceAccount. Empty means the name of the release. |
| serviceAnnotations | object | `{}` | Annotations of the Service. |
| servicePort | int | `8080` | Port of the Service for the API. |
| serviceType | string | `"ClusterIP"` | Type of the Service. |
| shutdownDrainSeconds | int | `5` | Seconds the server waits between failing `/readyz` and closing the listener (`API_SHUTDOWN_DRAIN_DELAY`), 0 to 60. The pod gets this plus 30 seconds to stop. |
| tolerations | list | `[]` | Tolerations of the pod. |
| topologySpreadConstraints | list | `[]` | Topology spread constraints of the pod. |

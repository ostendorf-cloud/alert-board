# alert-board

The Alert Board API server and web app, with the landing page and the documentation as options.

**Homepage:** <https://github.com/ostendorf-cloud/alert-board>

The chart installs the API server and the web app, each as a Deployment with a Service, and runs the database migration as a Job before an install and before an upgrade. Both probes are on, the containers are hardened by default, and the chart can create Ingresses or Gateway API HTTPRoutes, a ServiceAccount and NetworkPolicies. It installs no database and no sign-in provider: you need a PostgreSQL 18 database and an OpenID Connect client.

`landingEnabled` and `docsEnabled` add the landing page and the documentation, each with an image of its own. Both are off by default. Each needs its address: `landingPublicUrl` or `landingIngressHost`, `docsPublicUrl` or `docsIngressHost`.

The landing page has an imprint and a privacy page, which name the values of `operator`. The privacy text describes the installation of the project. If you run your own installation, set `imprintUrl` and `privacyUrl` to your own pages and leave `operator` empty.

Use a new private directory outside the checkout. Save the database owner URL for migrations in `owner.url`, the restricted `board_runtime` login URL in `runtime.url` and the OIDC client secret in `oidc.secret`. Each file holds just the value without a trailing newline. The owner needs permission to create schemas. Give the API login no memberships, ownership, special privileges or permission to create schemas or tables in `public`. Generate independent keys for Telegram and authenticator apps and back up both for a restore.

```sh
umask 077
openssl rand -base64 32 > telegram.key
openssl rand -base64 32 > totp.key
kubectl create namespace alert-board
kubectl -n alert-board create secret generic alert-board-database --from-file=url=runtime.url
kubectl -n alert-board create secret generic alert-board-owner --from-file=url=owner.url
kubectl -n alert-board create secret generic alert-board-oidc --from-file=clientSecret=oidc.secret
kubectl -n alert-board create secret generic alert-board-key --from-file=key=telegram.key
kubectl -n alert-board create secret generic alert-board-totp --from-file=key=totp.key
```

Register `https://app.example.com/v1/oidc/sso/callback` with the provider. Adapt `values.yaml` to your installation.

```yaml
publicUrl: "https://api.example.com"
appUrl: "https://app.example.com"
oidcIssuer: "https://id.example.com"
oidcClientId: "alert-board"
allowedEmails:
  - user@example.com
databaseUrlSecretName: "alert-board-database"
migrationDatabaseUrlSecretName: "alert-board-owner"
databaseRuntimeRole: "board_runtime"
oidcClientSecretName: "alert-board-oidc"
encryptionKeySecretName: "alert-board-key"
totpKeySecretName: "alert-board-totp"
```

Both `ingressEnabled` and `httpRouteEnabled` default to false. Configure HTTPS at your proxy. Forward `api.example.com` and the `/v1/` path of `app.example.com` to the Service `alert-board:8080`. Send the rest of `app.example.com` to `alert-board-web:8080`. Preserve the Host header.

Install it from the OCI registry. `<version>` is the number of a [release](https://github.com/ostendorf-cloud/alert-board/releases) without the `v`:

```sh
helm install alert-board oci://ghcr.io/ostendorf-cloud/charts/alert-board --version <version> \
  --namespace alert-board --values values.yaml
helm test alert-board --namespace alert-board
```

The file `ci/minimal-values.yaml` shows the values an install needs. The API answers on port 8080 and serves its metrics on port 9090, which the Service does not expose. Set `networkPolicyMetricsFrom` to let a scraper reach them.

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
| aiAllowOwn | bool | `true` | Permit organization models when a sealing key exists (`API_AI_ALLOW_OWN`). |
| aiAllowedEmails | string | `nil` | Owner addresses for shared use (`API_AI_ALLOWED_EMAILS`). Omit to allow everyone. An empty list denies everyone. |
| aiApiKeySecretKey | string | `"apiKey"` | Key in that Secret. |
| aiApiKeySecretName | string | `""` | Name of the existing Secret that holds the API key of the provider (`API_AI_API_KEY`). Required with `claude`. Empty sends no key. |
| aiBaseUrl | string | `""` | Address of the API of the provider (`API_AI_BASE_URL`), for example `http://ollama.example.com:11434/v1`. Empty means `https://api.anthropic.com` with `claude`. Required with `openai_compatible`. |
| aiDailyTokenBudget | int | `1000000` | Input and output tokens that one organization may use in one UTC day (`API_AI_DAILY_TOKEN_BUDGET`). Above it, alerts are sent without a judgment. `0` sets no limit. |
| aiEgressRules | list | `[]` | Additional NetworkPolicy egress rules for PostgreSQL, private operator endpoints and integrations when organization models are available. |
| aiModel | string | `""` | Name of the model (`API_AI_MODEL`). Empty means `claude-haiku-5-5` with `claude`. Required with `openai_compatible`. |
| aiOwnDailyTokenBudget | int | `1000000` | Tokens per organization and UTC day for its own model, including paid draft tests (`API_AI_OWN_DAILY_TOKEN_BUDGET`). `0` sets no limit. |
| aiProvider | string | `""` | Optional shared provider (`API_AI_PROVIDER`), either `claude` or `openai_compatible`. Empty disables shared use. Each organization starts with sorting off. |
| aiSealingKeySecretKey | string | `"sealingKey"` | Key in that Secret. |
| aiSealingKeySecretName | string | `""` | Existing Secret with a separate base64 encoded 32-byte installation key (`API_AI_SEALING_KEY`). |
| allowedEmails | list | `[]` | E-mail addresses that may sign in (`API_ALLOWED_EMAILS`). Required. |
| allowedHosts | list | `[]` | Host names the API answers to besides the one of `publicUrl` (`API_ALLOWED_HOSTS`). |
| appUrl | string | `""` | Address of the web app (`API_APP_URL`), with `https`. Empty means `https://` plus `webIngressHost`. Its host has to forward `/v1/` to the Service of the API, as the Ingress and the HTTPRoute of this chart do. |
| databaseRuntimeRole | string | `""` | Existing PostgreSQL login used by the API. The migration Job grants it access. |
| databaseUrlSecretKey | string | `"url"` | Key in that Secret. |
| databaseUrlSecretName | string | `""` | Name of the existing Secret that holds the PostgreSQL connection string (`API_DATABASE_URL`). Required. |
| docsBehindTlsProxy | bool | `true` | A proxy in front of the documentation ends TLS (`STATIC_SERVER_BEHIND_TLS_PROXY`). |
| docsEnabled | bool | `false` | Install the documentation. |
| docsImageDigest | string | `""` | Digest of the documentation image. It replaces the tag. |
| docsImagePullPolicy | string | `"IfNotPresent"` | Pull policy of the documentation image. |
| docsImageRepository | string | `"ghcr.io/ostendorf-cloud/alert-board-docs"` | Repository of the documentation image. |
| docsImageTag | string | `""` | Tag of the documentation image. Empty means the `appVersion` of the chart. |
| docsIngressHost | string | `""` | Host of the documentation Ingress and HTTPRoute, used when `ingressEnabled` or `httpRouteEnabled` is on. Empty creates none. |
| docsIngressTlsSecret | string | `""` | Name of the TLS Secret of the documentation host. Empty adds no TLS block. |
| docsPublicUrl | string | `""` | Address of the documentation as browsers reach it (`STATIC_SERVER_PUBLIC_URL`). Empty means `https://` plus `docsIngressHost`. One of the two is required when the documentation is installed. |
| docsReplicaCount | int | `1` | Number of documentation pods. |
| docsResources | object | `{}` | Resources of the documentation container. |
| docsServicePort | int | `8080` | Port of the Service of the documentation. |
| encryptionKeySecretKey | string | `"key"` | Key in that Secret. |
| encryptionKeySecretName | string | `""` | Name of the existing Secret that holds the key that encrypts Telegram bot tokens and windkraft tokens (`API_SECRETS_ENCRYPTION_KEY`), 32 random bytes in base64. Required. |
| extraEnv | list | `[]` | More environment variables of the server, in the form of a container `env` list. An entry may use `valueFrom`. `OTEL_*` variables configure the telemetry, for example `[{name: OTEL_EXPORTER_OTLP_ENDPOINT, value: "http://collector.example.com:4318"}]` sends the metrics over OTLP. |
| extraVolumeMounts | list | `[]` | More volume mounts of the container, in the form of a container `volumeMounts` list. |
| extraVolumes | list | `[]` | More volumes of the pod, in the form of a pod `volumes` list. |
| fullnameOverride | string | `""` | Replaces the whole resource name. |
| githubAppClientId | string | `""` | Client ID of the GitHub App (`API_GITHUB_APP_CLIENT_ID`). Required with a slug. |
| githubAppClientSecretKey | string | `"clientSecret"` | Key of the client secret (`API_GITHUB_APP_CLIENT_SECRET`) in that Secret. |
| githubAppPrivateKeyKey | string | `"privateKey"` | Key of the private key in PEM form (`API_GITHUB_APP_PRIVATE_KEY`) in that Secret. |
| githubAppSecretName | string | `""` | Name of the existing Secret that holds the client secret and the private key of the GitHub App. Required with a slug. |
| githubAppSlug | string | `""` | Name of the GitHub App in its address (`API_GITHUB_APP_SLUG`), which creates issues from alerts. Empty switches GitHub off. |
| hardeningEnabled | bool | `true` | Hardening of the pod and the container: non-root user 65532, read-only root file system, no capabilities, no privilege escalation and the seccomp profile `RuntimeDefault`. With `false` the chart uses `podSecurityContext` and `securityContext` as they are. |
| httpRouteAnnotations | object | `{}` | Annotations of the HTTPRoute. |
| httpRouteEnabled | bool | `false` | Create a Gateway API HTTPRoute. The chart does not create the Gateway. It needs `ingressHost`. |
| httpRouteParentRefs | list | `[]` | Parent references of the HTTPRoute, for example `[{name: gateway, namespace: infra}]`. |
| imageDigest | string | `""` | Digest of the API image, for example `sha256:...`. It replaces the tag. |
| imagePullPolicy | string | `"IfNotPresent"` | Pull policy of the API image. |
| imagePullSecrets | list | `[]` | Names of existing image pull Secrets, for example `[{name: registry-pull}]`. |
| imageRepository | string | `"ghcr.io/ostendorf-cloud/alert-board-api"` | Repository of the API image. |
| imageTag | string | `""` | Tag of the API image. Empty means the `appVersion` of the chart. |
| imprintUrl | string | `""` | Address of the imprint, which the web app, the landing page and the documentation link. Empty means the page of the landing page, when `landingEnabled` and the five required `operator` values are set, else no link. |
| ingressAnnotations | object | `{}` | Annotations of the Ingress, for example the ones of the certificate issuer. |
| ingressClassName | string | `""` | Class of the Ingress. Empty uses the default class of the cluster. |
| ingressEnabled | bool | `false` | Create an Ingress. It needs `ingressHost`. |
| ingressHost | string | `""` | Host name of the Ingress and the HTTPRoute. |
| ingressPath | string | `"/"` | Path of the Ingress and the HTTPRoute. The server answers below `/v1` and `/mcp`, so the path stays `/`. The host of the web app always sends `/v1` to the API. |
| ingressTlsSecret | string | `""` | Name of the Secret with the TLS certificate. Empty creates no TLS section. |
| landingBehindTlsProxy | bool | `true` | A proxy in front of the landing page ends TLS (`STATIC_SERVER_BEHIND_TLS_PROXY`). |
| landingDocsUrl | string | `""` | Address of the documentation, which the landing page links. Empty means the documentation of this chart when `docsEnabled` is on, else the default of the image. |
| landingEnabled | bool | `false` | Install the landing page. |
| landingImageDigest | string | `""` | Digest of the landing page image. It replaces the tag. |
| landingImagePullPolicy | string | `"IfNotPresent"` | Pull policy of the landing page image. |
| landingImageRepository | string | `"ghcr.io/ostendorf-cloud/alert-board-landing"` | Repository of the landing page image. |
| landingImageTag | string | `""` | Tag of the landing page image. Empty means the `appVersion` of the chart. |
| landingIngressHost | string | `""` | Host of the landing page Ingress and HTTPRoute, used when `ingressEnabled` or `httpRouteEnabled` is on. Empty creates none. |
| landingIngressTlsSecret | string | `""` | Name of the TLS Secret of the landing page host. Empty adds no TLS block. |
| landingPublicUrl | string | `""` | Address of the landing page as browsers reach it (`STATIC_SERVER_PUBLIC_URL`). Empty means `https://` plus `landingIngressHost`. One of the two is required when the landing page is installed. |
| landingReplicaCount | int | `1` | Number of landing page pods. |
| landingRepositoryUrl | string | `""` | Address of the repository, which the landing page links. Empty means the default of the image. |
| landingResources | object | `{}` | Resources of the landing page container. |
| landingServicePort | int | `8080` | Port of the Service of the landing page. |
| logLevel | string | `"info"` | Log level: `debug`, `info`, `warn` or `error` (`API_LOG_LEVEL`). |
| migrationActivateAccounts | bool | `false` | Move the users of a version before 0.7.0 to the shared accounts, once. Scale the API to 0 pods first: the Job refuses while the old version is connected. A new installation does not need it. |
| migrationDatabaseUrlSecretKey | string | `"url"` | Key of the owner's URL in the migration Secret. |
| migrationDatabaseUrlSecretName | string | `""` | Required Secret with the database owner's URL. Only the migration Job reads it. |
| migrationDeadlineSeconds | int | `240` |  |
| modelProvider.country | string | `""` | Optional provider country as an uppercase ISO 3166-1 alpha-2 code, such as IE. Shown only with a name. |
| modelProvider.name | string | `""` | Name of the provider, for example the company that runs the model of `aiBaseUrl`. Empty means that the privacy page names none. ASCII only, as in `operator`. |
| modelProvider.processingCountry | string | `""` | Where the shared model processes alerts (`API_AI_PROVIDER_COUNTRY`). Set `DE` for Germany or `local` for local processing. Empty leaves the shared model unavailable. |
| modelProvider.transferCountry | string | `""` | One possible destination outside the EU as an uppercase ISO 3166-1 alpha-2 code. Leave all three transfer fields empty to omit the sentence. |
| modelProvider.transferSafeguard | string | `""` | Set euScc for EU Standard Contractual Clauses. Requires name, transferCountry and transferTermsUrl. |
| modelProvider.transferTermsUrl | string | `""` | HTTPS link to the provider terms that specify the safeguard. |
| monitorUrlSecretKey | string | `"url"` | Key in that Secret. |
| monitorUrlSecretName | string | `""` | Name of the existing Secret that holds an address outside, such as a push monitor of Uptime Kuma (`API_MONITOR_URL`). Each pod calls it every minute while its background jobs work. Empty calls nothing. |
| nameOverride | string | `""` | Replaces the chart name in resource names. |
| networkPolicyEnabled | bool | `false` | Create a NetworkPolicy. It also limits API egress when organization models are available. |
| networkPolicyIngressFrom | list | `[]` | Peers that may reach the HTTP port, in the form of `NetworkPolicy` `from` entries. Empty allows every source. |
| networkPolicyMetricsFrom | list | `[]` | Peers that may reach the metrics port, in the form of `NetworkPolicy` `from` entries. Empty creates no rule for the port, so no source may reach it. |
| nodeSelector | object | `{}` | Node selector of the pod. |
| oidcClientId | string | `""` | Client ID at the provider (`API_OIDC_CLIENT_ID`). Required. Its redirect URI is `appUrl` plus `/v1/oidc/sso/callback`. |
| oidcClientSecretKey | string | `"clientSecret"` | Key in that Secret. |
| oidcClientSecretName | string | `""` | Name of the existing Secret that holds the client secret of the provider (`API_OIDC_CLIENT_SECRET`). Required. |
| oidcIcon | string | `""` | Set keycloak for a Keycloak realm. Leave empty for automatic detection. |
| oidcIssuer | string | `""` | Issuer of the OpenID Connect provider, with `https` (`API_OIDC_ISSUER`). Required. |
| oidcName | string | `""` | Name of the provider on the sign-in button (`API_OIDC_NAME`). |
| operator.city | string | `""` | City. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.contentResponsible | string | `""` | Who is responsible for the content. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.country | string | `""` | Country, shown in the English text only. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.dataProtection | string | `""` | Contact for data protection. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.email | string | `""` | Email address. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.name | string | `""` | Name of the operator. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. The legal text describes the installation of the project. Whoever runs their own sets `imprintUrl` and `privacyUrl` to their own pages and leaves `operator` empty. |
| operator.phone | string | `""` | Phone number. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.postalCode | string | `""` | Postal code. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.register | string | `""` | Register entry. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.representative | string | `""` | Who represents the operator. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.street | string | `""` | Street and house number. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| operator.vatId | string | `""` | VAT ID. At most 200 characters of ASCII: write `ae`, `oe`, `ue` and `ss`. |
| podAnnotations | object | `{}` | Annotations of the pod. |
| podLabels | object | `{}` | Labels of the pod, added to the labels of the chart. |
| podSecurityContext | object | `{}` | Pod security context. Used only with `hardeningEnabled: false`. |
| priorityClassName | string | `""` | Name of the PriorityClass of the pod. Empty sets none. |
| privacyCloudflare | bool | `false` | The privacy page describes that requests pass through the proxy of Cloudflare. |
| privacyHetznerDatabaseBackupDays | int | `0` | Longest time in days that a deleted record stays in the database backups at Hetzner Online GmbH in Germany: the retention of the backups plus the time between two backup runs. The privacy page then names these backups. `0` shows no text. |
| privacyHetznerHosting | bool | `false` | The privacy page says that you host on a rented server in the European Union. It wins over `privacySelfHosting`. |
| privacyHetznerMail | bool | `false` | The privacy page says that your mail server runs on a server rented from Hetzner Online GmbH. |
| privacySelfHosting | bool | `false` | The privacy page says that you host on own hardware in Germany. The legal text describes the installation of the project. Whoever runs their own sets `imprintUrl` and `privacyUrl` to their own pages and leaves `operator` empty. |
| privacyUrl | string | `""` | Address of the privacy policy. Empty means the page of the landing page, under the same condition as `imprintUrl`. |
| publicUrl | string | `""` | Address of the API as browsers and senders reach it (`API_PUBLIC_URL`), with `https`. Empty means `https://` plus `ingressHost`. |
| replicaCount | int | `1` | Number of API pods. The state is in the database, so more than one is fine. |
| resources | object | `{}` | Resource requests and limits of the container. Empty by default, for example `{requests: {cpu: 50m, memory: 32Mi}, limits: {memory: 128Mi}}`. |
| securityContext | object | `{}` | Container security context. Used only with `hardeningEnabled: false`. |
| serviceAccountAnnotations | object | `{}` | Annotations of the ServiceAccount. |
| serviceAccountCreate | bool | `true` | Create a ServiceAccount. The pod mounts no token. |
| serviceAccountName | string | `""` | Name of the ServiceAccount. Empty means the name of the release. |
| serviceAnnotations | object | `{}` | Annotations of the Service. |
| servicePort | int | `8080` | Port of the Service for the API. |
| serviceType | string | `"ClusterIP"` | Type of the Service. |
| sessionTtl | string | `""` | Lifetime of a session, for example `24h` (`API_SESSION_TTL`). Empty uses the default of the server, 7 days. |
| shutdownDrainSeconds | int | `5` | Seconds the server waits between failing `/readyz` and closing the listener (`API_SHUTDOWN_DRAIN_DELAY`), 0 to 60. The pod gets this plus 30 seconds to stop. |
| smtpFrom | string | `""` | Sender address, optionally with a display name. Required with smtpHost. |
| smtpHost | string | `""` | SMTP relay hostname. Leave empty to delete after fresh proof and confirmation of the affected organizations without an email link. For a private relay add its address and port to aiEgressRules when egress is restricted. |
| smtpPasswordKey | string | `"password"` | Password key in the SMTP Secret. |
| smtpPort | int | `587` | TCP port of the SMTP relay. |
| smtpSecretName | string | `""` | Existing Secret for SMTP login. Leave empty for a relay without authentication. |
| smtpTls | string | `"starttls"` | Upgrade with starttls or start with tls. |
| smtpUserKey | string | `"user"` | Username key in the SMTP Secret. |
| summaryTime | string | `"08:00"` | Time of the daily summary of the alerts that sent no message, as `HH:MM` in UTC (`API_SUMMARY_TIME`). Applies to shared and organization models. |
| tolerations | list | `[]` | Tolerations of the pod. |
| topologySpreadConstraints | list | `[]` | Topology spread constraints of the pod. |
| totpKeySecretKey | string | `"key"` | Key in that Secret. |
| totpKeySecretName | string | `""` | Name of the existing Secret that holds the key that encrypts the secrets of authenticator apps (`API_TOTP_KEY`), 32 random bytes in base64, not the ones of `encryptionKeySecretName`. Required. |
| trustedProxyHeader | string | `""` | Header a trusted proxy sets to the client address, for example `CF-Connecting-IP` (`API_TRUSTED_PROXY_HEADER`). Empty uses the address of the connection. |
| webBehindTlsProxy | bool | `true` | A proxy in front of the web app ends TLS (`STATIC_SERVER_BEHIND_TLS_PROXY`). |
| webEnabled | bool | `true` | Install the web app. |
| webImageDigest | string | `""` | Digest of the web app image. It replaces the tag. |
| webImagePullPolicy | string | `"IfNotPresent"` | Pull policy of the web app image. |
| webImageRepository | string | `"ghcr.io/ostendorf-cloud/alert-board-web"` | Repository of the web app image. |
| webImageTag | string | `""` | Tag of the web app image. Empty means the `appVersion` of the chart. |
| webIngressHost | string | `""` | Host of the web app Ingress and HTTPRoute, used when `ingressEnabled` or `httpRouteEnabled` is on. Empty creates none. |
| webIngressTlsSecret | string | `""` | Name of the TLS Secret of the web app host. Empty adds no TLS block. |
| webReplicaCount | int | `1` | Number of web app pods. |
| webResources | object | `{}` | Resources of the web app container. |
| webServicePort | int | `8080` | Port of the Service of the web app. |
| webauthnRpId | string | `""` | Domain that passkeys belong to (`API_WEBAUTHN_RP_ID`): the host of `appUrl` or a domain above it. Empty means the host of `appUrl`. A changed domain makes every existing passkey useless. |

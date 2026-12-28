{{/* SPDX-License-Identifier: Elastic-2.0 */}}

{{- define "alert-board.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "alert-board.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{- define "alert-board.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* Selector labels. Argument: dict "root" . "component" "api" */}}
{{- define "alert-board.selectorLabels" -}}
app.kubernetes.io/name: {{ include "alert-board.name" .root }}
app.kubernetes.io/instance: {{ .root.Release.Name | quote }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{/* The labels the chart sets itself. Argument: dict "root" . "component" "api" */}}
{{- define "alert-board.chartLabels" -}}
helm.sh/chart: {{ include "alert-board.chart" .root }}
{{ include "alert-board.selectorLabels" . }}
app.kubernetes.io/version: {{ .root.Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .root.Release.Service }}
{{- end }}

{{/*
Merges maps, a later one wins. Argument: a list of maps. Sprig's `merge` would replace an empty value.
*/}}
{{- define "alert-board.mergeMaps" -}}
{{- $merged := dict }}
{{- range . }}{{ range $key, $value := . }}{{ $_ := set $merged $key $value }}{{ end }}{{ end }}
{{- with $merged }}{{ toYaml . }}{{ end }}
{{- end }}

{{/*
All labels: `additionalLabels`, then the ones of the pod, then the ones of the chart, which win.
Argument: dict "root" . "component" "api", for a pod also "extra" .Values.podLabels
*/}}
{{- define "alert-board.labels" -}}
{{- include "alert-board.mergeMaps" (list .root.Values.additionalLabels .extra (include "alert-board.chartLabels" . | fromYaml)) }}
{{- end }}

{{/*
All annotations: `additionalAnnotations`, then the ones of the pod or resource, which win. Empty without any.
Argument: dict "root" ., with "extra" for the annotations of the pod or resource.
*/}}
{{- define "alert-board.annotations" -}}
{{- include "alert-board.mergeMaps" (list .root.Values.additionalAnnotations .extra) }}
{{- end }}

{{/* The image reference: the digest when set, else the tag, which defaults to the appVersion. */}}
{{- define "alert-board.image" -}}
{{- if .Values.imageDigest -}}
{{ .Values.imageRepository }}@{{ .Values.imageDigest }}
{{- else -}}
{{ .Values.imageRepository }}:{{ default .Chart.AppVersion .Values.imageTag }}
{{- end -}}
{{- end }}

{{/* The name of the ServiceAccount. */}}
{{- define "alert-board.serviceAccountName" -}}
{{- if .Values.serviceAccountCreate -}}
{{- default (include "alert-board.fullname" .) .Values.serviceAccountName }}
{{- else -}}
{{- default "default" .Values.serviceAccountName }}
{{- end -}}
{{- end }}

{{/* Seconds a pod gets to stop: the drain delay, the 25 seconds of the server and a margin. */}}
{{- define "alert-board.terminationGracePeriod" -}}
{{- add (int .Values.shutdownDrainSeconds) 30 -}}
{{- end }}

{{/*
The security context of the pod. With `hardeningEnabled` the fixed hardened context, else the value `podSecurityContext`.
The result is empty when that value is empty.
*/}}
{{- define "alert-board.podSecurityContext" -}}
{{- if .Values.hardeningEnabled -}}
fsGroup: 65532
runAsGroup: 65532
runAsNonRoot: true
runAsUser: 65532
seccompProfile:
  type: RuntimeDefault
{{- else if .Values.podSecurityContext -}}
{{ toYaml .Values.podSecurityContext }}
{{- end -}}
{{- end }}

{{/*
The security context of the container. With `hardeningEnabled` the fixed hardened context, else the value `securityContext`.
The result is empty when that value is empty.
*/}}
{{- define "alert-board.securityContext" -}}
{{- if .Values.hardeningEnabled -}}
allowPrivilegeEscalation: false
capabilities:
  drop:
  - ALL
readOnlyRootFilesystem: true
{{- else if .Values.securityContext -}}
{{ toYaml .Values.securityContext }}
{{- end -}}
{{- end }}

{{/* The name of the resources of a component besides the API. Argument: dict "root" . "component" "web" */}}
{{- define "alert-board.componentName" -}}
{{- printf "%s-%s" (include "alert-board.fullname" .root | trunc (sub 62 (len .component) | int) | trimSuffix "-") .component }}
{{- end }}

{{- define "alert-board.publicUrl" -}}
{{- if .Values.publicUrl -}}
{{- .Values.publicUrl -}}
{{- else -}}
https://{{ required "set publicUrl or ingressHost" .Values.ingressHost }}
{{- end -}}
{{- end }}

{{- define "alert-board.appUrl" -}}
{{- if .Values.appUrl -}}
{{- .Values.appUrl -}}
{{- else -}}
https://{{ required "set appUrl or webIngressHost" .Values.webIngressHost }}
{{- end -}}
{{- end }}

{{/* The database, which the server and the migration read. */}}
{{- define "alert-board.databaseEnv" -}}
- name: API_DATABASE_URL
  valueFrom:
    secretKeyRef:
      name: {{ required "set databaseUrlSecretName" .Values.databaseUrlSecretName | quote }}
      key: {{ .Values.databaseUrlSecretKey | quote }}
{{- end }}

{{- define "alert-board.landingUrl" -}}
{{- if .Values.landingPublicUrl -}}
{{- .Values.landingPublicUrl -}}
{{- else -}}
https://{{ required "set landingPublicUrl or landingIngressHost" .Values.landingIngressHost }}
{{- end -}}
{{- end }}

{{- define "alert-board.docsUrl" -}}
{{- if .Values.docsPublicUrl -}}
{{- .Values.docsPublicUrl -}}
{{- else -}}
https://{{ required "set docsPublicUrl or docsIngressHost" .Values.docsIngressHost }}
{{- end -}}
{{- end }}

{{/* "true" when the values are set without which the legal pages show no text, else empty. */}}
{{- define "alert-board.operatorComplete" -}}
{{- with .Values.operator -}}
{{- if and .name .street .postalCode .city .email }}true{{ end -}}
{{- end -}}
{{- end }}

{{/*
The links to the imprint and the privacy policy, for the three static sites: the own addresses,
else the pages of the landing page once the operator is complete, else nothing.
*/}}
{{- define "alert-board.legalLinks" -}}
{{- $pages := "" -}}
{{- if and .Values.landingEnabled (include "alert-board.operatorComplete" .) -}}
{{- $pages = include "alert-board.landingUrl" . | trimSuffix "/" -}}
{{- end -}}
{{- $imprint := .Values.imprintUrl -}}
{{- if and (not $imprint) $pages -}}{{- $imprint = printf "%s/imprint" $pages -}}{{- end -}}
{{- $privacy := .Values.privacyUrl -}}
{{- if and (not $privacy) $pages -}}{{- $privacy = printf "%s/privacy" $pages -}}{{- end -}}
{{- with $imprint }}
- name: STATIC_SERVER_VAR_IMPRINT_URL
  value: {{ . | quote }}
{{- end }}
{{- with $privacy }}
- name: STATIC_SERVER_VAR_PRIVACY_URL
  value: {{ . | quote }}
{{- end }}
{{- end }}

{{/*
What the legal pages of the landing page show. The image takes any text of a privacy switch as on,
also `false`, so a switch that is off gives no variable. `0` days of backups give none either.
*/}}
{{- define "alert-board.legalVariables" -}}
{{- if .Values.privacySelfHosting }}
- name: STATIC_SERVER_VAR_PRIVACY_SELF_HOSTING
  value: "true"
{{- end }}
{{- if .Values.privacyHetznerHosting }}
- name: STATIC_SERVER_VAR_PRIVACY_HETZNER_HOSTING
  value: "true"
{{- end }}
{{- if .Values.privacyCloudflare }}
- name: STATIC_SERVER_VAR_PRIVACY_CLOUDFLARE
  value: "true"
{{- end }}
{{- if .Values.privacyHetznerMail }}
- name: STATIC_SERVER_VAR_PRIVACY_HETZNER_MAIL
  value: "true"
{{- end }}
{{- with .Values.privacyHetznerDatabaseBackupDays }}
- name: STATIC_SERVER_VAR_PRIVACY_HETZNER_DATABASE_BACKUP_DAYS
  value: {{ int . | quote }}
{{- end }}
{{- range $key, $value := .Values.operator }}
{{- with $value }}
- name: STATIC_SERVER_VAR_OPERATOR_{{ $key | snakecase | upper }}
  value: {{ . | quote }}
{{- end }}
{{- end }}
{{- /* countries.json uses ISO 3166-1 alpha-2 (iso-codes), CLDR 48 region names in ASCII
and EU membership from https://european-union.europa.eu/principles-countries-history/eu-countries_en */}}
{{- $countries := .Files.Get "countries.json" | fromJson }}
{{- $provider := .Values.modelProvider }}
{{- with $provider.name }}
- name: STATIC_SERVER_VAR_MODEL_PROVIDER_NAME
  value: {{ . | quote }}
{{- end }}
{{- with $provider.country }}
{{- $country := required "set modelProvider.country to an assigned uppercase ISO 3166-1 alpha-2 code such as IE" (get $countries .) }}
- name: STATIC_SERVER_VAR_MODEL_PROVIDER_COUNTRY_EN_US
  value: {{ get $country "en-US" | quote }}
- name: STATIC_SERVER_VAR_MODEL_PROVIDER_COUNTRY_DE_DE
  value: {{ get $country "de-DE" | quote }}
{{- end }}
{{- if or $provider.transferCountry $provider.transferSafeguard $provider.transferTermsUrl }}
{{- if not (trim (default "" $provider.name)) }}{{ fail "set modelProvider.name for a transfer" }}{{ end }}
{{- $destination := required "set modelProvider.transferCountry to an assigned uppercase ISO 3166-1 alpha-2 code outside the EU" (get $countries (default "" $provider.transferCountry)) }}
{{- if $destination.eu }}{{ fail "modelProvider.transferCountry must be outside the EU" }}{{ end }}
{{- if ne $provider.transferSafeguard "euScc" }}{{ fail "set modelProvider.transferSafeguard to euScc" }}{{ end }}
{{- /* Plain host labels, optional port and unescaped path or query accepted by static-server. */}}
{{- $url := default "" $provider.transferTermsUrl }}
{{- $label := "[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?" }}
{{- $pattern := printf "^https://%s([.]%s)*(:[0-9]{1,5})?([/?][A-Za-z0-9._~:/?@+()=*-]*)?$" $label $label }}
{{- $port := regexFind ":[0-9]+$" (regexFind "^https://[^/?]+" $url) | trimPrefix ":" }}
{{- if or (contains "__ss_" (lower $url)) (not (regexMatch $pattern $url)) (and $port (or (eq (atoi $port) 0) (gt (atoi $port) 65535))) }}
{{- fail "set modelProvider.transferTermsUrl to a valid HTTPS URL for static-server" }}
{{- end }}
- name: STATIC_SERVER_VAR_MODEL_PROVIDER_TRANSFER_COUNTRY_EN_US
  value: {{ get $destination "en-US" | quote }}
- name: STATIC_SERVER_VAR_MODEL_PROVIDER_TRANSFER_COUNTRY_DE_DE
  value: {{ get $destination "de-DE" | quote }}
- name: STATIC_SERVER_VAR_MODEL_PROVIDER_TRANSFER_TERMS_URL
  value: {{ $url | quote }}
{{- end }}
{{- end }}

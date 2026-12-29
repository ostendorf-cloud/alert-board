// SPDX-License-Identifier: Elastic-2.0

import type { Token } from '@alert-board/api-client'

// The configuration that a person copies into another system. YAML strings are written as JSON
// strings, which YAML reads as double-quoted scalars.

/** The receiver of Alertmanager for one source. */
export function alertmanagerConfig(intakeUrl: string, token: string): string {
  return [
    'receivers:',
    '  - name: alert-board',
    '    webhook_configs:',
    `      - url: ${JSON.stringify(intakeUrl)}`,
    '        send_resolved: true',
    '        http_config:',
    '          authorization:',
    '            type: Bearer',
    `            credentials: ${JSON.stringify(token)}`,
    'route:',
    '  receiver: alert-board',
  ].join('\n')
}

/** The field "Additional Headers" of the webhook notification of Uptime Kuma. */
export function uptimeKumaHeaders(token: string): string {
  return JSON.stringify({ Authorization: `Bearer ${token}` }, null, 2)
}

/** A route that sends the alert `Watchdog` of Alertmanager to a Heartbeat every minute. */
export function watchdogConfig(pingUrl: string): string {
  return [
    'receivers:',
    '  - name: alert-board-heartbeat',
    '    webhook_configs:',
    `      - url: ${JSON.stringify(pingUrl)}`,
    '        send_resolved: false',
    'route:',
    '  routes:',
    '    - receiver: alert-board-heartbeat',
    '      matchers: ["alertname=Watchdog"]',
    '      group_wait: 0s',
    '      group_interval: 1m',
    '      repeat_interval: 1m',
  ].join('\n')
}

/** A request that the API token may make: the sources with `manage`, else the open alerts. */
export function curlExample(
  apiUrl: string,
  organizationId: string,
  token: string,
  scope: Token['scope'],
): string {
  const path = scope === 'manage' ? 'sources' : 'alerts?state=open'
  return [
    `curl -H "Authorization: Bearer ${token}" \\`,
    `  "${apiUrl}/v1/organizations/${organizationId}/${path}"`,
  ].join('\n')
}

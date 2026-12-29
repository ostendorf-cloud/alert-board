// SPDX-License-Identifier: Elastic-2.0

// The example data of the mock API, also used for the screenshot of the landing page. Every name is
// below example.com. Times are relative to `now`.
import type { components } from '@alert-board/api-client'

type Schemas = components['schemas']

export const id = (n: number) => `0192f0a0-0000-7000-8000-${String(n).padStart(12, '0')}`
export const orgId = id(1)
/** An organization that the person shares with another owner. */
export const sharedOrgId = '0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d55'

export const me: Schemas['Me'] = {
  id: id(2),
  email: 'alex@example.com',
  name: 'Alex Example',
  organizations: [{ id: orgId, name: 'Example', role: 'owner' }],
}

export interface State {
  alerts: Schemas['AlertDetail'][]
  sources: Schemas['Source'][]
  heartbeats: Schemas['Heartbeat'][]
  channels: Schemas['Channel'][]
  targets: Schemas['Target'][]
  tokens: Schemas['Token'][]
}

export function seed(now: number, apiUrl: string): State {
  const ago = (minutes: number) => new Date(now - minutes * 60_000).toISOString()
  const cluster = { kind: 'alertmanager' as const, id: id(10), name: 'Cluster' }
  const websites = { kind: 'uptime_kuma' as const, id: id(11), name: 'Websites' }
  const backup = { kind: 'heartbeat' as const, id: id(20), name: 'Nightly backup' }

  function alert(
    n: number,
    source: Schemas['AlertSource'],
    severity: Schemas['Severity'],
    title: string,
    description: string,
    since: number,
    seen: number,
    labels: Record<string, string> = {},
  ): Schemas['AlertDetail'] {
    return {
      id: id(100 + n),
      source,
      title,
      description,
      severity,
      state: 'open',
      labels,
      started_at: ago(since),
      last_seen_at: ago(seen),
      revision: 1,
      judgments: [],
      tickets: [],
      episodes: [{ id: id(200 + n), started_at: ago(since) }],
    }
  }

  const errorRate = alert(
    1,
    cluster,
    'critical',
    'More than 5 percent of requests fail',
    'api.example.com answered 7 percent of the requests of the last 10 minutes with a 5xx status.',
    42,
    2,
    { alertname: 'HighErrorRate', instance: 'api.example.com', namespace: 'shop' },
  )
  errorRate.link = 'https://prometheus.example.com/graph'
  errorRate.revision = 2
  errorRate.judgments = [
    {
      judge: { kind: 'builtin', name: 'claude-haiku-5-5' },
      revision: 2,
      relevant: true,
      needs_person: true,
      auto_resolvable: false,
      flapping: false,
      reason: 'Customers get errors from the API right now.',
      related_alert_ids: [id(102)],
      judged_at: ago(41),
    },
    {
      judge: { kind: 'api_token', name: 'Model' },
      revision: 1,
      relevant: true,
      needs_person: false,
      auto_resolvable: true,
      flapping: true,
      reason: '<b>A restart</b> often helped before.',
      related_alert_ids: [],
      judged_at: ago(30),
    },
  ]
  errorRate.episodes.push({
    id: id(300),
    started_at: ago(60 * 26),
    ended_at: ago(60 * 25),
    ending: 'resolved',
  })

  const disk = alert(
    2,
    cluster,
    'warning',
    'Disk of db-1.example.com is 85 percent full',
    'The volume /var/lib/postgresql has 15 GB left.',
    60 * 19,
    7,
    { alertname: 'DiskFillingUp', instance: 'db-1.example.com' },
  )
  const restarts = alert(3, cluster, 'info', 'A new node joined the cluster', '', 60 * 3, 12, {
    alertname: 'NodeAdded',
  })
  const site = alert(4, websites, 'critical', 'www.example.com', 'connect ETIMEDOUT', 18, 18, {
    type: 'http',
    hostname: 'www.example.com',
  })
  const job = alert(
    5,
    backup,
    'critical',
    'Nightly backup',
    'No ping within 86400 s plus 3600 s of grace.',
    95,
    1,
  )

  return {
    alerts: [errorRate, disk, restarts, site, job],
    sources: [
      {
        id: cluster.id,
        kind: 'alertmanager',
        name: 'Cluster',
        notify: false,
        stale_after_hours: 24,
        intake_url: `${apiUrl}/v1/intake/alertmanager`,
        last_delivery_at: ago(2),
        secret_set: true,
        created_at: ago(60 * 24 * 30),
      },
      {
        id: websites.id,
        kind: 'uptime_kuma',
        name: 'Websites',
        notify: false,
        stale_after_hours: 24,
        intake_url: `${apiUrl}/v1/intake/uptime-kuma`,
        last_delivery_at: ago(18),
        secret_set: true,
        created_at: ago(60 * 24 * 30),
      },
    ],
    heartbeats: [
      {
        id: backup.id,
        name: 'Nightly backup',
        interval_seconds: 86400,
        grace_seconds: 3600,
        state: 'down',
        last_ping_at: ago(60 * 26 + 35),
        deadline_at: ago(95),
        secret_set: true,
        created_at: ago(60 * 24 * 30),
      },
      {
        id: id(21),
        name: 'Uptime Kuma',
        interval_seconds: 60,
        grace_seconds: 120,
        state: 'up',
        last_ping_at: ago(0.5),
        deadline_at: ago(-2.5),
        secret_set: true,
        created_at: ago(60 * 24 * 30),
      },
    ],
    channels: [
      {
        id: id(30),
        kind: 'telegram',
        name: 'On call',
        chat_id: '-1001234567890',
        language: 'en-US',
        secret_set: true,
        created_at: ago(60 * 24 * 30),
      },
    ],
    targets: [{ id: id(50), kind: 'github', repository: 'example/shop', created_at: ago(60 * 24 * 7) }],
    tokens: [
      { id: id(40), name: 'Model', scope: 'judge', created_at: ago(60 * 24 * 7), last_used_at: ago(30) },
    ],
  }
}

// SPDX-License-Identifier: Elastic-2.0

// A small stand-in for the alert-board API, for the browser tests. It answers the calls of the web
// app and keeps the changes in memory. It is not a server.
// `POST /__mock/reset` puts the data back, `POST /__mock/empty` removes alerts, sources and
// Heartbeats, `POST /__mock/no-targets` removes the repositories, `POST /__mock/issues-off` refuses
// a new issue, `POST /__mock/unclear` makes the next issue unconfirmed, `POST /__mock/quiet` removes
// the alerts and `POST /__mock/alert` reports a new one. `POST /__mock/integrations` connects one
// Windkraft server with three projects, and `POST /__mock/keep-target` refuses the next removal of a
// target.
import { createServer, type IncomingMessage, type ServerResponse } from 'node:http'
import type { components } from '@alert-board/api-client'
import { id, me, orgId, seed, type State } from './data.ts'
import {
  accounts,
  appAccount,
  control,
  csrfValue,
  displayName,
  lastDeletion,
  sessionCookie,
} from './mock-accounts.ts'

const port = Number(process.env.E2E_API_PORT ?? 8791)
const self = `http://127.0.0.1:${port}`
// The address of the API in the ready configurations.
const publicUrl = 'https://api.example.com'

let state: State = seed(Date.now(), publicUrl)
let model: { name: string; country: string; protocol: string; endpoint: string } | undefined
let judgmentLanguage = 'en-US'
let enabled = false
type Automation = components['schemas']['WindkraftAutomation']
const defaults = (): Automation => ({
  enabled: false,
  state: 'new',
  daily_limit: 5,
  minimum_severity: 'info',
  tasks_today: 0,
  overrides: [],
  excluded_source_ids: [],
})
let automation = defaults()
let keepTarget = false
let counter = 1000
let unclear = false
let noApp = false
let issuesOff = false
/** What the last issue held, for the test to read at `GET /__mock/sent`. */
let sent: unknown = null
const streams = new Set<ServerResponse>()

function publish(event: 'alerts' | 'heartbeats') {
  for (const stream of streams) stream.write(`event: ${event}\ndata: {}\n\n`)
}

function send(response: ServerResponse, status: number, body?: unknown) {
  if (body === undefined) {
    response.writeHead(status).end()
    return
  }
  const type = status >= 400 ? 'application/problem+json' : 'application/json'
  response.writeHead(status, { 'Content-Type': type }).end(JSON.stringify(body))
}

const problem = (response: ServerResponse, status: number, code: string) =>
  send(response, status, { title: code, status, code })

async function read(request: IncomingMessage): Promise<Record<string, never>> {
  let text = ''
  for await (const chunk of request) text += chunk
  return text ? JSON.parse(text) : {}
}

const now = () => new Date().toISOString()

createServer(async (request, response) => {
  const url = new URL(request.url ?? '/', self)
  const path = url.pathname
  const method = request.method ?? 'GET'

  if (path === '/health') return send(response, 200, {})
  if (path === '/__mock/sent') return send(response, 200, sent)
  if (path === '/__mock/deletion') return send(response, 200, lastDeletion())
  if (path.startsWith('/__mock/')) {
    const action = path.slice('/__mock/'.length)
    control(action)
    if (action === 'reset') {
      state = seed(Date.now(), publicUrl)
      model = undefined
      judgmentLanguage = 'en-US'
      enabled = false
      automation = defaults()
    }
    if (action === 'empty') state = { ...state, alerts: [], sources: [], heartbeats: [] }
    if (action === 'quiet') state.alerts = []
    if (action === 'no-app') {
      noApp = true
      state.targets = []
    }
    if (action === 'reset') noApp = unclear = issuesOff = keepTarget = false
    if (action === 'keep-target') keepTarget = true
    if (action === 'integrations') {
      const [cluster, websites] = state.sources
      state.sources = [
        cluster!,
        { ...websites!, name: 'Uptime Kuma' },
        { ...cluster!, id: id(12), name: 'Webshop' },
      ]
      state.targets = ['infrastructure', 'monitoring', 'webshop'].map((project_name, n) => ({
        id: id(310 + n),
        kind: 'windkraft' as const,
        project_id: id(320 + n),
        project_name,
        server_url: 'https://windkraft.example.com',
        created_at: now(),
      }))
      automation = {
        enabled: true,
        default_target_id: id(310),
        state: 'new',
        daily_limit: 5,
        minimum_severity: 'warning',
        tasks_today: 2,
        overrides: [cluster!, websites!].map((source) => ({ source_id: source.id, target_id: id(310) })),
        excluded_source_ids: [id(12)],
      }
    }
    if (action === 'no-targets') state.targets = []
    if (action === 'unclear') unclear = true
    if (action === 'issues-off') issuesOff = true
    if (action === 'alert') {
      const first = state.alerts[0]!
      state.alerts.push({
        ...first,
        id: id(counter++),
        title: 'Certificate of shop.example.com expires in 5 days',
        severity: 'warning',
        started_at: now(),
        last_seen_at: now(),
      })
      publish('alerts')
    }
    if (action === 'namesake') {
      // A second token with the name of the first one judged too.
      const judged = state.alerts[0]!
      const external = judged.judgments.find((j) => j.judge.kind === 'api_token')!
      judged.judgments.push(
        { ...external, reason: 'The replaced token judged too.' },
        { ...external, judge: { kind: 'api_token', name: 'Other' } },
      )
    }
    if (action === 'reorder') {
      // All of them judged again, so the newest first is now the other way around.
      state.alerts[0]!.judgments.reverse()
      publish('alerts')
    }
    return send(response, 204)
  }

  if (await accounts(request, response, url, self)) return

  if (!request.headers.cookie?.includes(`${sessionCookie}=1`))
    return problem(response, 401, 'unauthenticated')
  if (method !== 'GET' && request.headers['x-csrf-token'] !== csrfValue)
    return problem(response, 403, 'forbidden')

  if (path === '/v1/me') return send(response, 200, { ...me, name: displayName() ?? undefined })
  const about = appAccount(path)
  if (about) return send(response, 200, about)

  const prefix = `/v1/organizations/${orgId}/`
  if (!path.startsWith(prefix)) return problem(response, 404, 'not_found')
  const [resource, item, action] = path.slice(prefix.length).split('/')

  if (resource === 'windkraft-automation') {
    if (method === 'GET')
      return send(response, 200, {
        ...automation,
        limit_reached: (automation.tasks_today ?? 0) >= automation.daily_limit,
      })
    const input = (await read(request)) as unknown as Automation
    const both = input.excluded_source_ids?.some((source) =>
      input.overrides.some((route) => route.source_id === source),
    )
    if ('tasks_today' in input || 'limit_reached' in input || both)
      return problem(response, 400, 'invalid_request')
    automation = {
      ...input,
      minimum_severity: input.minimum_severity ?? automation.minimum_severity,
      excluded_source_ids: input.excluded_source_ids ?? automation.excluded_source_ids,
      tasks_today: automation.tasks_today,
    }
    return send(response, 204)
  }
  if (resource === 'model-settings') {
    if (method === 'GET')
      return send(response, 200, {
        judgment_language: judgmentLanguage,
        edit: true,
        allow_own: true,
        enabled,
        shared_eligible: false,
        own_saved: !!model,
        has_key: !!model,
        budget_limited: true,
        source: model ? 'own' : 'none',
        ...model,
        ...(model ? { recipient: new URL(model.endpoint).host, selection: 'a'.repeat(64) } : {}),
      })
    if (item === 'test') return send(response, 200, { result: 'supported' })
    if (item === 'language') judgmentLanguage = String((await read(request))['judgment_language'])
    else if (item === 'activation') enabled = Boolean((await read(request))['enabled'])
    else {
      enabled = false
      if (method === 'DELETE') model = undefined
      else {
        const data = await read(request)
        model = {
          name: String(data['name']),
          country: String(data['country']),
          endpoint: String(data['endpoint']),
          protocol: String(data['protocol']),
        }
      }
    }
    return send(response, 204)
  }
  if (resource === 'events') {
    response.writeHead(200, { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-store' })
    response.write(': connected\n\n')
    streams.add(response)
    request.on('close', () => streams.delete(response))
    return
  }

  if (resource === 'alerts') {
    if (!item) {
      const items = state.alerts.filter(
        (alert) =>
          (!url.searchParams.has('state') || alert.state === url.searchParams.get('state')) &&
          (!url.searchParams.has('severity') || alert.severity === url.searchParams.get('severity')) &&
          (!url.searchParams.has('source_id') || alert.source.id === url.searchParams.get('source_id')),
      )
      return send(response, 200, { items })
    }
    const alert = state.alerts.find((a) => a.id === item)
    if (!alert) return problem(response, 404, 'not_found')
    if (action === 'tickets') {
      const body = (await read(request)) as unknown as { target_id: string; title: string; body: string }
      const target = state.targets.find((t) => t.id === body.target_id)
      if (!target) return problem(response, 404, 'not_found')
      const ticket = {
        id: id(counter++),
        episode_id: alert.episodes[0]!.id,
        target_id: target.id,
        kind: target.kind,
        repository: target.repository,
        project_name: target.project_name,
        created_at: now(),
      }
      if (issuesOff) {
        return send(response, 502, {
          title: 'The issue was not confirmed',
          status: 502,
          code: 'target_failed',
          reason: 'issues_off',
          detail: 'Issues are switched off in this repository.',
        })
      }
      if (unclear) {
        unclear = false
        // Asked for long enough ago that it can be tried again.
        alert.tickets.unshift({ ...ticket, created_at: new Date(Date.now() - 120_000).toISOString() })
        publish('alerts')
        return send(response, 502, {
          title: 'The issue was not confirmed',
          status: 502,
          code: 'target_failed',
          reason: target.kind === 'windkraft' ? 'windkraft_unclear' : 'unclear',
          detail: 'GitHub did not answer clearly, so the issue may exist.',
        })
      }
      sent = body
      const created = {
        ...ticket,
        number: 12,
        url: target.kind === 'windkraft' ? undefined : `https://github.com/${target.repository}/issues/12`,
      }
      alert.tickets = [created, ...alert.tickets.filter((t) => t.number)]
      publish('alerts')
      return send(response, 201, created)
    }
    if (action === 'resolve') {
      alert.state = 'resolved'
      alert.ended_at = now()
      alert.episodes[0]!.ended_at = now()
      alert.episodes[0]!.ending = 'manual'
      publish('alerts')
    }
    if (action === 'acknowledgment' || action === 'silence') {
      if (action === 'acknowledgment') {
        if (method === 'DELETE') delete alert.acknowledged_at
        else alert.acknowledged_at ??= now()
      } else if (method === 'DELETE') delete alert.silenced_until
      else alert.silenced_until = ((await read(request)) as unknown as { until: string }).until
      publish('alerts')
      if (method === 'DELETE') return send(response, 204)
    }
    return send(response, 200, alert)
  }

  if (resource === 'sources') {
    const source = state.sources.find((s) => s.id === item)
    if (!item && method === 'GET') return send(response, 200, { items: state.sources })
    if (!item) {
      const body = await read(request)
      const created = {
        id: id(counter++),
        notify: false,
        stale_after_hours: 24,
        intake_url: `${publicUrl}/v1/intake/${body['kind'] === 'uptime_kuma' ? 'uptime-kuma' : body['kind']}`,
        secret_set: true,
        created_at: now(),
        ...(body as object),
      } as State['sources'][number]
      state.sources.push(created)
      return send(response, 201, { source: created, token: 'abs_example-token' })
    }
    if (!source) return problem(response, 404, 'not_found')
    if (action === 'token') return send(response, 200, { source, token: 'abs_new-example-token' })
    if (method === 'DELETE') {
      state.sources = state.sources.filter((s) => s !== source)
      return send(response, 204)
    }
    Object.assign(source, await read(request))
    return send(response, 200, source)
  }

  if (resource === 'heartbeats') {
    const heartbeat = state.heartbeats.find((h) => h.id === item)
    const pingUrl = `${publicUrl}/v1/pings/abp_example-secret`
    if (!item && method === 'GET') return send(response, 200, { items: state.heartbeats })
    if (!item) {
      const created = {
        id: id(counter++),
        state: 'waiting',
        secret_set: true,
        created_at: now(),
        ...((await read(request)) as object),
      } as State['heartbeats'][number]
      state.heartbeats.push(created)
      return send(response, 201, { heartbeat: created, ping_url: pingUrl })
    }
    if (!heartbeat) return problem(response, 404, 'not_found')
    if (action === 'token') return send(response, 200, { heartbeat, ping_url: pingUrl })
    if (method === 'DELETE') {
      state.heartbeats = state.heartbeats.filter((h) => h !== heartbeat)
      return send(response, 204)
    }
    const { paused, ...changes } = (await read(request)) as { paused?: boolean }
    Object.assign(heartbeat, changes)
    if (paused !== undefined) heartbeat.state = paused ? 'paused' : 'waiting'
    return send(response, 200, heartbeat)
  }

  if (resource === 'channels') {
    const channel = state.channels.find((c) => c.id === item)
    if (!item && method === 'GET') return send(response, 200, { items: state.channels })
    if (!item) {
      const { bot_token: _, ...body } = (await read(request)) as { bot_token?: string }
      const created = { id: id(counter++), kind: 'telegram', secret_set: true, created_at: now(), ...body }
      state.channels.push(created as State['channels'][number])
      return send(response, 201, created)
    }
    if (!channel) return problem(response, 404, 'not_found')
    if (action === 'test') return problem(response, 502, 'channel_failed')
    if (method === 'DELETE') {
      state.channels = state.channels.filter((c) => c !== channel)
      return send(response, 204)
    }
    Object.assign(channel, await read(request))
    return send(response, 200, channel)
  }

  if (resource === 'targets') {
    if (!item) {
      return send(response, 200, {
        items: state.targets,
        github_install_url: noApp
          ? undefined
          : 'https://github.com/apps/alert-board-example/installations/new',
      })
    }
    if (item === 'windkraft') {
      const input = await read(request)
      if (input['token'] === 'wkp_full')
        return send(response, 502, {
          title: 'Access',
          status: 502,
          code: 'target_failed',
          reason: 'windkraft_access',
        })
      const project = { id: id(301), name: 'Shop' }
      if (action === 'projects') return send(response, 200, { items: [project] })
      const target = {
        id: id(counter++),
        kind: 'windkraft' as const,
        project_id: project.id,
        project_name: project.name,
        server_url: String(input['server_url']),
        created_at: now(),
      }
      // The same project again only replaces its token.
      const known = state.targets.find(
        (t) => t.project_id === target.project_id && t.server_url === target.server_url,
      )
      if (!known) state.targets.push(target)
      return send(response, 201, known ?? target)
    }
    if (item === 'github') {
      const { repository, locale } = (await read(request)) as unknown as {
        repository: string
        locale: string
      }
      // Stands in for the way through GitHub and back.
      state.targets.push({ id: id(counter++), kind: 'github', repository, created_at: now() })
      return send(response, 200, {
        authorize_url: `${request.headers.origin}/${locale}/integrations?added=1`,
      })
    }
    if (keepTarget) {
      keepTarget = false
      return problem(response, 503, 'unavailable')
    }
    state.targets = state.targets.filter((t) => t.id !== item)
    // As on the server: without its default project the tasks stop, and a source stays blocked.
    if (automation.default_target_id === item)
      automation = { ...automation, enabled: false, default_target_id: undefined }
    automation.overrides = automation.overrides.map((route) =>
      route.target_id === item ? { ...route, blocked: true } : route,
    )
    return send(response, 204)
  }

  if (resource === 'tokens') {
    if (!item && method === 'GET') return send(response, 200, { items: state.tokens })
    if (!item) {
      const token = {
        id: id(counter++),
        created_at: now(),
        scope: 'read' as const,
        ...((await read(request)) as unknown as { name: string; scope?: 'read' | 'judge' }),
      }
      state.tokens.push(token)
      return send(response, 201, { token, value: 'abt_example-token' })
    }
    const token = state.tokens.find((t) => t.id === item)
    if (!token) return problem(response, 404, 'not_found')
    token.revoked_at = now()
    return send(response, 204)
  }

  return problem(response, 404, 'not_found')
}).listen(port, '127.0.0.1', () => {
  console.log(`Mock API on ${self}`)
})

// SPDX-License-Identifier: Elastic-2.0

// A small stand-in for the alert-board API, for the browser tests. It answers the calls of the web
// app and keeps the changes in memory. It is not a server.
// `POST /__mock/reset` puts the data back, `POST /__mock/empty` removes alerts, sources and
// Heartbeats, `POST /__mock/quiet` removes the alerts and `POST /__mock/alert` reports a new one.
import { createServer, type IncomingMessage, type ServerResponse } from 'node:http'
import { id, me, orgId, seed, type State } from './data.ts'

const port = Number(process.env.E2E_API_PORT ?? 8791)
const appOrigin = process.env.E2E_APP_ORIGIN ?? 'http://127.0.0.1:4191'
const self = `http://127.0.0.1:${port}`
// The address of the API in the ready configurations.
const publicUrl = 'https://api.example.com'
const cookie = 'mock_session'

let state: State = seed(Date.now(), publicUrl)
let counter = 1000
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

  response.setHeader('Access-Control-Allow-Origin', appOrigin)
  response.setHeader('Access-Control-Allow-Credentials', 'true')
  response.setHeader('Vary', 'Origin')
  if (method === 'OPTIONS') {
    response.setHeader('Access-Control-Allow-Methods', 'GET, POST, PATCH, DELETE')
    response.setHeader('Access-Control-Allow-Headers', 'Content-Type')
    return send(response, 204)
  }

  if (path === '/health') return send(response, 200, {})
  if (path.startsWith('/__mock/')) {
    const action = path.slice('/__mock/'.length)
    if (action === 'reset') state = seed(Date.now(), publicUrl)
    if (action === 'empty') state = { ...state, alerts: [], sources: [], heartbeats: [] }
    if (action === 'quiet') state.alerts = []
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

  if (path === '/v1/auth/login') {
    response.writeHead(302, {
      'Set-Cookie': `${cookie}=1; Path=/; HttpOnly; SameSite=Lax`,
      Location: `${appOrigin}/${url.searchParams.get('locale') ?? 'en-US'}`,
    })
    return response.end()
  }

  if (!request.headers.cookie?.includes(`${cookie}=1`)) return problem(response, 401, 'unauthenticated')

  if (path === '/v1/auth/logout') {
    response.setHeader('Set-Cookie', `${cookie}=; Path=/; Max-Age=0`)
    return send(response, 204)
  }
  if (path === '/v1/me') return send(response, 200, me)

  const prefix = `/v1/organizations/${orgId}/`
  if (!path.startsWith(prefix)) return problem(response, 404, 'not_found')
  const [resource, item, action] = path.slice(prefix.length).split('/')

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
        intake_url: `${publicUrl}/v1/intake/${body['kind'] === 'uptime_kuma' ? 'uptime-kuma' : 'alertmanager'}`,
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
      const created = { id: id(counter++), kind: 'telegram', created_at: now(), ...body }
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

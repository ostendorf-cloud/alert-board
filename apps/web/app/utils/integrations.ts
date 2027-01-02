// SPDX-License-Identifier: Elastic-2.0

import type { Target } from '@alert-board/api-client'

export interface WindkraftServer {
  url: string
  host: string
  projects: Target[]
}

/** The address of a server without its scheme. */
export function serverHost(url: string): string {
  return url.replace(/^https:\/\//, '')
}

/** The projects by server, in the order in which the servers first appear. */
export function windkraftServers(projects: Target[]): WindkraftServer[] {
  const servers = new Map<string, WindkraftServer>()
  for (const project of projects) {
    const url = project.server_url ?? ''
    const server = servers.get(url) ?? { url, host: serverHost(url), projects: [] }
    server.projects.push(project)
    servers.set(url, server)
  }
  return [...servers.values()]
}

/** The values of `?panel=` beside the address of a server. */
export const githubPanel = 'github'
export const newServerPanel = 'windkraft-new'

/** The panel that the address names. An unknown value opens none. */
export function openPanel(value: unknown, servers: WindkraftServer[]): string | null {
  if (value === githubPanel || value === newServerPanel) return value
  return servers.find((server) => server.url === value)?.url ?? null
}

export const githubHost = 'github.com'

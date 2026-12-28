// SPDX-License-Identifier: Elastic-2.0

// Serves the export of the image for the browser tests, like static-server in the mode `site` with
// build/docs/static-server.yaml. It writes the values of the placeholders into a copy in memory, so
// the export on the disk stays as the build left it, and other checks can read it at the same time.
import { createHash } from 'node:crypto'
import { readdirSync, readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { extname, join, posix, relative, sep } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('../../.output/public', import.meta.url))

const values: Record<string, string> = {
  imprint_url: 'https://example.com/imprint',
  privacy_url: 'https://example.com/privacy',
}
// The files of `origin_with_base` in build/docs/static-server.yaml.
const originWithBase = ['llms.txt', 'llms-full.txt', 'rss.xml']

const types: Record<string, string> = {
  '.css': 'text/css; charset=utf-8',
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json',
  '.md': 'text/markdown; charset=utf-8',
  '.png': 'image/png',
  '.svg': 'image/svg+xml',
  '.txt': 'text/plain; charset=utf-8',
  '.wasm': 'application/wasm',
  '.xml': 'application/xml',
}
const texts = ['.css', '.html', '.js', '.json', '.md', '.svg', '.txt', '.xml']

function substitute(name: string, text: string, origin: string, basePath: string): string {
  let out = text
  for (const slash of ['/', '\\u002F', '\\/']) {
    const written = (value: string) => value.replaceAll('/', slash)
    const base = written('/__ss_base__')
    const token = (key: string) => written(`https://__ss_${key}__.invalid`)
    // A module of the build adds the base path to an address that has it already.
    out = out
      .replaceAll(base + base, base)
      .replaceAll(token('origin') + base, written(origin + basePath))
      .replaceAll(token('origin'), written(originWithBase.includes(name) ? origin + basePath : origin))
      .replaceAll(`${base}${slash}`, written(`${basePath}/`))
      .replaceAll(base, written(basePath || '/'))
    for (const [key, value] of Object.entries(values)) out = out.replaceAll(token(key), written(value))
  }
  return out
}

function readExport(origin: string, basePath: string): Map<string, Buffer> {
  const files = new Map<string, Buffer>()
  for (const entry of readdirSync(root, { recursive: true, withFileTypes: true })) {
    if (!entry.isFile()) continue
    const path = join(entry.parentPath, entry.name)
    const name = relative(root, path).split(sep).join('/')
    const content = readFileSync(path)
    files.set(
      name,
      texts.includes(extname(name))
        ? Buffer.from(substitute(name, content.toString(), origin, basePath))
        : content,
    )
  }
  return files
}

function policy(html: string): string {
  const hashes = (tag: string) =>
    [...html.matchAll(new RegExp(`<${tag}(?![^>]*\\ssrc=)([^>]*)>([\\s\\S]*?)</${tag}>`, 'g'))]
      .filter((match) => !match[1]!.includes('application/'))
      .map((match) => `'sha256-${createHash('sha256').update(match[2]!).digest('base64')}'`)
      .join(' ')
  return [
    "default-src 'self'",
    `script-src 'self' 'wasm-unsafe-eval' ${hashes('script')}`,
    `style-src 'self' ${hashes('style')}`,
    "style-src-attr 'unsafe-inline'",
    "img-src 'self' data:",
    "frame-ancestors 'none'",
  ].join('; ')
}

/** Serves the export below the basePath on a free port. */
export async function serveExport(basePath: string): Promise<{ origin: string; close: () => Promise<void> }> {
  let origin = ''
  let files = new Map<string, Buffer>()
  const server = createServer((request, response) => {
    const url = new URL(request.url ?? '/', origin)
    const path = posix.normalize(decodeURIComponent(url.pathname))
    if (basePath && path === basePath) {
      response.writeHead(301, { Location: `${basePath}/${url.search}` }).end()
      return
    }
    let name = path.startsWith(`${basePath}/`) ? path.slice(basePath.length + 1) : null
    if (name && !name.endsWith('/') && files.has(`${name}/index.html`)) {
      response.writeHead(301, { Location: `${basePath}/${name}/${url.search}` }).end()
      return
    }
    if (name === '' || name?.endsWith('/')) name += 'index.html'
    const found = name !== null && name !== '404.html' && files.has(name)
    const served = found ? name! : '404.html'
    const content = files.get(served)!
    const suffix = extname(served)
    response.writeHead(found ? 200 : 404, {
      'Content-Type': types[suffix] ?? 'application/octet-stream',
      ...(suffix === '.html' ? { 'Content-Security-Policy': policy(content.toString()) } : {}),
    })
    response.end(content)
  })
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  origin = `http://127.0.0.1:${(server.address() as AddressInfo).port}`
  files = readExport(origin, basePath)
  return {
    origin,
    close: () =>
      new Promise((resolve) => {
        server.close(() => resolve())
        server.closeAllConnections()
      }),
  }
}

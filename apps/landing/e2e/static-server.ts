// SPDX-License-Identifier: Elastic-2.0

// Serves the build of the image for the browser tests, like static-server: it writes addresses into
// the files in place of the placeholders of build/landing/build.env, and it sends a
// Content-Security-Policy that allows inline scripts and styles only by their hash. As static-server does, it
// removes the elements of an empty address. E2E_LANDING_EMPTY=1 empties every optional address.
import { createHash } from 'node:crypto'
import { createServer } from 'node:http'
import { readFile, stat } from 'node:fs/promises'
import { extname, join, normalize } from 'node:path'
import { fileURLToPath } from 'node:url'

const port = Number(process.env.E2E_LANDING_PORT ?? 4192)
const empty = process.env.E2E_LANDING_EMPTY === '1'
const root = fileURLToPath(new URL('../.output/public', import.meta.url))

// The addresses an operator may leave empty.
const addresses: [string, string][] = [
  ['https://__ss_docs_url__.invalid', 'https://docs.example.com'],
  ['https://__ss_repository_url__.invalid', 'https://git.example.com/alert-board'],
  ['https://__ss_imprint_url__.invalid', 'https://example.com/imprint'],
  ['https://__ss_privacy_url__.invalid', 'https://example.com/privacy'],
]

// The longer placeholder first: it holds the shorter one.
const settings: [string, string][] = [
  ['https://__ss_origin__.invalid/__ss_base__', 'https://alert-board.dev'],
  ...addresses.map(([from, to]): [string, string] => [from, empty ? '' : to]),
  ['/__ss_base__', ''],
]

const types: Record<string, string> = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.txt': 'text/plain; charset=utf-8',
  '.xml': 'application/xml',
}

async function find(pathname: string): Promise<string | null> {
  const clean = normalize(decodeURIComponent(pathname)).replace(/^(\.\.[/\\])+/, '')
  for (const candidate of [join(root, clean), join(root, clean, 'index.html')]) {
    if (!candidate.startsWith(root)) continue
    try {
      if ((await stat(candidate)).isFile()) return candidate
    } catch {
      // Try the next candidate.
    }
  }
  return null
}

// Removes every element with an attribute that holds the placeholder of an address, with its
// content, as static-server does for an empty address. Comments outside stay. Here all addresses are
// empty or none is, so data-ss-any needs no rule of its own.
function removeElements(html: string): string {
  const tag = /<!--[\s\S]*?-->|<(script|style)\b[\s\S]*?<\/\1>|<(\/?)([a-z][\w-]*)((?:"[^"]*"|[^">])*)>/g
  let result = ''
  let kept = 0
  let removed: { name: string; depth: number } | null = null
  for (const match of html.matchAll(tag)) {
    const [text, , slash, name, attributes] = match
    if (!name) continue
    if (removed) {
      if (name === removed.name) removed.depth += slash ? -1 : 1
      if (removed.depth > 0) continue
      kept = match.index + text.length
      removed = null
    } else if (addresses.some(([placeholder]) => attributes!.includes(placeholder))) {
      result += html.slice(kept, match.index)
      kept = match.index + text.length
      if (!['link', 'meta', 'img'].includes(name)) removed = { name, depth: 1 }
    }
  }
  return result + html.slice(kept)
}

function policy(html: string): string {
  const hash = (text: string) => `'sha256-${createHash('sha256').update(text).digest('base64')}'`
  const hashes = [...html.matchAll(/<script(?![^>]*\ssrc=)([^>]*)>([\s\S]*?)<\/script>/g)]
    .filter((match) => !match[1]!.includes('application/'))
    .map((match) => hash(match[2]!))
  const styles = [...html.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((match) => hash(match[1]!))
  return [
    "default-src 'self'",
    `script-src 'self' ${hashes.join(' ')}`,
    `style-src 'self' ${styles.join(' ')}`,
    "style-src-attr 'unsafe-inline'",
    "img-src 'self' data:",
    "frame-ancestors 'none'",
  ].join('; ')
}

createServer(async (request, response) => {
  const url = new URL(request.url ?? '/', `http://127.0.0.1:${port}`)
  const file = await find(url.pathname)
  const path = file ?? join(root, '404.html')
  let content: Buffer | string = await readFile(path)
  if (['.html', '.js', '.css', '.json', '.txt', '.xml'].includes(extname(path))) {
    let source = content.toString()
    if (empty && extname(path) === '.html') source = removeElements(source)
    content = settings.reduce((text, [from, to]) => text.replaceAll(from, to), source)
  }
  response.writeHead(file ? 200 : 404, {
    'Content-Type': types[extname(path)] ?? 'application/octet-stream',
    ...(extname(path) === '.html' ? { 'Content-Security-Policy': policy(content.toString()) } : {}),
  })
  response.end(content)
}).listen(port, '127.0.0.1', () => {
  console.log(`Landing page on http://127.0.0.1:${port}`)
})

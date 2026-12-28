// SPDX-License-Identifier: Elastic-2.0

import assert from 'node:assert/strict'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join, relative } from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { defaultPages } from '../build/default-locale-aliases.ts'

const root = fileURLToPath(new URL('../.output/public', import.meta.url))
const base = '/__ss_base__'
const pages = readdirSync(root, { recursive: true, withFileTypes: true })
  .filter((entry) => entry.isFile() && entry.name === 'index.html')
  .map((entry) => relative(root, join(entry.parentPath, entry.name)))

function targets(file: string): string[] {
  const html = readFileSync(join(root, file), 'utf8')
  if (!html.includes('http-equiv="refresh"')) return []
  return [...html.matchAll(/(?:content="0; url=|location\.replace\(")([^"]*)/g)].map((match) => match[1]!)
}

test('every redirect page leads to a page below the base path', () => {
  const redirects = pages.filter((file) => targets(file).length > 0)
  assert.ok(redirects.length > 0)
  for (const file of redirects) {
    for (const target of targets(file)) {
      assert.ok(target.startsWith(`${base}/`), `${file} leads to ${target}`)
      assert.ok(!target.includes('en-US'), `${file} leads to ${target}`)
      const page = join(root, target.slice(base.length), 'index.html')
      assert.ok(existsSync(page), `${file} leads to ${target}, which has no page`)
    }
  }
})

test('every English page has one address with the prefix, and no sitemap lists it', () => {
  const english = defaultPages(pages, ['en-US', 'de-DE'], 'en-US')
  assert.ok(english.includes(''))
  assert.ok(english.includes('getting-started/run-alert-board'))
  assert.ok(english.some((page) => page.startsWith('api/')))
  const aliases = pages.filter((file) => file.startsWith('en-US/'))
  assert.deepEqual(aliases.sort(), english.map((page) => join('en-US', page, 'index.html')).sort())
  assert.doesNotMatch(readFileSync(join(root, '__sitemap__/en-US.xml'), 'utf8'), /<loc>[^<]*\/en-US/)
})

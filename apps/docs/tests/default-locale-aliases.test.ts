// SPDX-License-Identifier: Elastic-2.0

import assert from 'node:assert/strict'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { test } from 'node:test'
import { defaultPages, redirectPage, withBasePath, writeRedirects } from '../build/default-locale-aliases.ts'

const locales = ['en-US', 'de-DE']

test('defaultPages takes the pages of the default language and nothing else', () => {
  const files = [
    'index.html',
    'guides/x/index.html',
    'api/alerts/listalerts/index.html',
    'de-DE/index.html',
    'de-DE/guides/x/index.html',
    'en-US/guides/x/index.html',
    '_nuxt/index.html',
    'devtools/index.html',
    '200.html',
    '404.html',
    'guides/x.md',
    'guides/x/_payload.json',
    'favicon.svg',
  ]
  assert.deepEqual(defaultPages(files, locales, 'en-US'), ['', 'guides/x', 'api/alerts/listalerts'])
})

test('withBasePath adds the base path once, and only to a redirect page', () => {
  assert.equal(withBasePath(redirectPage('/guides/x'), '/docs'), redirectPage('/docs/guides/x'))
  assert.equal(withBasePath(redirectPage('/docs/guides/x'), '/docs'), redirectPage('/docs/guides/x'))
  assert.equal(withBasePath(redirectPage('/guides/x'), ''), redirectPage('/guides/x'))
  const page = '<!DOCTYPE html><html><head><title>x</title></head><body>content="0; url=/x"</body></html>'
  assert.equal(withBasePath(page, '/docs'), page)
})

test('writeRedirects adds a redirect for every page, and a second run changes nothing', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'docs-aliases-'))
  t.after(() => rm(dir, { recursive: true }))
  for (const [file, text] of Object.entries({
    'index.html': redirectPage('/docs/guides/x'),
    'guides/index.html': redirectPage('/guides/x'),
    'guides/x/index.html': '<!DOCTYPE html><html><head></head><body>x</body></html>',
    'de-DE/guides/x/index.html': '<!DOCTYPE html><html><head></head><body>x</body></html>',
  })) {
    await mkdir(dirname(join(dir, file)), { recursive: true })
    await writeFile(join(dir, file), text)
  }
  for (let run = 1; run <= 2; run++) {
    await writeRedirects(dir, locales, 'en-US', '/docs/')
    const read = (file: string) => readFile(join(dir, file), 'utf8')
    assert.equal(await read('en-US/index.html'), redirectPage('/docs/'))
    assert.equal(await read('en-US/guides/index.html'), redirectPage('/docs/guides'))
    assert.equal(await read('en-US/guides/x/index.html'), redirectPage('/docs/guides/x'))
    assert.equal(await read('guides/index.html'), redirectPage('/docs/guides/x'))
    await assert.rejects(read('en-US/de-DE/guides/x/index.html'))
    await assert.rejects(read('en-US/en-US/index.html'))
  }
})

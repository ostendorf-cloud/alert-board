// SPDX-License-Identifier: Elastic-2.0

import assert from 'node:assert/strict'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('../.output/public', import.meta.url))

test('a page payload marks the Markdown source and leaves its text to the exported file', () => {
  const sources = readdirSync(root, { recursive: true, encoding: 'utf8' })
    .filter((file) => file.endsWith('_payload.json'))
    .flatMap((file) => {
      const values = JSON.parse(readFileSync(join(root, file), 'utf8')) as unknown[]
      return values.flatMap((value) =>
        value !== null && typeof value === 'object' && 'rawbody' in value
          ? [{ file, source: values[value.rawbody as number] }]
          : [],
      )
    })
  assert.ok(sources.some(({ file }) => file.startsWith('api/')))
  assert.ok(sources.some(({ file }) => file.startsWith('de-DE/guides/')))
  for (const { file, source } of sources) assert.equal(source, '-', file)
  for (const { file } of sources.filter(
    ({ file }) => file.startsWith('api/') && file.split('/').length > 2,
  )) {
    assert.ok(existsSync(join(root, `${dirname(file)}.md`)), `${file} has no Markdown file`)
  }
})

// SPDX-License-Identifier: Elastic-2.0

// `task check:web-i18n`: both message files have the same keys and placeholders, every key is
// used, every key the code names exists and no template holds fixed text. The rules are in
// i18n-check-lib.ts, which the landing page runs on its own files too.
import { readdir, readFile } from 'node:fs/promises'
import { join, relative } from 'node:path'
import { fileURLToPath } from 'node:url'
import {
  alertStates,
  endings,
  heartbeatStates,
  severities,
  sourceKinds,
} from '../../../packages/api-client/src/index.ts'
import {
  checkFamilies,
  checkCopy,
  publicStrings,
  compareLocales,
  findFixedText,
  findUndefinedKeys,
  findUnused,
  findUsage,
  flatten,
  type Finding,
  type FindingKind,
  type Locale,
  type Messages,
} from './i18n-check-lib.ts'

const root = fileURLToPath(new URL('..', import.meta.url))
const sourceLocale = 'en-US'
const localeDir = join(root, 'i18n', 'locales')

async function walk(dir: string): Promise<string[]> {
  const files: string[] = []
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) files.push(...(await walk(path)))
    else files.push(path)
  }
  return files
}

const locales: Locale[] = []
for (const file of (await readdir(localeDir)).filter((name) => name.endsWith('.json')).sort()) {
  const messages = JSON.parse(await readFile(join(localeDir, file), 'utf8')) as Messages
  locales.push({ name: file.replace(/\.json$/, ''), messages: flatten(messages) })
}

const source = locales.find((locale) => locale.name === sourceLocale)
if (!source) {
  console.error(`The source locale ${sourceLocale} is missing in ${relative(root, localeDir)}.`)
  process.exit(1)
}
const sourceKeys = Object.keys(source.messages)

const codeFiles = (await walk(join(root, 'app'))).filter((file) => /\.(vue|ts)$/.test(file))
const sources = await Promise.all(codeFiles.map((file) => readFile(file, 'utf8')))

const findings: Finding[] = [
  ...locales.flatMap(({ name, messages }) => checkCopy(`i18n/locales/${name}.json`, messages, false)),
  ...compareLocales(
    source,
    locales.filter((locale) => locale !== source),
  ),
  ...findUnused(sourceKeys, findUsage(sources, sourceKeys)),
  // Every value of an enum of the contract has a text.
  ...checkFamilies(sourceKeys, [
    { prefix: 'severity', values: severities },
    { prefix: 'alertState', values: alertStates },
    { prefix: 'heartbeatState', values: heartbeatStates },
    { prefix: 'ending', values: endings },
    { prefix: 'sourceKind', values: sourceKinds, extra: ['heartbeat'] },
    { prefix: 'board.row', values: alertStates, extra: ['lastSeen'] },
  ]),
]
for (const file of ['shared/product.ts']) {
  const source = await readFile(join(root, file), 'utf8')
  findings.push(...checkCopy(file, publicStrings(file, source), false))
}
const defined = new Set(sourceKeys)
codeFiles.forEach((file, index) => {
  const text = sources[index] ?? ''
  const name = relative(root, file)
  findings.push(...findUndefinedKeys(name, text, defined))
  if (file.endsWith('.vue')) findings.push(...findFixedText(name, text))
})

const titles: Record<FindingKind, string> = {
  copy: 'Public copy',
  missing: 'Missing key',
  unknown: 'Key not in the source locale',
  empty: 'Empty text',
  placeholders: 'Placeholders differ',
  plural: 'Plural forms differ',
  unused: 'Unused key',
  'undefined-key': 'Key used in code but not defined',
  family: 'Value of the contract',
  'fixed-text': 'Fixed text in a template',
}
for (const finding of findings) {
  console.error(`${titles[finding.kind]}: ${finding.where}: ${finding.detail}`)
}
if (findings.length > 0) {
  console.error(`${findings.length} finding(s).`)
  process.exit(1)
}
console.log(`i18n is consistent: ${sourceKeys.length} keys in ${locales.length} locales.`)

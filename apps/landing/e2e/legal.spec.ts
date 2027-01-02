// SPDX-License-Identifier: Elastic-2.0

import { expectBrand } from './install'
import { expectVersion } from './version'
import AxeBuilder from '@axe-core/playwright'
import { expect, test as base, type Page } from '@playwright/test'
import { readFile } from 'node:fs/promises'
import { browserStorage, privacySections } from '../app/legal/text.ts'
import { substitute } from './placeholders.ts'

// The server of this suite has an invented operator and model provider, and every privacy switch
// is on. Every test fails on a console error or a warning, and a violation of the
// Content-Security-Policy is one.
const test = base.extend({
  page: async ({ page }, use) => {
    const problems: string[] = []
    page.on('console', (message) => {
      if (message.type() === 'error' || message.type() === 'warning') problems.push(message.text())
    })
    page.on('pageerror', (error) => problems.push(error.message))
    await use(page)
    expect(problems).toEqual([])
  },
})

const locales = ['en-US', 'de-DE'] as const
type Locale = (typeof locales)[number]
const disclosure = {
  'en-US': {
    scope: 'The following details apply only to the shared model.',
    provider: 'The provider of the model, and with that the recipient of this data: Example Model Provider.',
    country: 'Country: Ireland.',
    sentence:
      'The provider may transfer model data outside the EU (possible destination: United States) and its terms specify EU Standard Contractual Clauses where required.',
    safeguard: 'EU Standard Contractual Clauses',
  },
  'de-DE': {
    scope: 'Die folgenden Angaben gelten nur für das gemeinsame Modell.',
    provider: 'Anbieter des Modells und damit Empfänger dieser Daten: Example Model Provider.',
    country: 'Land: Irland.',
    sentence:
      'Der Anbieter kann Daten für das Modell aus der EU übermitteln (mögliches Zielland: Vereinigte Staaten) und sieht in seinen Bedingungen, soweit erforderlich, EU-Standardvertragsklauseln vor.',
    safeguard: 'EU-Standardvertragsklauseln',
  },
}

async function expectDisclosure(page: Page, locale: Locale, mode: string) {
  const words = disclosure[locale]
  const model = page.locator('section#model')
  const paragraphs = privacySections[locale].find((section) => section.id === 'model')!.paragraphs
  const expected = [...paragraphs] as string[]
  if (mode !== 'none') {
    expected.push(words.scope, mode === 'name' ? words.provider : words.provider + ' ' + words.country)
  }
  if (mode === 'full') expected.push(words.sentence)
  await expect(model.locator('p')).toHaveText(expected)
  const links = model.getByRole('link')
  await expect(links).toHaveCount(mode === 'full' ? 1 : 0)
  if (mode === 'full') {
    await expect(links).toHaveText(words.safeguard)
    await expect(links).toHaveAttribute('href', 'https://example.com/terms')
  }
  expect(await page.content()).not.toContain('__ss_')
}

for (const mode of ['full', 'country', 'name', 'none']) {
  for (const javaScriptEnabled of [false, true]) {
    test.describe(`provider ${mode}, JavaScript ${javaScriptEnabled}`, () => {
      test.use({ javaScriptEnabled, extraHTTPHeaders: mode === 'full' ? {} : { 'x-test-provider': mode } })
      test('shows the configured disclosure in both languages', async ({ page }) => {
        for (const locale of locales) {
          const response = await page.goto(`/${locale}/privacy/`)
          expect(await response!.text()).not.toContain('__ss_')
          if (javaScriptEnabled) await hydrated(page)
          await expectDisclosure(page, locale, mode)
        }
      })
    })
  }
}

const titles = {
  'en-US': { imprint: 'Imprint', privacy: 'Privacy policy' },
  'de-DE': { imprint: 'Impressum', privacy: 'Datenschutzerklärung' },
}
const blocks = {
  'en-US': [
    'Hosting on a rented server',
    'Delivery through Cloudflare',
    'Copies at Hetzner',
    'Server log files',
  ],
  'de-DE': [
    'Hosting auf einem gemieteten Server',
    'Auslieferung über Cloudflare',
    'Kopien bei Hetzner',
    'Server-Log-Dateien',
  ],
}
const dispute = {
  'en-US': 'dispute resolution proceedings before a consumer arbitration board',
  'de-DE': 'Streitbeilegungsverfahren vor einer Verbraucherschlichtungsstelle',
}
const copies = { 'en-US': 'for up to 30 days', 'de-DE': 'noch bis zu 30 Tage' }
const mail = { 'en-US': 'mail server that we operate', 'de-DE': 'Mailserver verarbeitet' }

/** The address of a page. The file server adds a slash to the address of a folder. */
const address = (locale: string, path: string) => new RegExp(`/${locale}${path}/$`)

/** The page has hydrated: the menu of the language opens only then. */
async function hydrated(page: Page) {
  await expect(async () => {
    await page
      .getByRole('banner')
      .getByRole('button', { name: /^(Language|Sprache)/ })
      .click()
    await expect(page.getByRole('menuitemradio').first()).toBeVisible({ timeout: 1000 })
  }).toPass({ timeout: 15_000 })
  await page.keyboard.press('Escape')
  await expect(page.getByRole('menuitemradio')).toHaveCount(0)
}

async function expectAccessible(page: Page) {
  for (const scheme of ['light', 'dark'] as const) {
    // Each theme loads the page anew: a switch on a loaded page is measured in the middle of the
    // transition of its colors.
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
    await page.reload()
    await hydrated(page)
    const result = await new AxeBuilder({ page })
      .withTags(['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa'])
      .analyze()
    expect(result.violations.map((v) => `${scheme} ${v.id}: ${v.help}`)).toEqual([])
  }
}

for (const locale of locales) {
  for (const name of ['imprint', 'privacy'] as const) {
    test(`the ${name} page names the operator in ${locale}`, async ({ page }) => {
      await page.goto(`/${locale}/${name}/`)
      await expectBrand(page)
      await hydrated(page)
      const main = page.getByRole('main')
      await expect(page.getByRole('heading', { level: 1 })).toHaveText(titles[locale][name])
      await expect(main.getByText('Example Operator').first()).toBeVisible()
      await expect(main.getByRole('link', { name: 'legal@example.com' }).first()).toBeVisible()
      if (name === 'imprint') await expect(main).toContainText(dispute[locale])
      await expect(page.locator('link[rel="canonical"]')).toHaveAttribute(
        'href',
        `https://alert-board.dev/${locale}/${name}/`,
      )
      expect(await page.content()).not.toContain('__ss_')
      await expectAccessible(page)
    })

    test(`the ${name} page fits a phone in ${locale}`, async ({ page }) => {
      await page.setViewportSize({ width: 360, height: 800 })
      await page.goto(`/${locale}/${name}/`)
      await hydrated(page)
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360)
    })
  }

  test(`the privacy page has every own section and the shared blocks in ${locale}`, async ({ page }) => {
    await page.goto(`/${locale}/privacy/`)
    await hydrated(page)
    for (const heading of blocks[locale]) {
      await expect(page.getByRole('heading', { name: heading })).toBeVisible()
    }
    await expect(page.getByText(mail[locale])).toBeVisible()
    await expect(page.locator('section#copies-at-hetzner')).toHaveCount(1)
    const telegram = page.locator('section#telegram')
    await expect(telegram).toContainText(
      locale === 'de-DE'
        ? 'Wenn zu einem Alert eine Begründung der Einschätzung gespeichert ist, kann sie in der Nachricht und im Eintrag zu diesem Alert in der täglichen Übersicht stehen.'
        : 'When a stored judgment reason is available, we may include it in the alert message and in that alert’s entry in the daily summary.',
    )
    await expect(telegram).toContainText(
      locale === 'de-DE'
        ? 'Die Begründung kann Angaben aus dem Alert wiedergeben, etwa seine Beschreibung oder Labels.'
        : 'The reason may repeat information from the alert, such as its description or labels.',
    )
    await expect(page.locator('section#windkraft').getByRole('heading')).toHaveText(
      locale === 'de-DE' ? 'Automatische Windkraft-Aufgaben' : 'Automatic Windkraft tasks',
    )
    await expect(page.locator('section#windkraft')).toContainText(
      locale === 'de-DE' ? 'Leserechten' : 'read access',
    )
    await expect(page.locator('section#copies-at-hetzner')).toContainText(copies[locale])
    for (const section of privacySections[locale]) {
      const element = page.locator(`section#${section.id}`)
      await expect(element.getByRole('heading', { level: 2 })).toHaveText(section.title)
      await expect(
        element.locator('p:not([data-model-scope], [data-model-provider], [data-model-transfer])'),
      ).toHaveText([...section.paragraphs])
    }
    await expect(page.locator('section#model')).toContainText(
      locale === 'de-DE' ? 'eigenen Vertrag' : 'own contract',
    )
    await expectDisclosure(page, locale, 'full')
    for (const paragraph of browserStorage[locale]) {
      await expect(page.locator('section#local-storage')).toContainText(paragraph)
    }
  })
}

for (const locale of locales) {
  test(`the privacy page names no copies without the number of days in ${locale}`, async () => {
    const file = new URL(`../.output/public/${locale}/privacy/index.html`, import.meta.url)
    const html = substitute(await readFile(file, 'utf8'), '.html', 'https://alert-board.dev', {
      operator_name: 'Example Operator',
      operator_street: 'Example Street 1',
      operator_postal_code: '12345',
      operator_city: 'Example City',
      operator_email: 'legal@example.com',
    })
    expect(html).toContain('id="retention"')
    expect(html).not.toContain('id="copies-at-hetzner"')
  })
}

test('a visit stores no language, and a choice is kept without a cookie', async ({ page, context }) => {
  await page.goto('/en-US/privacy/')
  await expectVersion(page, 'en-US')
  await hydrated(page)
  expect(await context.cookies()).toEqual([])
  expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBeNull()

  await page.getByRole('button', { name: 'Language: English' }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await page.waitForURL(/\/de-DE\/privacy\/?$/)
  await expectVersion(page, 'de-DE')
  await expectDisclosure(page, 'de-DE', 'full')
  expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBe('de-DE')
  expect(await context.cookies()).toEqual([])

  for (const [path, target] of [
    ['/', ''],
    ['/imprint/', '/imprint'],
    ['/privacy/', '/privacy'],
  ] as const) {
    await page.goto(path)
    await page.waitForURL(address('de-DE', target))
  }
  expect(await context.cookies()).toEqual([])
})

for (const [language, target] of [
  ['de-DE', 'de-DE'],
  ['fr-FR', 'en-US'],
] as const) {
  test.describe(`a browser in ${language}`, () => {
    test.use({ locale: language })

    test(`gets ${target} without a choice`, async ({ page, context }) => {
      for (const [path, page_] of [
        ['/', ''],
        ['/imprint/', '/imprint'],
        ['/privacy/', '/privacy'],
      ] as const) {
        await page.goto(path)
        await page.waitForURL(address(target, page_))
      }
      expect(await context.cookies()).toEqual([])
    })
  })
}

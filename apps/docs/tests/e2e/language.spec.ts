// SPDX-License-Identifier: Elastic-2.0

import { expect, type Page } from '@playwright/test'
import { test } from './test.ts'

const guide = '/getting-started/run-alert-board'
const helm = '/getting-started/install-with-helm'

const languages = {
  en: {
    prefix: '',
    name: 'English',
    change: 'Change language',
    sidebar: 'Documentation',
    section: 'Getting started',
    breadcrumb: 'Breadcrumb',
    outline: 'On this page',
    pages: 'Page navigation',
    guide: { title: 'Run Alert Board', heading: 'What you need' },
    helm: { title: 'Install Alert Board with Helm' },
  },
  de: {
    prefix: '/de-DE',
    name: 'Deutsch',
    change: 'Sprache wechseln',
    sidebar: 'Dokumentation',
    section: 'Erste Schritte',
    breadcrumb: 'Navigationspfad',
    outline: 'Auf dieser Seite',
    pages: 'Seitennavigation',
    guide: { title: 'Alert Board starten', heading: 'Was du brauchst' },
    helm: { title: 'Alert Board mit Helm installieren' },
  },
}
type Language = (typeof languages)['en']

// The file server adds a slash to the address of a folder, and a link inside the page has none.
const expectPath = (page: Page, path: string) =>
  expect.poll(() => new URL(page.url()).pathname.replace(/\/$/, '')).toBe(path)

async function switchTo(page: Page, from: Language, to: Language) {
  await page.getByRole('button', { name: from.change, exact: true }).click()
  await page.getByRole('menuitem', { name: to.name }).click()
}

async function expectPage(page: Page, basePath: string, language: Language, current: 'guide' | 'helm') {
  const root = basePath + language.prefix
  await expectPath(page, root + (current === 'guide' ? guide : helm))
  const { title } = language[current]
  const region = (name: string) => page.getByRole('navigation', { name, exact: true })

  await expect(page.getByRole('article').getByRole('heading', { level: 1 })).toHaveText(title)
  const sidebar = region(language.sidebar)
  await expect(sidebar.locator('a[aria-current="page"]')).toHaveText(title)
  await expect(sidebar.getByRole('button', { name: language.section, exact: true })).toBeVisible()
  await expect(region(language.breadcrumb)).toContainText(title)

  const [neighbor, path] = current === 'guide' ? (['helm', helm] as const) : (['guide', guide] as const)
  const link = region(language.pages).getByRole('link', { name: language[neighbor].title })
  await expect(link).toHaveAttribute('href', root + path)
  if (current === 'guide') {
    await expect(
      region(language.outline).getByRole('link', { name: language.guide.heading, exact: true }),
    ).toBeVisible()
  }
  return link
}

test('the language switch changes every part of the page, again and again', async ({ page, basePath }) => {
  const { en, de } = languages
  await page.goto(`${basePath}${guide}`)
  await expectPage(page, basePath, en, 'guide')
  await page.evaluate(() => (document.documentElement.dataset.sameDocument = 'yes'))

  for (let round = 1; round <= 5; round++) {
    await test.step(`round ${round}`, async () => {
      for (const [from, to] of [
        [en, de],
        [de, en],
      ] as const) {
        await switchTo(page, from, to)
        await expectPage(page, basePath, to, 'guide')
        await expect(page.locator('html')).toHaveAttribute('data-same-document', 'yes')
      }
    })
  }
})

test('the links to the neighbor page keep the language after a switch', async ({ page, basePath }) => {
  const { en, de } = languages
  await page.goto(`${basePath}${guide}`)
  await (await expectPage(page, basePath, en, 'guide')).click()
  await expectPage(page, basePath, en, 'helm')
  await switchTo(page, en, de)
  await (await expectPage(page, basePath, de, 'helm')).click()
  await expectPage(page, basePath, de, 'guide')
  await switchTo(page, de, en)
  await (await expectPage(page, basePath, en, 'guide')).click()
  await (await expectPage(page, basePath, en, 'helm')).click()
  await expectPage(page, basePath, en, 'guide')
})

test('an address with the English prefix leads to the page without it', async ({ page, basePath }) => {
  const { en, de } = languages
  const api = '/api/alerts/listalerts'
  for (const [address, target] of [
    ['/en-US/', guide],
    [`/en-US${guide}`, guide],
    ['/en-US/getting-started', guide],
    [`/en-US${api}`, api],
  ] as const) {
    await test.step(address, async () => {
      const failed: string[] = []
      const listen = (response: { status: () => number; url: () => string }) => {
        if (response.status() >= 400) failed.push(response.url())
      }
      page.on('response', listen)
      await page.goto(basePath + address)
      await expectPath(page, basePath + target)
      await expect(page.getByRole('main').getByRole('heading', { level: 1 })).toBeVisible()
      await expect(page.locator('link[rel="canonical"]')).toHaveAttribute(
        'href',
        new RegExp(`^https?://[^/]+${basePath}${target}$`),
      )
      page.off('response', listen)
      expect(failed).toEqual([])
    })
  }

  await page.goto(`${basePath}/en-US${guide}?from=mail#steps`)
  await expect(page).toHaveURL(new RegExp(`${basePath}${guide}/?\\?from=mail#steps$`))

  await page.goto(`${basePath}/en-US${guide}`)
  await expectPage(page, basePath, en, 'guide')
  await switchTo(page, en, de)
  await expectPage(page, basePath, de, 'guide')
  await switchTo(page, de, en)
  await expectPage(page, basePath, en, 'guide')
})

// SPDX-License-Identifier: Elastic-2.0

import { expectVersion } from './version'
import { expectBrand, expectInstall } from './install'
import AxeBuilder from '@axe-core/playwright'
import { expect, test as base, type Page } from '@playwright/test'

// Every test fails on a console error, a page error or a request to another origin.
const test = base.extend({
  page: async ({ page, baseURL }, use) => {
    const problems: string[] = []
    page.on('console', (message) => {
      if (message.type() === 'error') problems.push(message.text())
    })
    page.on('pageerror', (error) => problems.push(error.message))
    page.on('request', (request) => {
      const url = new URL(request.url())
      if (url.protocol !== 'data:' && url.origin !== new URL(baseURL!).origin) {
        problems.push(`request to another origin: ${url.href}`)
      }
    })
    await use(page)
    expect(problems).toEqual([])
  },
})

async function expectAccessible(page: Page) {
  for (const mode of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme: mode, reducedMotion: 'reduce' })
    await expect(page.locator('html')).toHaveClass(mode === 'dark' ? /dark/ : /^((?!dark).)*$/)
    await page.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'))
    const result = await new AxeBuilder({ page })
      .withTags(['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa'])
      .analyze()
    expect(result.violations, `axe findings in ${mode} mode`).toEqual([])
  }
}

const pages = [
  {
    locale: 'en-US',
    heading: 'One board for the alerts of Alertmanager, Uptime Kuma and Opsgenie',
    lead: 'All three send alerts to Alert Board.',
    heartbeatDeadline: /interval plus the grace period/,
  },
  {
    locale: 'de-DE',
    heading: 'Ein Board für die Alerts von Alertmanager, Uptime Kuma und Opsgenie',
    lead: 'Alertmanager, Uptime Kuma und Opsgenie melden ihre Alerts an Alert Board.',
    heartbeatDeadline: /über das Intervall und die Toleranz hinaus/,
  },
]

for (const { locale, heading, lead, heartbeatDeadline } of pages) {
  test.describe(locale, () => {
    test('has one heading, the sections and no finding of axe', async ({ page }) => {
      await page.goto(`/${locale}`)
      await expect(page.locator('html')).toHaveAttribute('lang', locale)
      await expect(page.getByRole('heading', { level: 1 })).toHaveText(heading)
      await expect(page.getByText(lead)).toBeVisible()
      await expect(page.getByRole('heading', { level: 2 })).toHaveCount(4)
      await expect(page.getByRole('heading', { level: 3 })).toHaveCount(9)
      await expectAccessible(page)
    })

    test('shows that the Heartbeat deadline includes the interval and grace', async ({ page }) => {
      await page.goto(`/${locale}`)
      await expect(page.getByText(heartbeatDeadline)).toBeVisible()
    })

    test('has the head that search engines read', async ({ page }) => {
      await page.goto(`/${locale}`)
      await expect(page.locator('link[rel="canonical"]')).toHaveAttribute(
        'href',
        `https://alert-board.dev/${locale}/`,
      )
      await expect(page.locator('meta[property="og:image"]')).toHaveAttribute(
        'content',
        `https://alert-board.dev/og-${locale}.png`,
      )
    })

    test('shows the screenshot of its language and color mode', async ({ page }) => {
      await page.goto(`/${locale}`)
      for (const mode of ['light', 'dark'] as const) {
        await page.emulateMedia({ colorScheme: mode })
        const shot = page.locator(`img[src$="board-${locale}-${mode}.png"]`)
        await shot.scrollIntoViewIfNeeded()
        await expect(shot).toBeVisible()
        await expect.poll(() => shot.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBe(1920)
      }
    })

    test('fits a phone', async ({ page }) => {
      await page.setViewportSize({ width: 360, height: 800 })
      await page.goto(`/${locale}`)
      await expectInstall(page, locale)
      await expectBrand(page)
      await expectAccessible(page)
    })
  })
}

test('takes its links from the settings', async ({ page }) => {
  await page.goto('/de-DE')
  const footer = page.getByRole('contentinfo')
  await expectVersion(page, 'de-DE')
  await expect(footer.getByRole('link', { name: /Impressum/ })).toHaveAttribute(
    'href',
    'https://example.com/imprint',
  )
  await expect(footer.getByRole('link', { name: /Datenschutz/ })).toHaveAttribute(
    'href',
    'https://example.com/privacy',
  )
  await expect(page.getByRole('link', { name: 'Zur Helm-Anleitung' }).first()).toHaveAttribute(
    'href',
    'https://docs.example.com/de-DE/getting-started/install-with-helm',
  )
})

test('the language selector names the product', async ({ request }) => {
  const html = await (await request.get('/')).text()
  expect(html).toContain('Alert Board')
  expect(html).not.toMatch(/\b(mise|task)\b|--build|git clone|\{productName\}/i)
})

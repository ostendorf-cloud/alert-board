// SPDX-License-Identifier: Elastic-2.0

import { expectVersion } from './version'
import { expectRunTabs } from './run-tabs'
import AxeBuilder from '@axe-core/playwright'
import { expect, test } from '@playwright/test'

// The server of this suite has no optional address and no operator, so it has removed every element
// that needs one. The page must hydrate without an error, and the elements next to a removed one must
// stay whole.
const locales = [
  { code: 'en-US', buttons: [/^Language/, /^Color mode/], dark: 'Dark' },
  { code: 'de-DE', buttons: [/^Sprache/, /^Farbmodus/], dark: 'Dunkel' },
]

for (const locale of locales) {
  test(`hydrates without an error when no address is set in ${locale.code}`, async ({ page }) => {
    const errors: string[] = []
    page.on('console', (message) => {
      if (message.type() === 'error') errors.push(message.text())
    })
    page.on('pageerror', (error) => errors.push(error.message))

    await page.setViewportSize({ width: 360, height: 800 })
    await page.goto(`/${locale.code}`)
    // A menu opens only after the page has hydrated: try again until it does.
    const buttons = page.getByRole('banner').getByRole('button')
    await expect(async () => {
      await buttons.nth(1).click()
      await expect(page.getByRole('menuitemradio', { name: locale.dark })).toBeVisible({ timeout: 1000 })
    }).toPass({ timeout: 15_000 })
    await page.keyboard.press('Escape')

    expect(errors).toEqual([])
    await expect(buttons).toHaveCount(2)
    await expect(buttons.nth(0)).toHaveAccessibleName(locale.buttons[0]!)
    await expect(buttons.nth(1)).toHaveAccessibleName(locale.buttons[1]!)
    await expectRunTabs(page, '')
    await expectVersion(page, locale.code)
    expect(errors).toEqual([])
    await expect(page.locator('[data-ss-any]:not(a[href*="/releases/tag/"])')).toHaveCount(0)
  })
}

// Without an operator the legal pages show their title and one sentence.
const legal = [
  { path: '/en-US/imprint/', title: 'Imprint', missing: 'has not entered their details yet' },
  { path: '/en-US/privacy/', title: 'Privacy policy', missing: 'has not entered their details yet' },
  { path: '/de-DE/imprint/', title: 'Impressum', missing: 'hat seine Angaben noch nicht eingetragen' },
  {
    path: '/de-DE/privacy/',
    title: 'Datenschutzerklärung',
    missing: 'hat seine Angaben noch nicht eingetragen',
  },
]

for (const { path, title, missing } of legal) {
  test(`shows ${path} without an operator and without an error`, async ({ page }) => {
    const errors: string[] = []
    page.on('console', (message) => {
      if (message.type() === 'error' || message.type() === 'warning') errors.push(message.text())
    })
    page.on('pageerror', (error) => errors.push(error.message))

    await page.setViewportSize({ width: 360, height: 800 })
    await page.goto(path)
    // The sentence comes after the page has hydrated.
    await expect(page.getByRole('main')).toContainText(missing)
    await expect(page.getByRole('heading', { level: 1 })).toHaveText(title)
    await expect(page.getByRole('heading', { level: 2 })).toHaveCount(0)
    await expect(
      page.locator('[data-ss-any]:not(a[href*="/releases/tag/"]), [data-ss-operator]'),
    ).toHaveCount(0)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360)
    for (const scheme of ['light', 'dark'] as const) {
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
      await page.reload()
      await expect(page.getByRole('main')).toContainText(missing)
      const result = await new AxeBuilder({ page })
        .withTags(['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa'])
        .analyze()
      expect(result.violations).toEqual([])
    }
    expect(errors).toEqual([])
  })
}

test('the error page keeps the version', async ({ page }) => {
  const response = await page.goto('/en-US/missing')
  expect(response?.status()).toBe(404)
  await expectVersion(page, 'en-US')
})

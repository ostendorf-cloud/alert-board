// SPDX-License-Identifier: Elastic-2.0

import { expect, type Page } from '@playwright/test'

export async function expectInstall(page: Page, locale?: string) {
  const command =
    'helm install alert-board oci://ghcr.io/ostendorf-cloud/charts/alert-board \\\n  --namespace alert-board --values values.yaml'
  await expect(page.getByRole('tab')).toHaveCount(0)
  await expect.poll(() => page.locator('pre code').innerText()).toBe(command)
  const guides = page.locator('a[href$="/getting-started/install-with-helm"]')
  await expect(guides).toHaveCount(locale ? 2 : 0)
  if (locale)
    await expect(guides.first()).toHaveAttribute(
      'href',
      `https://docs.example.com${locale === 'de-DE' ? '/de-DE' : ''}/getting-started/install-with-helm`,
    )
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360)
}

export async function expectBrand(page: Page) {
  await expect(page).toHaveTitle(/Alert Board/)
  await expect(page.locator('meta[property="og:site_name"]')).toHaveAttribute('content', 'Alert Board')
  await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', /Alert Board/)
  await expect(page.locator('meta[property="og:image:alt"]')).toHaveAttribute('content', /Alert Board/)
  await expect(page.locator('header').first()).toContainText('Alert Board')
  await expect(page.locator('footer').last()).toContainText('Alert Board')
  await expect(page.locator('body')).not.toContainText(/\b(mise|task)\b|--build|git clone|\{productName\}/i)
}

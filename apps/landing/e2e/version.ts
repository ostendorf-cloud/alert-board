// SPDX-License-Identifier: Elastic-2.0

import { expect, type Page } from '@playwright/test'

export async function expectVersion(page: Page, locale: string) {
  const german = locale === 'de-DE'
  const row = page
    .getByRole('contentinfo')
    .getByRole('navigation', { name: german ? 'Rechtliches' : 'Legal' })
  const version = process.env.VERSION?.trim()
  if (!version || version === 'dev') {
    await expect(row.getByText('dev', { exact: true })).toBeVisible()
    await expect(
      row.getByText(german ? 'Entwicklungsversion' : 'Development build', { exact: true }),
    ).toBeAttached()
    await expect(row.locator('a[href*="/releases/tag/"]')).toHaveCount(0)
    return
  }
  const name = german ? `Versionshinweise für Version ${version}` : `Release notes for version ${version}`
  const link = row.getByRole('link', { name, exact: true })
  await expect(link.getByText(`v${version}`, { exact: true })).toBeVisible()
  await expect(link).toHaveAttribute(
    'href',
    `https://github.com/ostendorf-cloud/alert-board/releases/tag/v${version}`,
  )
}

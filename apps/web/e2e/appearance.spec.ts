// SPDX-License-Identifier: Elastic-2.0

import { expect, expectAccessible, test } from './fixtures.ts'

test('the sign-in page switches the language and keeps a chosen dark mode', async ({ page }) => {
  await page.goto('/en-US/sign-in')
  await expectAccessible(page)
  await page.emulateMedia({ colorScheme: 'light' })

  await page.getByRole('button', { name: 'Language: English' }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/\/de-DE\/sign-in$/)
  await expect(page.getByRole('button', { name: 'Sprache: Deutsch' })).toBeVisible()

  await page.getByRole('button', { name: 'Farbmodus' }).click()
  await page.getByRole('menuitemradio', { name: 'Dunkel' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await page.reload()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await expect(page.locator('html')).toHaveAttribute('data-theme-preference', 'dark')
})

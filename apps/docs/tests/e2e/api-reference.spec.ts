// SPDX-License-Identifier: Elastic-2.0

import { expect } from '@playwright/test'
import { test } from './test.ts'

test.use({ viewport: { width: 1440, height: 900 } })

test('the API request builder shows its sample after a language switch', async ({ page, basePath }) => {
  const operation = '/api/alerts/listalerts'
  await page.goto(basePath + operation)

  const builder = page.locator('#listalerts-try-it')
  await expect(builder.getByRole('button', { name: 'Send', exact: true })).toBeVisible()
  await expect(builder.locator('pre').first()).toHaveText(/curl .*\/v1\/organizations\/[^/]+\/alerts/)

  await page.getByRole('button', { name: 'Change language', exact: true }).click()
  await page.getByRole('menuitem', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(new RegExp(`/de-DE${operation}/?$`))
  await expect(builder.getByRole('button', { name: 'Senden', exact: true })).toBeVisible()
  await expect(builder.locator('pre').first()).toHaveText(/curl .*\/v1\/organizations\/[^/]+\/alerts/)
})

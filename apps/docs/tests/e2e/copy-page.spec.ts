// SPDX-License-Identifier: Elastic-2.0

import { expect } from '@playwright/test'
import { test } from './test.ts'

test.use({ viewport: { width: 1440, height: 900 }, permissions: ['clipboard-read', 'clipboard-write'] })

test('the copy button gives the whole Markdown source after a language switch', async ({
  page,
  basePath,
}) => {
  const guide = '/guides/sort-alerts-with-a-model'
  await page.goto(basePath + guide)
  await expect(page.getByRole('button', { name: 'Copy page', exact: true })).toBeVisible()

  await page.getByRole('button', { name: 'Change language', exact: true }).click()
  await page.getByRole('menuitem', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(new RegExp(`/de-DE${guide}/?$`))
  await expect(
    page.getByRole('heading', { level: 1, name: 'Alerts mit einem Modell sortieren' }),
  ).toBeVisible()
  await page.getByRole('button', { name: 'Seite kopieren', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Kopiert', exact: true }).first()).toBeVisible()

  const exported = await page.request.get(`${basePath}/de-DE${guide}.md`)
  expect(exported.ok()).toBe(true)
  const copied = await page.evaluate(() => navigator.clipboard.readText())
  expect(copied.trim()).toBe((await exported.text()).trim())
  expect(copied.length).toBeGreaterThan(1000)
})

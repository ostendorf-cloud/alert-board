// SPDX-License-Identifier: Elastic-2.0

import { expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

test.beforeEach(async ({ context }) => {
  await signIn(context)
})

test('creates an Alertmanager source and shows its configuration', async ({ page }) => {
  await page.goto('/en-US/sources')
  await page.getByRole('button', { name: 'Create source' }).click()
  const dialog = page.getByRole('dialog', { name: 'Create a source' })
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Lab')
  await expectAccessible(page)
  await dialog.getByRole('button', { name: 'Create source' }).click()

  const setup = page.getByRole('dialog', { name: 'Configure Lab' })
  const config = setup.getByRole('region', { name: 'Alertmanager configuration' })
  await expect(config).toContainText('webhook_configs:')
  await expect(config).toContainText('https://api.example.com/v1/intake/alertmanager')
  await expect(config).toContainText('abs_example-token')
  await expectAccessible(page)
  await setup.getByRole('button', { name: 'Done' }).click()
  await expect(page.getByRole('switch', { name: 'Send notifications Lab' })).not.toBeChecked()
})

test('shows address and header for Uptime Kuma', async ({ page }) => {
  await page.goto('/en-US/sources')
  await page.getByRole('button', { name: 'New token Websites' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'New token' }).click()
  const setup = page.getByRole('dialog', { name: 'Configure Websites' })
  await expect(setup.getByRole('region', { name: 'Post URL' })).toContainText('/v1/intake/uptime-kuma')
  await expect(setup.getByRole('region', { name: 'Additional headers' })).toContainText(
    'Bearer abs_new-example-token',
  )
})

test('keeps notifications off until a person switches them on', async ({ page }) => {
  await page.goto('/en-US/sources')
  const notify = page.getByRole('switch', { name: 'Send notifications Cluster' })
  await expect(notify).not.toBeChecked()
  await expect(notify).toHaveAccessibleDescription(
    /The usual message goes out if the model gives no judgment/,
  )
  await expectAccessible(page)
  await notify.click()
  await expect(notify).toBeChecked()
  await page.reload()
  await expect(notify).toBeChecked()
})

test('deletes a source after naming what is lost', async ({ page }) => {
  await page.goto('/en-US/sources')
  await page.getByRole('button', { name: 'Delete Cluster' }).click()
  const dialog = page.getByRole('alertdialog')
  await expect(dialog).toContainText('open alerts end')
  await dialog.getByRole('button', { name: 'Delete source' }).click()
  await expect(page.getByRole('heading', { level: 2, name: 'Cluster' })).toHaveCount(0)
})

test('fits a phone', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 })
  await page.goto('/en-US/sources')
  await expect(page.getByRole('heading', { level: 2, name: 'Cluster' })).toBeVisible()
  await expectNoSidewaysScroll(page)
})

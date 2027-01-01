// SPDX-License-Identifier: Elastic-2.0

import type { State } from './data.ts'
import { apiOrigin, expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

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

test('copies the TrueNAS URL and key and edits the fallback', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await page.goto('/en-US/sources?new=1')
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('combobox').selectOption('opsgenie')
  const severity = dialog.getByRole('combobox', { name: 'Default severity' })
  await expect(severity).toHaveValue('warning')
  await severity.selectOption('critical')
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Storage')
  await dialog.getByRole('button', { name: 'Create source' }).click()
  for (const [field, value] of [
    ['API URL', 'https://api.example.com/v1/intake/opsgenie'],
    ['API Key', 'abs_example-token'],
  ] as const) {
    await dialog.getByRole('button', { name: 'Copy ' + field }).click()
    await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe(value)
  }
  await dialog.getByRole('button', { name: 'Done' }).click()
  await page.getByRole('button', { name: 'Edit Storage' }).click()
  await expect(severity).toHaveValue('critical')
  await severity.selectOption('info')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await page.getByRole('button', { name: 'New token Storage' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'New token' }).click()
  await expect(dialog.getByRole('region', { name: 'API Key' })).toHaveText('abs_new-example-token')
  await page.goto('/de-DE/sources')
  await page.getByRole('button', { name: /Storage.*bearbeiten|Bearbeiten.*Storage/i }).click()
  await expect(dialog.getByRole('combobox')).toHaveValue('info')
})

test('shows Opsgenie HTML as text on the board and in details', async ({ page }) => {
  const title = '<b>Quota exceeded</b>'
  const description = '<img alt="usage"> 99%'
  await page.route(/\/v1\/organizations\/[^/]+\/alerts(?:\/[^?]+)?(?:\?.*)?$/, async (route) => {
    const response = await route.fetch()
    const json = (await response.json()) as { items: State['alerts'] } | State['alerts'][number]
    const alerts = 'items' in json ? json.items.slice(0, 1) : [json]
    for (const alert of alerts) {
      alert.source.kind = 'opsgenie'
      alert.title = title
      alert.description = description
    }
    await route.fulfill({ response, json })
  })
  await page.goto('/en-US')
  await page.getByText(title, { exact: true }).first().click()
  await expect(page.getByRole('heading', { name: title })).toBeVisible()
  await expect(page.getByText(description, { exact: true })).toBeVisible()
  await expect(page.locator('img[alt=usage]')).toHaveCount(0)
})

test('has no settings for automatic tasks', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/integrations`)
  await page.goto('/en-US/sources')
  await expect(page.getByRole('heading', { name: 'Uptime Kuma' })).toBeVisible()
  await expect(page.getByRole('main')).not.toContainText('Windkraft')
  await expect(page.getByRole('main').getByRole('combobox')).toHaveCount(0)
})

// SPDX-License-Identifier: Elastic-2.0

import { expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

test.beforeEach(async ({ context }) => {
  await signIn(context)
})

test('lists the Heartbeats with their state', async ({ page }) => {
  await page.goto('/en-US/heartbeats')
  await expect(page.getByRole('listitem').filter({ hasText: 'Nightly backup' })).toContainText('Down')
  await expect(page.getByRole('main').getByRole('listitem').filter({ hasText: 'Uptime Kuma' })).toContainText(
    'Up',
  )
  await expectAccessible(page)
})

test('creates a Heartbeat and shows the ping address once', async ({ page }) => {
  await page.goto('/en-US/heartbeats')
  await page.getByRole('button', { name: 'Create Heartbeat' }).click()
  const dialog = page.getByRole('dialog', { name: 'Create a Heartbeat' })
  await dialog.getByRole('button', { name: 'Create Heartbeat' }).click()
  await expect(dialog.getByRole('textbox', { name: 'Name' })).toBeFocused()
  await expect(dialog.getByText('Fill in this field.')).toBeVisible()
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Monitoring')
  await expectAccessible(page)
  await dialog.getByRole('button', { name: 'Create Heartbeat' }).click()

  const secret = page.getByRole('dialog', { name: 'Ping address of Monitoring' })
  await expect(secret.getByRole('region', { name: 'Ping address' })).toHaveText(
    'https://api.example.com/v1/pings/abp_example-secret',
  )
  await expect(secret.getByRole('region', { name: /Watchdog/ })).toContainText('alertname=Watchdog')
  await expectAccessible(page)
  await secret.getByRole('button', { name: 'Done' }).click()
  await expect(page.getByRole('listitem').filter({ hasText: 'Monitoring' })).toContainText(
    'Waiting for the first ping',
  )
})

test('pauses after a question and resumes', async ({ page }) => {
  await page.goto('/en-US/heartbeats')
  await page.getByRole('button', { name: 'Pause Uptime Kuma' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Pause' }).click()
  await expect(page.getByRole('main').getByRole('listitem').filter({ hasText: 'Uptime Kuma' })).toContainText(
    'Paused',
  )
  await page.getByRole('button', { name: 'Resume Uptime Kuma' }).click()
  await expect(page.getByRole('main').getByRole('listitem').filter({ hasText: 'Uptime Kuma' })).toContainText(
    'Waiting',
  )
})

test('fits a phone in German', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 })
  await page.goto('/de-DE/heartbeats')
  await expect(page.getByRole('heading', { level: 2, name: 'Nightly backup' })).toBeVisible()
  await expectNoSidewaysScroll(page)
  await page.getByRole('button', { name: 'Heartbeat anlegen' }).click()
  await expectAccessible(page)
})

// SPDX-License-Identifier: Elastic-2.0

import { apiOrigin, expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

test.describe('without a session', () => {
  test('every page leads to the sign-in, and the sign-in to the board', async ({ page }) => {
    await page.goto('/en-US/sources')
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
    await expect(page.getByRole('link', { name: 'Imprint' })).toBeVisible()
    await expectAccessible(page)
    await page.getByRole('link', { name: 'Sign in' }).click()
    await expect(page.getByRole('heading', { level: 1, name: 'Board' })).toBeVisible()
  })

  test('a refused sign-in says why, in German', async ({ page }) => {
    await page.goto('/de-DE/sign-in?error=not_allowed')
    await expect(page.getByRole('alert')).toContainText('Diese E-Mail-Adresse ist hier nicht erlaubt')
    await expectAccessible(page)
  })
})

test.describe('board', () => {
  test.beforeEach(async ({ context }) => {
    await signIn(context)
  })

  test('groups open alerts by source with the critical ones first', async ({ page }) => {
    await page.goto('/en-US')
    const groups = page.getByRole('main').getByRole('heading', { level: 2 })
    await expect(groups).toHaveText([/Cluster/, /Nightly backup/, /Websites/])
    const cluster = page.getByRole('region', { name: /Cluster/ }).getByRole('listitem')
    await expect(cluster).toHaveText([
      /Critical.*requests fail/s,
      /Warning.*85 percent full/s,
      /Info.*new node/s,
    ])
    await expect(cluster.first()).toContainText('Started')
    await expect(cluster.first()).toContainText('Last seen')
    await expectAccessible(page)
  })

  test('keeps the filters in the address', async ({ page }) => {
    await page.goto('/en-US')
    await page.getByLabel('Severity').selectOption('warning')
    await expect(page).toHaveURL(/severity=warning/)
    await expect(page.getByRole('link', { name: /85 percent full/ })).toBeVisible()
    await expect(page.getByRole('link', { name: /requests fail/ })).toHaveCount(0)

    await page.reload()
    await expect(page.getByLabel('Severity')).toHaveValue('warning')

    await page.getByLabel('State').selectOption('resolved')
    await expect(page.getByText('No alerts match the filters')).toBeVisible()
    await page.getByRole('button', { name: 'Clear filters' }).click()
    await expect(page.getByRole('link', { name: /requests fail/ })).toBeVisible()
  })

  test('adds an alert without a reload', async ({ page, request }) => {
    await page.goto('/en-US')
    await expect(page.getByRole('link', { name: /requests fail/ })).toBeVisible()
    await request.post(`${apiOrigin}/__mock/alert`)
    await expect(page.getByRole('link', { name: /expires in 5 days/ })).toBeVisible()
  })

  test('says when each source last delivered while nothing is open', async ({ page, request }) => {
    await page.goto('/en-US')
    await request.post(`${apiOrigin}/__mock/quiet`)
    await page.reload()
    await expect(page.getByText('No open alerts')).toBeVisible()
    await expect(page.getByRole('listitem').filter({ hasText: 'Websites' })).toContainText(
      /Last delivery\s+18 minutes ago/,
    )
    await expectAccessible(page)
  })

  test('offers to create a source when there is none', async ({ page, request }) => {
    await page.goto('/en-US')
    await request.post(`${apiOrigin}/__mock/empty`)
    await page.reload()
    await expect(page.getByText('No sources yet')).toBeVisible()
    await page.getByRole('link', { name: 'Create source' }).click()
    await expect(page.getByRole('dialog', { name: 'Create a source' })).toBeVisible()
  })

  test('opens an alert with its history and resolves it', async ({ page }) => {
    await page.goto('/en-US')
    await page.getByRole('link', { name: /requests fail/ }).click()
    await expect(page.getByRole('heading', { level: 1, name: /requests fail/ })).toBeVisible()
    await expect(page.getByText('Resolved by the source')).toBeVisible()
    await expect(page.getByRole('link', { name: /Open at the source/ })).toHaveAttribute('rel', /noopener/)
    await expectAccessible(page)
    await page.getByRole('button', { name: 'Resolve' }).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toContainText('The source is not told')
    await dialog.getByRole('button', { name: 'Resolve' }).click()
    await expect(page.getByText('Resolved by hand', { exact: true })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Resolve' })).toHaveCount(0)
  })

  test('marks an alert that needs a person and shows each judgment', async ({ page }) => {
    await page.goto('/en-US')
    const rows = page.getByRole('main').getByRole('listitem')
    await expect(rows.filter({ hasText: 'requests fail' })).toContainText('Needs a person')
    await expect(rows.filter({ hasText: '85 percent full' })).not.toContainText('Needs a person')

    await page.getByRole('link', { name: /requests fail/ }).click()
    const judgments = page.getByRole('region', { name: 'Judgments' })
    const builtin = judgments.getByRole('listitem').filter({ hasText: 'Model claude-haiku-5-5' })
    await expect(builtin).toContainText('Needs a person')
    await expect(builtin).toContainText('Customers get errors from the API right now.')
    await expect(builtin).not.toContainText('has changed since')
    const external = judgments
      .getByRole('listitem')
      .filter({ hasText: 'External model with the token Model' })
    await expect(external).toContainText('The alert has changed since this judgment.')
    // A reason is plain text, whatever a model wrote into it.
    await expect(external).toContainText('<b>A restart</b> often helped before.')
    await expectAccessible(page)
    await judgments.getByRole('link', { name: /85 percent full/ }).click()
    await expect(page.getByRole('heading', { level: 1, name: /85 percent full/ })).toBeVisible()
    await expect(page.getByRole('region', { name: 'Judgments' })).toHaveCount(0)
  })

  test('shows the judgments of two tokens with the same name', async ({ page, request }) => {
    await page.goto('/en-US')
    await request.post(`${apiOrigin}/__mock/namesake`)
    await page.getByRole('link', { name: /requests fail/ }).click()
    const entries = page.getByRole('region', { name: 'Judgments' }).getByRole('heading', { level: 3 })
    const names = [
      'Model claude-haiku-5-5',
      'External model with the token Model',
      'External model with the token Model',
      'External model with the token Other',
    ]
    await expect(entries).toHaveText(names)
    // A live update that moves entries leaves stale ones behind when two of them share a key.
    await request.post(`${apiOrigin}/__mock/reorder`)
    await expect(entries).toHaveText(names.toReversed())
  })

  test('fits a phone', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 })
    await page.goto('/en-US')
    await expect(page.getByRole('link', { name: /requests fail/ })).toBeVisible()
    await expectNoSidewaysScroll(page)
    await page.getByRole('button', { name: 'Toggle the sidebar' }).click()
    await expect(page.getByRole('link', { name: 'Heartbeats' })).toBeVisible()
  })
})

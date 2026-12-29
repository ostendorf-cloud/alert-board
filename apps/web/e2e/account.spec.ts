// SPDX-License-Identifier: Elastic-2.0

import { createHash } from 'node:crypto'
import { expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

test.describe('channels and tokens', () => {
  test.use({ allowStatuses: [401, 502] })

  test.beforeEach(async ({ context }) => {
    await signIn(context)
  })

  test('a channel that Telegram refuses says so', async ({ page }) => {
    await page.goto('/en-US/notifications')
    await expect(page).toHaveURL(/settings\?tab=channels$/)
    await expectAccessible(page)
    await page.getByRole('button', { name: 'Send test message On call' }).click()
    await expect(page.getByText('Telegram did not accept the message.')).toBeVisible()
  })

  test('a new token is shown once and can be revoked', async ({ page }) => {
    await page.goto('/en-US/tokens')
    await expect(page).toHaveURL(/settings\?tab=tokens$/)
    await page.getByRole('button', { name: 'Create token' }).click()
    await page.getByRole('dialog').getByRole('textbox', { name: 'Name' }).fill('Script')
    const access = page.getByRole('dialog').getByRole('combobox', { name: 'Access' })
    await expect(access).toHaveValue('read')
    await access.selectOption('judge')
    await expectAccessible(page)
    await page.getByRole('dialog').getByRole('button', { name: 'Create token' }).click()
    const secret = page.getByRole('dialog', { name: 'Token Script' })
    await expect(secret.getByRole('region', { name: 'Read the open alerts' })).toContainText(
      'Bearer abt_example-token',
    )
    await expectAccessible(page)
    await secret.getByRole('button', { name: 'Done' }).click()
    await expect(page.getByRole('listitem').filter({ hasText: 'Script' })).toContainText(
      'Read and write judgments',
    )
    await page.getByRole('button', { name: 'Revoke Script' }).click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke' }).click()
    await expect(page.getByRole('listitem').filter({ hasText: 'Script' })).toContainText('Revoked')
  })

  for (const { locale, create, name, access, manage, example, text } of [
    {
      locale: 'en-US',
      create: 'Create token',
      name: 'Name',
      access: 'Access',
      manage: 'Manage sources, Heartbeats and channels',
      example: 'List the sources',
      text: 'send your messages to another chat',
    },
    {
      locale: 'de-DE',
      create: 'Token anlegen',
      name: 'Name',
      access: 'Zugriff',
      manage: 'Quellen, Heartbeats und Kanäle verwalten',
      example: 'Quellen auflisten',
      text: 'Nachrichten in einen anderen Chat umleiten',
    },
  ]) {
    test(`a token that manages the setup shows its own example in ${locale}`, async ({ page }) => {
      await page.goto(`/${locale}/tokens`)
      await page.getByRole('button', { name: create }).click()
      const dialog = page.getByRole('dialog')
      await dialog.getByRole('textbox', { name }).fill('OpenTofu')
      const select = dialog.getByRole('combobox', { name: access })
      await expect(select).toHaveValue('read')
      await expect(dialog).toContainText(text)
      await select.selectOption({ label: manage })
      const sent = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith('/tokens'))
      await dialog.getByRole('button', { name: create }).click()
      expect((await sent).postDataJSON()).toEqual({ name: 'OpenTofu', scope: 'manage' })
      const command = page.getByRole('dialog').getByRole('region', { name: example })
      await expect(command).toContainText(/\/v1\/organizations\/[0-9a-f-]{36}\/sources"/)
      await expect(command).not.toContainText('alerts')
      await expectAccessible(page)
      await page.keyboard.press('Escape')
      await expect(page.getByRole('listitem').filter({ hasText: 'OpenTofu' })).toContainText(manage)
      // The next dialog starts with the least access again.
      await page.getByRole('button', { name: create }).click()
      await expect(page.getByRole('dialog').getByRole('combobox', { name: access })).toHaveValue('read')
    })
  }
})

test.describe('organization model', () => {
  test.beforeEach(async ({ context }) => {
    await signIn(context)
  })
  test('test, save and consent are separate', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 })
    await page.goto('/en-US/settings?tab=ai')
    await page.getByRole('combobox', { name: /Processing country/ }).selectOption({ label: 'Germany' })
    await page.getByLabel('Provider URL').fill('https://model.example.org/v1')
    await page.getByLabel('Model name').fill('sample')
    await page.getByRole('link', { name: 'General', exact: true }).click()
    await page.getByRole('link', { name: 'AI', exact: true }).click()
    await expect(page.getByLabel('Model name')).toHaveValue('sample')
    const key = page.getByLabel('API key', { exact: true })
    await key.fill('example')
    await page.getByRole('button', { name: 'Test draft' }).press('Enter')
    await expect(page.getByText('The model returned the expected sample.')).toBeVisible()
    await expect(page.getByText('No model saved.')).toBeVisible()
    await page.getByRole('button', { name: 'Save model' }).click()
    await expect(key).toHaveValue('')
    await expect(page.getByText(/These fields may contain personal data/)).toBeVisible()
    await expectAccessible(page)
    await page.getByRole('button', { name: 'Enable sorting' }).click()
    await expect(page.getByText('Sorting is on.')).toBeVisible()
    await page.getByRole('button', { name: 'Remove model and key' }).click()
    await page.getByRole('dialog').getByRole('button', { name: 'Remove model and key' }).click()
    await expect(page.getByText('Sorting is off.')).toBeVisible()
  })
  test('changing the declared address clears its country and blocks both draft actions', async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'dark' })
    const endpoint = 'https://model.example.org/v1'
    await page.route('**/model-settings', (route) =>
      route.fulfill({
        json: {
          edit: true,
          allow_own: true,
          own_saved: false,
          has_key: false,
          enabled: false,
          budget_limited: false,
          source: 'none',
          shared_eligible: true,
          shared_name: 'Sample',
          shared_recipient: 'Provider',
          shared_country: 'DE',
          shared_endpoint_fingerprint: createHash('sha256')
            .update('openai\n' + endpoint)
            .digest('hex'),
        },
      }),
    )
    let writes = 0
    await page.route('**/model-settings**', async (route) => {
      if (route.request().method() === 'GET') return route.fallback()
      writes++
      await route.fulfill({ json: { result: writes === 1 ? 'key_refused' : 'unclear' } })
    })
    await page.goto('/en-US/settings?tab=ai')
    const country = page.getByRole('combobox', { name: /Processing country/ })
    const address = page.getByLabel('Provider URL')
    await expect(country).toHaveValue('')
    await address.fill(endpoint + '/')
    await expect(country).toHaveValue('DE')
    await address.fill('https://model.example.org/other')
    await expect(country).toHaveValue('')
    await page.getByLabel('Model name').fill('sample')
    await page.getByLabel('API key', { exact: true }).fill('test-credential')
    await page.getByRole('button', { name: 'Test draft' }).click()
    await expect(country).toHaveAccessibleDescription('Choose the country where the provider processes data.')
    await page.getByRole('button', { name: 'Save model' }).click()
    await expect(country).toHaveAttribute('aria-invalid', 'true')
    expect(writes).toBe(0)
    await country.selectOption({ label: 'France' })
    await page.getByRole('button', { name: 'Test draft' }).click()
    const result = page.getByRole('region', { name: 'Alert sorting' }).getByRole('status')
    await expect(result).toHaveText('The provider rejected the key.')
    await page.getByRole('button', { name: 'Test draft' }).press('Enter')
    await expect(result).toContainText('Check the provider URL and model name.')
    expect(writes).toBe(2)
  })
  test('members see the active organization model without its private endpoint', async ({ page }) => {
    await page.route('**/model-settings', (route) =>
      route.fulfill({
        json: {
          edit: false,
          source: 'own',
          enabled: true,
          allow_own: true,
          has_key: true,
          own_saved: true,
          budget_limited: true,
          shared_eligible: false,
          name: 'sample',
          protocol: 'openai',
          recipient: 'model.example.org',
          country: 'DE',
          selection: 'a'.repeat(64),
        },
      }),
    )
    await page.goto('/en-US/settings?tab=ai')
    const sorting = page.getByRole('region', { name: 'Alert sorting' })
    await expect(sorting).toContainText('model.example.org · Processing country DE')
    await expect(sorting).toContainText('Sorting is on.')
    await expect(sorting).toContainText('Only the owner')
    await expect(sorting.getByRole('button')).toHaveCount(0)
    await expectAccessible(page)
  })
  test('German model settings', async ({ page }) => {
    await page.goto('/de-DE/settings?tab=ai')
    await expect(page.getByRole('heading', { name: 'Alerts sortieren' })).toBeVisible()
    await expectAccessible(page)
  })
})

test('model settings recover from a failed read', async ({ context, page }) => {
  await signIn(context)
  await page.route('**/model-settings', (route) => route.fulfill({ json: null }), { times: 1 })
  await page.goto('/en-US/settings?tab=ai')
  await page.getByRole('button', { name: 'Try again' }).click()
  await expect(page.getByRole('heading', { name: 'Alert sorting' })).toBeVisible()
})

test('settings tabs keep their forms and close dialogs on Back', async ({ context, page }) => {
  await signIn(context)
  await page.setViewportSize({ width: 360, height: 800 })
  await page.goto('/en-US/settings')
  const tabs = page.getByRole('navigation', { name: 'Settings groups' }).getByRole('link')
  await expect(tabs).toHaveText(['General', 'Notifications', 'API tokens', 'AI'])
  await expect(page.getByRole('main')).toContainText('Alex Example')
  for (const tab of ['General', 'AI', 'Notifications', 'API tokens']) {
    await page.getByRole('link', { name: tab, exact: true }).click()
    await expect(page.getByRole('link', { name: tab, exact: true })).toHaveAttribute('aria-current', 'page')
    await expectNoSidewaysScroll(page)
    await expectAccessible(page)
  }
  await page.getByRole('button', { name: 'Create token' }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await page.goto('/de-DE/tokens?keep=yes#old')
  await expect(page).toHaveURL(/de-DE\/settings\?keep=yes&tab=tokens$/)
})

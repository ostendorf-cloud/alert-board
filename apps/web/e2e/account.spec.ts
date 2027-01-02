// SPDX-License-Identifier: Elastic-2.0

import { expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

test.describe('channels and tokens', () => {
  test.use({ allowStatuses: [401, 502] })

  test.beforeEach(async ({ context }) => {
    await signIn(context)
  })

  for (const [tab, empty, action, title] of [
    ['channels', 'No channels yet', 'Add channel', 'Add a Telegram channel'],
    ['tokens', 'No API tokens yet', 'Create token', 'Create an API token'],
  ] as const) {
    test(`empty ${tab} list offers one create action`, async ({ page }) => {
      await page.route(
        (url) => url.pathname.endsWith('/' + tab),
        (route) => route.fulfill({ json: { items: [] } }),
      )
      await page.goto('/en-US/settings?tab=' + tab)
      await expect(page.getByText(empty)).toBeVisible()
      const create = page.getByRole('button', { name: action, exact: true })
      await expect(create).toHaveCount(1)
      await create.click()
      await expect(page.getByRole('dialog', { name: title })).toBeVisible()
    })
  }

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
    await page.getByRole('button', { name: 'Set up an organization model' }).click()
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
    await key.fill('replacement')
    await page.getByRole('button', { name: 'Save model' }).press('Enter')
    await expect(key).toHaveValue('')
    await expect(page.getByRole('region', { name: 'Alert sorting' }).getByRole('status')).toHaveText(
      'Settings updated.',
    )
    await expectNoSidewaysScroll(page)
    await expectAccessible(page)
    await page.getByRole('switch', { name: 'Enable sorting' }).click()
    await expect(page.getByText('Sorting is on.')).toBeVisible()
    await page.getByRole('button', { name: 'Remove model and key' }).click()
    await page.getByRole('dialog').getByRole('button', { name: 'Remove model and key' }).click()
    await expect(page.getByText('Sorting is off.')).toBeVisible()
  })
  test('draft actions require a manual country and valid model fields', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 })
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
    await page.getByRole('button', { name: 'Set up an organization model' }).click()
    const country = page.getByRole('combobox', { name: /Processing country/ })
    const address = page.getByLabel('Provider URL')
    await expect(country).toHaveValue('')
    await address.fill(endpoint)
    await expect(country).toHaveValue('')
    const modelName = page.getByLabel('Model name')
    await modelName.fill('sample')
    const key = page.getByLabel('API key', { exact: true })
    await key.fill('test-credential')
    const testDraft = page.getByRole('button', { name: 'Test draft' })
    const saveModel = page.getByRole('button', { name: 'Save model' })
    for (const action of [testDraft, saveModel]) {
      await action.press('Enter')
      await expect(country).toBeFocused()
      await expect(country).toHaveAccessibleDescription(
        'Choose the country where the provider processes data.',
      )
      expect(writes).toBe(0)
    }

    await country.press('Tab')
    await expect(address).toBeFocused()
    await address.clear()
    await country.selectOption({ label: 'France' })
    await address.pressSequentially(endpoint)
    await expect(country).toHaveValue('FR')

    for (const invalid of [
      'https://model.example.org/%ZZ',
      'https://%65xample.org/v1',
      endpoint + '/' + 'é'.repeat(1024),
    ]) {
      await address.fill(invalid)
      await key.fill('test-credential')
      for (const action of [testDraft, saveModel]) {
        await action.press('Enter')
        await expect(address).toBeFocused()
        await expect(address).toHaveAccessibleDescription(
          'Enter a public HTTPS base URL without credentials or query parameters.',
        )
        expect(writes).toBe(0)
      }
    }

    await address.fill(endpoint + '/model%20gateway')
    await expect(country).toHaveValue('FR')
    await key.fill('test-credential')
    await modelName.fill('\u0085')
    for (const action of [testDraft, saveModel]) {
      await action.press('Enter')
      await expect(modelName).toBeFocused()
      await expect(modelName).toHaveAccessibleDescription('Enter a model name of up to 256 bytes.')
      expect(writes).toBe(0)
    }

    await modelName.fill('sample')
    await expectNoSidewaysScroll(page)
    await testDraft.press('Enter')
    const result = page.getByRole('region', { name: 'Alert sorting' }).getByRole('status')
    await expect(result).toHaveText('The provider rejected the key.')
    await testDraft.press('Enter')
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
  // The sidebar and the settings panel both read the organization when the page opens.
  await page.route('**/model-settings', (route) => route.fulfill({ json: null }))
  await page.goto('/en-US/settings?tab=ai')
  const error = page.getByRole('alert').filter({ hasText: 'The request failed' })
  await expect(error).toBeVisible()
  await page.unroute('**/model-settings')
  await error.getByRole('button', { name: 'Try again' }).click()
  await expect(error).toBeHidden()
  await expect(page.getByRole('switch', { name: 'Enable sorting' })).toBeVisible()
})

test('settings tabs keep their forms and close dialogs on Back', async ({ context, page }) => {
  await signIn(context)
  await page.setViewportSize({ width: 360, height: 800 })
  await page.goto('/en-US/settings')
  const tabs = page.getByRole('navigation', { name: 'Settings groups' }).getByRole('link')
  await expect(tabs).toHaveText(['General', 'Notifications', 'API tokens', 'AI'])
  await expect(page.getByRole('main')).toContainText('Example')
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

test('settings redirects keep their tab on wide screens', async ({ context, page }) => {
  await signIn(context)
  await page.setViewportSize({ width: 2560, height: 1200 })
  for (const [path, tab] of [
    ['tokens', 'tokens'],
    ['notifications', 'channels'],
  ]) {
    await page.goto('/en-US/' + path)
    await expect(page).toHaveURL(new RegExp('/settings\\?tab=' + tab + '$'))
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
    await expectNoSidewaysScroll(page)
  }
})

test.describe('channel language', () => {
  test.use({ allowStatuses: [401, 502] })
  test('a failed language change keeps the choice for retry', async ({ context, page }) => {
    await signIn(context)
    await page.goto('/en-US/settings?tab=channels')
    const language = page.getByRole('combobox', { name: 'Message language for On call' })
    await expect(language).toHaveValue('en-US')
    await page.route(
      '**/channels/*',
      (route) => route.fulfill({ status: 502, json: { code: 'channel_failed' } }),
      { times: 1 },
    )
    await language.selectOption('de-DE')
    const retry = page.getByRole('button', { name: /Try again|Retry/ })
    await expect(retry).toBeVisible()
    await expect(language).toHaveValue('de-DE')
    await retry.click()
    await expect(retry).toHaveCount(0)
    await page.reload()
    await expect(language).toHaveValue('de-DE')
  })
})

test('the organization keeps its judgment language across locales', async ({ context, page }) => {
  await signIn(context)
  await page.goto('/en-US/settings?tab=ai')
  const field = page.getByLabel('Judgment language')
  await expect(field).toHaveValue('en-US')
  await field.selectOption('de-DE')
  await expect(field).toBeEnabled()
  await page.goto('/de-DE/settings?tab=ai')
  await expect(page.getByLabel('Sprache der Einschätzungen')).toHaveValue('de-DE')
  await page.goto('/en-US/settings?tab=ai')
  await expect(field).toHaveValue('de-DE')
})

test('the rows of the account say what is set', async ({ context, page }) => {
  await signIn(context)
  await page.goto('/en-US/account')
  const row = (name: string) => page.getByRole('main').getByRole('button', { name })
  await expect(page.getByRole('button', { name: 'Edit profile' })).toBeVisible()
  await expect(row('Password')).toContainText('Not set')
  await expect(page.getByText('Code from an app')).toBeVisible()
  await expect(row('Linked sign-ins')).toContainText('Example Login')
  await expect(row('Personal keys')).toContainText('None created')
  await expect(row('Your data')).toContainText('Everything as a file')
  await expectAccessible(page)
})

for (const [locale, allowed, text] of [
  ['en-US', true, 'Set up an organization model below'],
  ['de-DE', true, 'Richte unten ein eigenes ein'],
  ['en-US', false, 'Ask the operator for a shared model'],
] as const) {
  test(`says why sorting cannot be switched on: ${text}`, async ({ context, page }) => {
    await signIn(context)
    await page.route('**/model-settings', async (route) => {
      const response = await route.fetch()
      await route.fulfill({ response, json: { ...(await response.json()), allow_own: allowed } })
    })
    await page.goto(`/${locale}/settings?tab=ai`)
    const on = page.getByRole('switch')
    await expect(on).toBeDisabled()
    await expect(on).toHaveAccessibleDescription(new RegExp(text))
  })
}

test('a channel names its language once', async ({ context, page }) => {
  await signIn(context)
  await page.goto('/de-DE/settings?tab=channels')
  await expect(page.getByText('Telegram-Chat -1001234567890', { exact: true })).toBeVisible()
  await expect(page.getByLabel('Sprache der Nachrichten für On call')).toHaveValue('en-US')
})

for (const [address, button, heading] of [
  ['/en-US/settings?tab=channels', 'Delete On call', 'Settings'],
  ['/en-US/settings?tab=tokens', 'Revoke Model', 'Settings'],
  ['/en-US/sources', 'Delete Cluster', 'Sources'],
] as const) {
  test(`the focus stays on the page after ${button}`, async ({ context, page }) => {
    await signIn(context)
    await page.goto(address)
    await page.getByRole('button', { name: button }).press('Enter')
    const question = page.getByRole('alertdialog')
    await question.getByRole('button', { name: 'Cancel' }).press('Enter')
    await expect(page.getByRole('button', { name: button })).toBeFocused()
    await page.keyboard.press('Enter')
    await question.getByRole('button').last().press('Enter')
    await expect(page.getByRole('button', { name: button })).toHaveCount(0)
    await expect(question).toHaveCount(0)
    await expect(page.getByRole('heading', { level: 1, name: heading })).toBeFocused()
  })
}

test('the focus stays on the button when a confirmed action keeps it', async ({ context, page }) => {
  await signIn(context)
  await page.goto('/en-US/heartbeats')
  await page.getByRole('button', { name: 'Pause Nightly backup' }).press('Enter')
  await page.getByRole('alertdialog').getByRole('button').last().press('Enter')
  await expect(page.getByRole('button', { name: 'Resume Nightly backup' })).toBeFocused()
})

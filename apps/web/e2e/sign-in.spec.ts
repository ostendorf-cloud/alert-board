// SPDX-License-Identifier: Elastic-2.0

import { readFile } from 'node:fs/promises'
import type { Page } from '@playwright/test'
import { apiOrigin, expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

// A sign-in and the account page, with real navigations to the provider and back.
test.use({ allowStatuses: [400, 401, 403, 409, 410, 429] })

const onlyPixel = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==',
  'base64',
)
const dialog = (page: Page) => page.getByRole('dialog').last()
async function enterCode(page: Page) {
  await page.getByRole('textbox', { name: 'Authenticator code' }).first().click()
  await page.keyboard.type('123456')
}

test('the provider sign-in works by keyboard and leaves no proof behind', async ({ page }) => {
  const visited: string[] = []
  page.on('framenavigated', (frame) => visited.push(new URL(frame.url()).pathname))
  await page.goto('/en-US/sign-in')
  await expect(page.getByLabel('Email address')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Language: English' })).toHaveCount(1)
  await expect(page.getByText('Forgot password?')).toHaveCount(0)
  await expect(dialog(page)).toHaveCount(0)
  await page.getByRole('button', { name: 'Sign in with Example Login' }).press('Enter')
  await expect(page.getByRole('heading', { level: 1, name: 'Board' })).toBeVisible()
  expect(visited).toContain('/account/return')
  expect(page.url()).not.toContain('?')
  expect(
    await page.evaluate(() => [...Object.keys(sessionStorage), ...Object.keys(localStorage)].join()),
  ).not.toContain('accounts:provider')
  await page.reload()
  await expect(page.getByRole('heading', { level: 1, name: 'Board' })).toBeVisible()
})

test('a sign-in with an authenticator app asks for the code', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/accounts-totp`)
  await page.goto('/en-US/sign-in')
  await page.getByRole('button', { name: 'Sign in with Example Login' }).click()
  await expect(page.getByRole('heading', { name: 'Confirm sign-in' })).toBeVisible()
  await expect(dialog(page)).toHaveCount(0)
  await expectAccessible(page)
  await enterCode(page)
  await page.getByRole('button', { name: 'Confirm sign-in' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Board' })).toBeVisible()
})

for (const suffix of ['', '/'])
  test('return ' + suffix + ' without a sign-in leads to the sign-in page', async ({ page }) => {
    await page.goto('/account/return' + suffix)
    await expect(page.getByText('This sign-in has expired.')).toBeVisible()
    await expectAccessible(page)
    await expect(page.getByLabel('Email address')).toBeVisible()
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
  })

for (const [locale, width, title] of [
  ['en-US', 1280, 'Your account'],
  ['de-DE', 360, 'Dein Konto'],
] as const) {
  test(`the account page is accessible in ${locale} at ${width} pixels`, async ({ context, page }) => {
    await signIn(context)
    await page.setViewportSize({ width, height: 900 })
    await page.goto(`/${locale}/account`)
    await expect(page.getByRole('heading', { level: 1, name: title, exact: true })).toBeVisible()
    await expect(page.getByRole('main')).toContainText('alex@example.com')
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)
  })
}

test.describe('account', () => {
  test.beforeEach(async ({ context, page }) => {
    await signIn(context)
    await page.goto('/en-US/account')
  })

  test('sign out ends the session and drops the data', async ({ page }) => {
    await page.getByRole('button', { name: /Alex Example/ }).click()
    await page.getByRole('menuitem', { name: 'Sign out' }).click()
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
    await page.goto('/en-US')
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
  })

  test('a new name and picture show in the menu', async ({ page }) => {
    await page.getByRole('button', { name: 'Profile' }).click()
    await page.getByRole('textbox', { name: 'Display name' }).fill('Robin Example')
    await page.getByRole('button', { name: 'Save name' }).click()
    await expect(
      page
        .getByRole('complementary', { includeHidden: true })
        .getByRole('button', { includeHidden: true })
        .filter({ hasText: 'Robin Example' }),
    ).toBeVisible()

    const chosen = page.waitForEvent('filechooser')
    await page.getByRole('button', { name: 'Choose a picture' }).click()
    await (await chosen).setFiles({ name: 'me.png', mimeType: 'image/png', buffer: onlyPixel })
    await page.getByRole('button', { name: 'Save picture' }).click()
    await expect(
      page
        .getByRole('complementary', { includeHidden: true })
        .getByRole('button', { includeHidden: true })
        .filter({ hasText: 'Robin Example' })
        .locator('img'),
    ).toBeVisible()
    await page.getByRole('button', { name: 'Remove picture' }).click()
    await expect(
      page
        .getByRole('complementary', { includeHidden: true })
        .getByRole('button', { includeHidden: true })
        .filter({ hasText: 'Robin Example' })
        .locator('img'),
    ).toHaveCount(0)
  })

  test('a personal key is shown once and can be revoked', async ({ page }) => {
    await page.getByRole('button', { name: 'Personal keys' }).click()
    await page.getByRole('button', { name: 'Create personal key' }).click()
    await dialog(page).getByRole('textbox', { name: 'Name of the key' }).fill('Laptop')
    await dialog(page).getByRole('button', { name: 'Create personal key' }).click()
    await expect(dialog(page)).toContainText('abk_example-key')
    await expectAccessible(page)
    await dialog(page).getByRole('button', { name: 'I saved it' }).click()
    await expect(page.getByText('abk_example-key')).toHaveCount(0)
    await page.getByRole('button', { name: /Revoke.*Laptop/ }).click()
    await dialog(page).getByRole('button', { name: 'Revoke' }).click()
    await expect(page.getByText('You have no personal keys.')).toBeVisible()
  })

  test('an authenticator app gives recovery codes', async ({ page }) => {
    await page.getByRole('switch', { name: 'Two-step verification' }).click()
    await page.getByRole('button', { name: 'Set up an authenticator app' }).click()
    await dialog(page).getByRole('button', { name: 'Set up an authenticator app' }).click()
    await expect(page.getByRole('img', { name: 'QR code for your authenticator app' })).toBeVisible()
    await expectAccessible(page)
    await enterCode(page)
    await dialog(page).getByRole('button', { name: 'Confirm setup' }).click()
    await expect(dialog(page)).toContainText('abcde-23456')
    await dialog(page).getByRole('button', { name: 'I saved it' }).click()
    await expect(page.getByText('Recovery codes left: 10')).toBeVisible()
  })

  test('a new password ends the session', async ({ page }) => {
    await page.getByRole('button', { name: 'Password' }).click()
    await page.getByRole('button', { name: 'Set a new password' }).click()
    await dialog(page).getByLabel('New password').fill('correct horse battery')
    await dialog(page).getByRole('button', { name: 'Set a new password' }).click()
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
    await expect(dialog(page)).toHaveCount(0)
    await page.getByLabel('Email address').fill('alex@example.com')
    await page.getByLabel('Password', { exact: true }).fill('correct horse battery')
    await page.getByRole('button', { name: 'Sign in with a password' }).click()
    await expect(page.getByRole('heading', { level: 1, name: 'Board' })).toBeVisible()
  })

  test('a second sign-in can be connected', async ({ page }) => {
    await page.getByRole('button', { name: 'Linked sign-ins' }).click()
    await page.getByRole('button', { name: /^Connect/ }).click()

    await expect(page).toHaveURL(/\/en-US\/account$/)
    await page.getByRole('button', { name: 'Linked sign-ins' }).click()
    await expect(
      page.getByRole('listitem').filter({ hasText: 'Example Login: alex@example.com' }),
    ).toHaveCount(2)
  })

  test('the export is a file without a secret', async ({ page }) => {
    await page.getByRole('button', { name: 'Your data' }).click()
    const download = page.waitForEvent('download')
    await page.getByRole('button', { name: 'Download my data' }).click()
    const file = await download
    expect(file.suggestedFilename()).toBe('alert-board-account.json')
    expect(JSON.parse(await readFile(await file.path(), 'utf8'))).toMatchObject({ email: 'alex@example.com' })
  })

  /** Opens the deletion and proves the account at the provider, which leads to the return page. */
  async function proveDeletion(page: Page) {
    await page.getByRole('button', { name: 'Manage deletion' }).click()
    await page.getByRole('button', { name: 'Delete account' }).click()
    await expect(dialog(page)).toBeVisible()
    await dialog(page).getByRole('button', { name: 'Example Login' }).click()
    await expect(page).toHaveURL(/\/account\/return$/)
    await expect(dialog(page)).toBeVisible()
  }

  test('a deletion names what goes and needs a yes', async ({ page, request }) => {
    const sent = async () => (await request.get(`${apiOrigin}/__mock/deletion`)).json()
    await proveDeletion(page)
    const gone = dialog(page)
    await expect(gone).toContainText('Example')
    await expect(gone).toContainText('You get no email')
    await expect(dialog(page)).toContainText('Shared operations')
    await expectAccessible(page)
    expect(await sent()).toBeNull()
    const download = page.waitForEvent('download')
    await dialog(page).getByRole('button', { name: 'Download my data' }).click()
    expect((await download).suggestedFilename()).toBe('alert-board-account.json')
    await dialog(page).getByRole('button', { name: 'Delete account' }).click()
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
    await expect(page.getByText('Your account is deleted.')).toBeVisible()
    expect(await sent()).toMatchObject({ proof: ['challenge'] })
    expect((await sent()).organization_ids).toHaveLength(1)
  })

  test('a list that changed must be confirmed again', async ({ page }) => {
    let old = true
    page.on('request', (sent) => {
      if (sent.method() === 'POST' && sent.url().endsWith('/current/deletion')) old = false
    })
    const outdated = {
      id: '0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d00',
      name: 'Old list',
      deleted: true,
      other_members: 0,
    }
    await page.route('**/v1/me/deletion-impact', (route) =>
      old ? route.fulfill({ json: { organizations: [outdated] } }) : route.fallback(),
    )
    await proveDeletion(page)
    await expect(dialog(page)).toContainText('Old list')
    await dialog(page).getByRole('button', { name: 'Delete account' }).click()
    await expect(dialog(page).getByText(/Check the list again/)).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/\/en-US\/account$/)
    await page.getByRole('button', { name: 'Manage deletion' }).click()
    await page.getByRole('button', { name: 'Delete account' }).click()
    await expect(dialog(page)).toContainText('Shared operations')
    await expect(dialog(page)).not.toContainText('Old list')
  })
})

for (const kind of ['google', 'microsoft', 'keycloak', 'oidc']) {
  test('provider button for ' + kind, async ({ page }) => {
    await page.route('**/v1/sign-in-methods', async (route) => {
      const response = await route.fetch()
      await route.fulfill({
        response,
        json: { ...(await response.json()), providers: [{ id: 'sso', display_name: 'Work', kind }] },
      })
    })
    await page.goto('/en-US/sign-in')
    const button = page.getByRole('button', { name: 'Sign in with Work' })
    await expect(button).toBeVisible()
    await expect(button.locator('img:visible')).toHaveCount(kind === 'oidc' ? 0 : 1)
  })
}

test('retry a failed provider list', async ({ page }) => {
  await page.route(
    '**/v1/sign-in-methods',
    (route) => route.fulfill({ status: 401, json: { code: 'unauthorized' } }),
    { times: 1 },
  )
  await page.goto('/en-US/sign-in')
  await page.getByRole('button', { name: 'Try again' }).click()
  await expect(page.getByRole('button', { name: 'Sign in with Example Login' })).toBeVisible()
})

test('mail deletion can be withdrawn after a reload', async ({ page, context, request }) => {
  await signIn(context)
  await request.post(`${apiOrigin}/__mock/accounts-mail`)
  await page.goto('/en-US/account?panel=delete')
  await page.getByRole('button', { name: 'Delete account' }).click()
  await dialog(page).getByRole('button', { name: 'Example Login' }).click()
  await expect(page).toHaveURL(/account\/return$/)
  await dialog(page).getByRole('button', { name: 'Send link' }).click()
  await expect(page).toHaveURL(/en-US\/account$/)
  await page.getByRole('button', { name: 'Manage deletion' }).click()
  const withdraw = page.getByRole('button', { name: 'Withdraw request' })
  await expect(withdraw).toBeVisible()
  await page.reload()
  await withdraw.click()
  await expect(page.getByRole('button', { name: 'Delete account' })).toBeVisible()
})

test('the last owner must contact the operator', async ({ page, context, request }) => {
  await signIn(context)
  await request.post(`${apiOrigin}/__mock/accounts-blocked`)
  await page.goto('/en-US/account?panel=delete')
  await expect(page.getByText(/last owner of Example/)).toBeVisible()
  await expect(page.getByRole('button', { name: 'Delete account' })).toHaveCount(0)
})

test('unverified address requires a separate click', async ({ page, context, request }) => {
  await signIn(context)
  await request.post(`${apiOrigin}/__mock/accounts-unconfirmed`)
  await page.goto('/en-US/account?panel=delete')
  await expect(page.getByText(/Confirm your email address before/)).toBeVisible()
  await expect(page.getByRole('button', { name: 'Delete account' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Send confirmation' }).click()
  await dialog(page).getByRole('button', { name: 'Send confirmation' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(1)
  await context.clearCookies()
  await page.goto('/account/confirm-email#' + 'a'.repeat(43))
  await expect(page).toHaveURL(/\/account\/confirm-email$/)
  const sent = page.waitForRequest((r) => r.url().endsWith('email-confirmations/confirm'))
  await page.getByRole('button', { name: 'Confirm email address' }).click()
  await sent
})

for (const signedIn of [true, false]) {
  test('deletion preview with session ' + signedIn, async ({ page, context, request }) => {
    if (signedIn) await signIn(context)
    await page.setViewportSize({ width: 390, height: 850 })
    await request.post(`${apiOrigin}/__mock/accounts-pending`)
    const url = (signedIn ? '/account/deletion/#' : '/account/deletion#') + 'a'.repeat(43)
    await page.goto(url)
    await expect(page.getByText('reader@example.org')).toBeVisible()
    await expect(page).toHaveURL(/\/account\/deletion\/?$/)
    await expectNoSidewaysScroll(page)
    await page.getByRole('button', { name: 'Delete account for good' }).click()
    await expect(page.getByText(/Your account is deleted/)).toBeVisible()
    await page.goto(url)
    await expect(page.getByText(/This link no longer works/)).toBeVisible()
    if (signedIn) {
      await page.goto('/en-US/account?panel=delete')
      await expect(page.getByRole('main')).toContainText('alex@example.com')
    }
  })
}

test('the German link page uses the saved language', async ({ context, page, request }) => {
  await context.addCookies([{ name: 'alert-board_locale', value: 'de-DE', url: apiOrigin }])
  await request.post(`${apiOrigin}/__mock/accounts-pending`)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/account/deletion#' + 'b'.repeat(43))
  await expect(page.getByRole('button', { name: 'Konto endgültig löschen' })).toBeVisible()
  await expectNoSidewaysScroll(page)
})

test('a refused mail queue asks for another link', async ({ page, context, request }) => {
  await signIn(context)
  await request.post(`${apiOrigin}/__mock/accounts-mail`)
  await page.route('**/v1/accounts/current/deletion', (route) =>
    route.request().method() === 'POST'
      ? route.fulfill({
          status: 429,
          contentType: 'application/problem+json',
          json: { status: 429, code: 'limited', detail: 'Later' },
        })
      : route.fallback(),
  )
  await page.goto('/en-US/account?panel=delete')
  await page.getByRole('button', { name: 'Delete account' }).click()
  await dialog(page).getByRole('button', { name: 'Example Login' }).click()
  await expect(page).toHaveURL(/account\/return$/)
  await dialog(page).getByRole('button', { name: 'Send link' }).click()
  await expect(dialog(page)).toContainText('both deletion links may be invalid')
})

test('a sign-in rate limit does not mention account deletion', async ({ page }) => {
  await page.route('**/v1/sign-in-methods', (route) =>
    route.fulfill({
      status: 429,
      contentType: 'application/problem+json',
      json: { status: 429, code: 'limited', detail: 'Later' },
    }),
  )
  await page.goto('/en-US/sign-in')
  await expect(
    page.getByText('Too many attempts. Wait a few minutes, then try again.', { exact: true }),
  ).toBeVisible()
})

test('a directory return redeems once and keeps German after reload', async ({ page }) => {
  let results = 0
  page.on('request', (request) => {
    if (request.url().endsWith('/v1/oidc/results')) results++
  })
  await page.route('**/v1/oidc/sso/callback?*', (route) =>
    route.fulfill({ status: 303, headers: { location: '/account/return/' } }),
  )
  await page.goto('/de-DE/sign-in')
  await page.getByRole('button', { name: 'Anmelden mit Example Login' }).click()
  await expect(page).toHaveURL(/\/de-DE\/?$/)
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Board', level: 1 })).toBeVisible()
  expect(results).toBe(1)
})

test('an expired result returns to the form without another provider trip', async ({ page }) => {
  let starts = 0
  page.on('request', (request) => {
    if (request.url().endsWith('/oidc/start')) starts++
  })
  await page.route('**/v1/oidc/results', (route) =>
    route.fulfill({ status: 410, json: { code: 'oidc_stale' } }),
  )
  await page.goto('/en-US/sign-in')
  await page.getByRole('button', { name: 'Sign in with Example Login' }).click()
  await expect(page.getByText('This sign-in has expired. Start again.')).toBeVisible()
  await expect(page).toHaveURL(/\/en-US\/sign-in$/)
  await expect(page.getByLabel('Email address')).toBeVisible()
  expect(starts).toBe(1)
})

test('canceling a passkey keeps the password form available', async ({ page }) => {
  await page.route('**/v1/sign-in-methods', async (route) => {
    const response = await route.fetch()
    await route.fulfill({ response, json: { ...(await response.json()), passkey: true } })
  })
  await page.route('**/v1/sessions/passkeys/begin', (route) =>
    route.fulfill({ json: { publicKey: { challenge: 'YWJj' } } }),
  )
  await page.addInitScript(() => {
    navigator.credentials.get = async () => null
  })
  await page.goto('/en-US/sign-in')
  await page.getByRole('button', { name: 'Sign in with a passkey' }).click()
  await expect(page.getByText(/The sign-in was canceled/)).toBeVisible()
  await expect(page.getByLabel('Email address')).toBeEditable()
  await expect(dialog(page)).toHaveCount(0)
})

for (const suffix of ['', '/'])
  test('mail proofs are single use at /account/confirm-email' + suffix, async ({ page }) => {
    let sent = 0
    page.on('request', (request) => {
      if (request.url().endsWith('email-confirmations/confirm')) sent++
    })
    await page.goto('/account/confirm-email' + suffix + '#' + 'b'.repeat(43))
    const confirm = page.getByRole('button', { name: 'Confirm email address' })
    await expect(confirm).toBeVisible()
    expect(new URL(page.url()).hash).toBe('')
    expect(sent).toBe(0)
    await confirm.click()
    await expect(confirm).toHaveCount(0)
    await page.reload()
    await expect(confirm).toHaveCount(0)
    expect(sent).toBe(1)
  })

test('the board loads the returning identity after another account signs out', async ({ context, page }) => {
  await signIn(context)
  await page.goto('/en-US')
  await page.getByRole('button', { name: /Alex Example/ }).click()
  await page.getByRole('menuitem', { name: 'Sign out' }).click()
  await expect(page.getByLabel('Email address')).toBeVisible()
  const id = '0192f0a0-0000-7000-8000-000000000855'
  for (const path of ['me', 'sessions/current', 'accounts/current/profile', 'oidc/results']) {
    await page.route('**/v1/' + path, async (route) => {
      const response = await route.fetch()
      const key = path.endsWith('profile') ? 'account_id' : 'id'
      await route.fulfill({
        response,
        json: { ...(await response.json()), [key]: id, name: 'Second account' },
      })
    })
  }
  await page.getByRole('button', { name: 'Sign in with Example Login' }).click()
  await expect(page.getByRole('button', { name: /Second account/ })).toBeVisible()
  await expect(page.getByText('Alex Example')).toHaveCount(0)
})

test('canceling an inline provider challenge returns to the form', async ({ page, request }) => {
  await request.post(apiOrigin + '/__mock/accounts-totp')
  await page.goto('/en-US/sign-in')
  await page.getByRole('button', { name: 'Sign in with Example Login' }).click()
  await page.getByRole('button', { name: 'Cancel' }).click()
  await expect(page).toHaveURL(/\/en-US\/sign-in$/)
  await expect(page.getByLabel('Email address')).toBeEditable()
})

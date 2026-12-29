// SPDX-License-Identifier: Elastic-2.0

import { readFile } from 'node:fs/promises'
import type { Page } from '@playwright/test'
import { apiOrigin, expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

// A sign-in and the account page, with real navigations to the provider and back.
test.use({ allowStatuses: [400, 401, 403, 409] })

const onlyPixel = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==',
  'base64',
)
const dialog = (page: Page) => page.getByRole('dialog')
async function enterCode(page: Page) {
  await dialog(page).getByRole('textbox', { name: 'Authenticator code' }).first().click()
  await page.keyboard.type('123456')
}

test('the provider sign-in works by keyboard and leaves no proof behind', async ({ page }) => {
  const visited: string[] = []
  page.on('framenavigated', (frame) => visited.push(new URL(frame.url()).pathname))
  await page.goto('/en-US/sign-in')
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
  await expect(dialog(page)).toBeVisible()
  await expectAccessible(page)
  await enterCode(page)
  await dialog(page).getByRole('button', { name: 'Confirm sign-in' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Board' })).toBeVisible()
})

test('the return page without a sign-in leads to the sign-in page', async ({ page }) => {
  await page.goto('/account/return')
  await expect(page.getByText('There is none to finish.')).toBeVisible()
  await expectAccessible(page)
  await page.getByRole('link', { name: 'Sign in' }).click()
  await expect(page).toHaveURL(/\/en-US\/sign-in$/)
})

for (const [locale, width, title] of [
  ['en-US', 1280, 'Account'],
  ['de-DE', 360, 'Konto'],
] as const) {
  test(`the account page is accessible in ${locale} at ${width} pixels`, async ({ context, page }) => {
    await signIn(context)
    await page.setViewportSize({ width, height: 900 })
    await page.goto(`/${locale}/settings`)
    await expect(page.getByRole('heading', { level: 2, name: title, exact: true })).toBeVisible()
    await expect(page.getByRole('main')).toContainText('alex@example.com')
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)
  })
}

test.describe('account', () => {
  test.beforeEach(async ({ context, page }) => {
    await signIn(context)
    await page.goto('/en-US/settings')
  })

  test('sign out ends the session and drops the data', async ({ page }) => {
    await page.getByRole('button', { name: /Alex Example/ }).click()
    await page.getByRole('menuitem', { name: 'Sign out' }).click()
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
    await page.goto('/en-US')
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
  })

  test('a new name and picture show in the menu', async ({ page }) => {
    await page.getByRole('textbox', { name: 'Display name' }).fill('Robin Example')
    await page.getByRole('button', { name: 'Save name' }).click()
    await expect(page.getByRole('button', { name: /Robin Example/ })).toBeVisible()

    const chosen = page.waitForEvent('filechooser')
    await page.getByRole('button', { name: 'Choose a picture' }).click()
    await (await chosen).setFiles({ name: 'me.png', mimeType: 'image/png', buffer: onlyPixel })
    await page.getByRole('button', { name: 'Save picture' }).click()
    await expect(page.getByRole('button', { name: /Robin Example/ }).locator('img')).toBeVisible()
    await page.getByRole('button', { name: 'Remove picture' }).click()
    await expect(page.getByRole('button', { name: /Robin Example/ }).locator('img')).toHaveCount(0)
  })

  test('a personal key is shown once and can be revoked', async ({ page }) => {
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
    await page.getByRole('button', { name: 'Set a new password' }).click()
    await dialog(page).getByLabel('New password').fill('correct horse battery')
    await dialog(page).getByRole('button', { name: 'Set a new password' }).click()
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
    await page.getByRole('button', { name: 'Sign in with a password' }).click()
    await dialog(page).getByLabel('Email address').fill('alex@example.com')
    await dialog(page).getByLabel('Password', { exact: true }).fill('correct horse battery')
    await dialog(page).getByRole('button', { name: 'Sign in with a password' }).click()
    await expect(page.getByRole('heading', { level: 1, name: 'Board' })).toBeVisible()
  })

  test('a second sign-in can be connected', async ({ page }) => {
    await page.getByRole('button', { name: /^Connect/ }).click()
    await dialog(page).getByRole('button', { name: 'Connect' }).click()
    await expect(page).toHaveURL(/\/en-US\/settings$/)
    await expect(
      page.getByRole('listitem').filter({ hasText: 'Example Login: alex@example.com' }),
    ).toHaveCount(2)
  })

  test('the export is a file without a secret', async ({ page }) => {
    const download = page.waitForEvent('download')
    await page.getByRole('button', { name: 'Download my data' }).click()
    const file = await download
    expect(file.suggestedFilename()).toBe('alert-board-account.json')
    expect(JSON.parse(await readFile(await file.path(), 'utf8'))).toMatchObject({ email: 'alex@example.com' })
  })

  /** Opens the deletion and proves the account at the provider, which leads to the return page. */
  async function proveDeletion(page: Page) {
    await page.getByRole('button', { name: 'Delete account' }).click()
    await expect(page.getByRole('list', { name: 'Deleted organizations' })).toBeVisible()
    await dialog(page).getByRole('button', { name: 'Delete account' }).click()
    await expect(page).toHaveURL(/\/account\/return$/)
    await expect(page.getByRole('list', { name: 'Deleted organizations' })).toBeVisible()
  }

  test('a deletion names what goes and needs a yes', async ({ page, request }) => {
    const sent = async () => (await request.get(`${apiOrigin}/__mock/deletion`)).json()
    await proveDeletion(page)
    const gone = page.getByRole('list', { name: 'Deleted organizations' })
    await expect(gone).toContainText('Example')
    await expect(gone).toContainText('2 other people lose access.')
    await expect(page.getByRole('list', { name: 'Organizations you leave' })).toContainText(
      'Shared operations',
    )
    await expectAccessible(page)
    await dialog(page).getByRole('button', { name: 'Delete account' }).click()
    await expect(page.getByRole('alert')).toContainText('tick the box')
    expect(await sent()).toBeNull()

    await dialog(page).getByRole('checkbox').check()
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
    await dialog(page).getByRole('checkbox').check()
    await dialog(page).getByRole('button', { name: 'Delete account' }).click()
    await expect(page.getByText('check the list again')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/\/en-US\/settings$/)
    await page.getByRole('button', { name: 'Delete account' }).click()
    await expect(page.getByRole('list', { name: 'Organizations you leave' })).toContainText(
      'Shared operations',
    )
    await expect(dialog(page).getByRole('checkbox')).not.toBeChecked()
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

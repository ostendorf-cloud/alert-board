// SPDX-License-Identifier: Elastic-2.0

import { expect, expectAccessible, signIn, test } from './fixtures.ts'

test.describe('channels and tokens', () => {
  test.use({ allowStatuses: [401, 502] })

  test.beforeEach(async ({ context }) => {
    await signIn(context)
  })

  test('a channel that Telegram refuses says so', async ({ page }) => {
    await page.goto('/en-US/notifications')
    await expectAccessible(page)
    await page.getByRole('button', { name: 'Send test message On call' }).click()
    await expect(page.getByText('Telegram did not accept the message.')).toBeVisible()
  })

  test('a new token is shown once and can be revoked', async ({ page }) => {
    await page.goto('/en-US/tokens')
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

  test('the settings show the account, and sign out ends the session', async ({ page }) => {
    await page.goto('/en-US/settings')
    await expect(page.getByRole('main')).toContainText('alex@example.com')
    await expectAccessible(page)
    await page.getByRole('button', { name: /Alex Example/ }).click()
    await page.getByRole('menuitem', { name: 'Sign out' }).click()
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
  })
})

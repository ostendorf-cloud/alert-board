// SPDX-License-Identifier: Elastic-2.0

import { expect, expectAccessible, signIn, test } from './fixtures.ts'

test('the sign-in page switches the language and keeps a chosen dark mode', async ({ page }) => {
  await page.goto('/en-US/sign-in')
  await expectAccessible(page)
  await page.emulateMedia({ colorScheme: 'light' })

  await page.getByRole('button', { name: 'Language: English' }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/\/de-DE\/sign-in$/)
  await expect(page.getByRole('button', { name: 'Sprache: Deutsch' })).toBeVisible()

  await page.getByRole('button', { name: 'Farbmodus' }).click()
  await page.getByRole('menuitemradio', { name: 'Dunkel' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await page.reload()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await expect(page.locator('html')).toHaveAttribute('data-theme-preference', 'dark')
})

test('Your account keeps the selected language across reloads', async ({ context, page }) => {
  await signIn(context)
  await page.goto('/en-US/settings?tab=tokens')
  await page.getByRole('button', { name: /Alex Example/ }).press('Enter')
  await expect(page.getByRole('menuitem', { name: 'Settings' })).toHaveAccessibleDescription(
    'Notifications, API tokens, AI',
  )
  await page.getByRole('menuitem', { name: 'Your account' }).press('Enter')
  await page.getByRole('button', { name: /English/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/de-DE\/account$/)
  await page.reload()
  await page.getByText('Dunkel', { exact: true }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
})

test('General keeps light and system preferences after reload', async ({ context, page }) => {
  await signIn(context)
  await page.emulateMedia({ colorScheme: 'dark' })
  await page.goto('/en-US/settings?tab=general')
  for (const mode of ['Light', 'System']) {
    await page.getByText(mode, { exact: true }).click()
    await page.reload()
    await expect(page.locator('html')).toHaveAttribute('data-theme-preference', mode.toLowerCase())
    await expect(page.locator('html')).toHaveClass(mode === 'System' ? /dark/ : /^((?!dark).)*$/)
  }
})

test('the configuration error has a title and a readable line length', async ({ context }) => {
  // Nuxt reports the startup error that triggers this page.
  const page = await context.newPage()
  const errors: string[] = []
  page.on('console', (message) => {
    if (message.type() === 'error') errors.push(message.text())
  })
  page.on('pageerror', (error) => errors.push(error.message))
  await page.route('**/config.json', (route) => route.fulfill({ json: {} }))
  await page.setViewportSize({ width: 2560, height: 900 })
  await page.goto('/en-US')
  const heading = page.getByRole('heading', { level: 1, name: 'The settings are missing' })
  await expect(heading).toBeVisible()
  await expect(page).toHaveTitle(/The settings are missing/)
  expect((await heading.boundingBox())!.width).toBeLessThan(800)
  await page.setViewportSize({ width: 360, height: 800 })
  await expectAccessible(page)
  expect(errors).toEqual(['[NUXT_E1005]'])
})

test('old deletion bookmarks retain the locale and open the panel without deleting', async ({
  context,
  page,
}) => {
  await signIn(context)
  await page.goto('/de-DE/settings?tab=general&keep=yes#delete')
  await expect(page).toHaveURL(/de-DE\/account\?keep=yes&panel=delete$/)
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.reload()
  await expect(page.getByRole('button', { name: 'Konto löschen', exact: true })).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page).toHaveURL(/de-DE\/account\?keep=yes$/)
})

for (const bookmark of ['account-keys', 'account-security']) {
  test(`old ${bookmark} bookmark keeps the locale and query on reload`, async ({ context, page }) => {
    await signIn(context)
    await page.goto(`/de-DE/settings?tab=general&keep=yes#${bookmark}`)
    const keys = bookmark === 'account-keys'
    const destination = '/de-DE/account?keep=yes' + (keys ? '&panel=api-keys' : '')
    const control = keys
      ? page.getByRole('dialog', { name: 'Persönliche Schlüssel' })
      : page.getByRole('heading', { name: 'Anmeldung', exact: true })
    await expect(page).toHaveURL(destination)
    await expect(control).toBeVisible()
    await page.reload()
    await expect(page).toHaveURL(destination)
    await expect(control).toBeVisible()
  })
}

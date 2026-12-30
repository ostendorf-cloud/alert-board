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

test('the account menu keeps the open tab when switching language', async ({ context, page }) => {
  await signIn(context)
  await page.goto('/en-US/settings?tab=tokens')
  await page.getByRole('button', { name: /Alex Example/ }).press('Enter')
  await page.getByRole('menuitem', { name: 'Language' }).press('ArrowRight')
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/de-DE\/settings\?tab=tokens$/)
  await page.reload()
  await page.getByRole('link', { name: 'Allgemein', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Darstellung' })).toHaveCount(1)
  await expect(page.getByText('Example Login:', { exact: false }).first()).toBeVisible()
  await page.getByRole('button', { name: /Farbschema/ }).click()
  await page.getByRole('menuitemradio', { name: 'Dunkel' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
})

test('General keeps light and system preferences after reload', async ({ context, page }) => {
  await signIn(context)
  await page.emulateMedia({ colorScheme: 'dark' })
  await page.goto('/en-US/settings?tab=general')
  for (const mode of ['Light', 'System']) {
    await expect(page.getByText('Example Login:', { exact: false }).first()).toBeVisible()
    await page.getByRole('main').getByRole('button', { name: /Theme/ }).click()
    await page.getByRole('menuitemradio', { name: mode }).click()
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

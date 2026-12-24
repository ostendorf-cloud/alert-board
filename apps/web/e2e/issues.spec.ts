// SPDX-License-Identifier: Elastic-2.0

import { apiOrigin, expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

test.beforeEach(async ({ context }) => {
  await signIn(context)
})

test('adds and removes a repository', async ({ page }) => {
  await page.goto('/en-US/issues')
  await expect(page.getByRole('heading', { level: 2, name: 'example/shop' })).toBeVisible()
  await expectAccessible(page)

  await page.getByRole('button', { name: 'Add repository' }).click()
  const dialog = page.getByRole('dialog', { name: 'Add a repository' })
  await dialog.getByRole('button', { name: 'Continue at GitHub' }).click()
  await expect(dialog.getByText('Enter the repository as owner/name.')).toBeVisible()
  await dialog.getByLabel('Repository').fill('example/tools')
  await dialog.getByRole('button', { name: 'Continue at GitHub' }).click()
  await expect(page.getByRole('status').filter({ hasText: 'The repository is added.' })).toBeVisible()
  await expect(page.getByRole('heading', { level: 2, name: 'example/tools' })).toBeVisible()

  await page.getByRole('button', { name: 'Delete example/tools' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Remove repository' }).click()
  await expect(page.getByRole('heading', { level: 2, name: 'example/tools' })).toHaveCount(0)
})

test('says why a repository was not added', async ({ page }) => {
  await page.goto('/de-DE/issues?error=not_available')
  await expect(page.getByRole('alert')).toContainText('Schreibzugriff')
  await expectAccessible(page)
})

test('sends the edited text and links the issue', async ({ page, request }) => {
  await page.goto('/en-US')
  await page.getByRole('link', { name: /requests fail/ }).click()
  await page.getByRole('button', { name: 'Create GitHub issue' }).click()
  const dialog = page.getByRole('dialog', { name: 'Create a GitHub issue' })
  await expect(dialog).toContainText('Everyone who can read the repository')
  await expect(dialog.getByLabel('Title')).toHaveValue('More than 5 percent of requests fail')
  await expect(dialog.getByLabel('Text')).toHaveValue(/namespace: shop/)
  await expect(dialog.getByLabel('Text')).toHaveValue(/A restart<\/b> often helped/)
  await expectAccessible(page)

  await dialog.getByLabel('Text').fill('Only this goes to GitHub.')
  // A live update of the alert does not undo the edit.
  await request.post(`${apiOrigin}/__mock/reorder`)
  await expect(dialog.getByLabel('Text')).toHaveValue('Only this goes to GitHub.')
  await dialog.getByRole('button', { name: 'Create GitHub issue' }).click()

  const link = page.getByRole('link', { name: /example\/shop#12/ })
  await expect(link).toHaveAttribute('href', 'https://github.com/example/shop/issues/12')
  await expect(link).toHaveAttribute('rel', /noopener/)
  await expect(page.getByRole('button', { name: 'Create GitHub issue' })).toHaveCount(0)
  const sent = await (await request.get(`${apiOrigin}/__mock/sent`)).json()
  expect(sent.body).toBe('Only this goes to GitHub.')
})

test.describe('without a clear answer of GitHub', () => {
  test.use({ allowStatuses: [401, 502] })

  test('shows the unconfirmed entry, on a phone too', async ({ page, request }) => {
    await page.setViewportSize({ width: 360, height: 800 })
    await page.goto('/en-US')
    await request.post(`${apiOrigin}/__mock/unclear`)
    await page.getByRole('link', { name: /requests fail/ }).click()
    await page.getByRole('button', { name: 'Create GitHub issue' }).click()
    const dialog = page.getByRole('dialog', { name: 'Create a GitHub issue' })
    await expectNoSidewaysScroll(page)
    await dialog.getByRole('button', { name: 'Create GitHub issue' }).click()
    await expect(dialog.getByRole('alert')).toContainText('look in the repository')
    await expect(dialog).toContainText('the issue may exist')
    await dialog.getByRole('button', { name: 'Cancel' }).click()

    await expect(page.getByText(/GitHub did not confirm an issue in example\/shop/)).toBeVisible()
    await expect(page.getByRole('button', { name: 'Create again' })).toBeVisible()
    await expectNoSidewaysScroll(page)
    await expectAccessible(page)
  })
})

test.describe('when GitHub refuses the issue', () => {
  test.use({ allowStatuses: [401, 502] })

  test('says why in the language of the page', async ({ page, request }) => {
    await page.goto('/de-DE')
    await request.post(`${apiOrigin}/__mock/issues-off`)
    await page.getByRole('link', { name: /requests fail/ }).click()
    await page.getByRole('button', { name: 'GitHub-Issue anlegen' }).click()
    const dialog = page.getByRole('dialog', { name: 'GitHub-Issue anlegen' })
    await dialog.getByRole('button', { name: 'GitHub-Issue anlegen' }).click()
    await expect(dialog).toContainText('Issues sind in diesem Repository abgeschaltet.')
    await expect(dialog).not.toContainText('switched off')
    await expectAccessible(page)
  })
})

test('offers no issue without a repository', async ({ page, request }) => {
  await page.goto('/en-US')
  await request.post(`${apiOrigin}/__mock/no-targets`)
  await page.getByRole('link', { name: /requests fail/ }).click()
  await expect(page.getByRole('button', { name: 'Silence' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Create GitHub issue' })).toHaveCount(0)
})

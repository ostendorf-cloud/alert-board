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

test.describe('windkraft without a GitHub App', () => {
  test.use({ allowStatuses: [401, 502] })
  for (const state of ['New', 'Backlog']) {
    test('creates a task in ' + state, async ({ page, request }) => {
      await request.post(`${apiOrigin}/__mock/no-app`)
      await page.setViewportSize({ width: 360, height: 800 })
      await page.goto('/en-US/issues')
      await page.getByRole('button', { name: 'Add windkraft project' }).click()
      const dialog = page.getByRole('dialog')
      await dialog.getByLabel('API address').fill('https://api.example.org')
      await dialog.getByLabel('Token').fill('wkp_full')
      await dialog.getByRole('button', { name: 'List projects' }).click()
      await expect(dialog.getByRole('alert')).toContainText('Create tasks')
      await dialog.getByLabel('Token').fill('wkp_test')
      await dialog.getByRole('button', { name: 'List projects' }).click()
      await dialog.getByRole('button', { name: 'Save project' }).click()
      await expect(page.getByRole('heading', { name: 'Shop' })).toBeVisible()
      await page.goto('/en-US')
      await page.getByRole('link', { name: /requests fail/ }).click()
      const create = page.getByRole('button', { name: 'Create windkraft task' })
      await create.click()
      await expect(dialog.getByRole('radio', { name: 'New' })).toBeChecked()
      await expectNoSidewaysScroll(page)
      await expectAccessible(page)
      if (state === 'Backlog') {
        await request.post(`${apiOrigin}/__mock/unclear`)
        await dialog.getByRole('radio', { name: 'Backlog' }).click()
        await dialog.getByRole('button', { name: 'Create windkraft task' }).click()
        await expect(dialog.getByRole('alert')).toContainText('may exist')
        await dialog.getByRole('button', { name: 'Cancel' }).click()
        await expect(page.getByText(/Check Shop in windkraft/)).toBeVisible()
        await page.getByRole('button', { name: 'Create again' }).click()
        await expect(dialog.getByRole('radio', { name: 'New' })).toBeChecked()
        await dialog.getByRole('radio', { name: 'Backlog' }).click()
      }
      await dialog.getByLabel('Text', { exact: true }).fill('Reviewed text')
      await dialog.getByRole('button', { name: 'Create windkraft task' }).click()
      await expect(page.getByText('Shop#12')).toBeVisible()
      await expect(create).toHaveCount(0)
      const sent = await (await request.get(`${apiOrigin}/__mock/sent`)).json()
      expect(sent).toMatchObject({ state: state.toLowerCase(), body: 'Reviewed text' })
      await page.goto('/en-US/issues')
      await page.getByRole('button', { name: 'Delete Shop' }).click()
      await page.getByRole('alertdialog').getByRole('button', { name: 'Remove project' }).click()
      await expect(page.getByRole('heading', { name: 'Shop' })).toHaveCount(0)
    })
  }
})

for (const [locale, heading] of [
  ['en-US', 'Automatic windkraft tasks'],
  ['de-DE', 'Automatische windkraft-Aufgaben'],
] as const) {
  test('automation defaults in ' + locale, async ({ page }) => {
    await page.goto('/' + locale + '/issues')
    await expect(page.getByRole('heading', { name: heading })).toBeVisible()
    await expect(page.getByRole('spinbutton')).toHaveValue('5')
    await expect(page.getByRole('switch', { name: /windkraft/i })).not.toBeChecked()
  })
}

test('saves an exception and restores default routing', async ({ page }) => {
  const project = '0192f0a0-0000-7000-8000-000000000910'
  await page.route('**/targets*', (route) =>
    route.fulfill({
      json: {
        items: [
          { id: project, kind: 'windkraft', project_name: 'Billing', server_url: 'https://example.org' },
        ],
      },
    }),
  )
  await page.goto('/en-US/sources')
  const form = page.locator('form').filter({ hasText: 'Save task settings' })
  const select = form.getByLabel('Cluster')
  await expect(select).toHaveValue('')
  for (const value of [project, '']) {
    await select.selectOption(value)
    await form.getByRole('button', { name: 'Save task settings' }).click()
    await expect(page.getByText('Task settings saved.').first()).toBeVisible()
    await page.reload()
    await expect(select).toHaveValue(value)
  }
})

test('switches automation off while a removed project blocks a source', async ({ page }) => {
  const blocked = { source_id: 'a', target_id: 'b', blocked: true }
  let saved: unknown
  await page.route('**/windkraft-automation', (route) => {
    if (route.request().method() === 'PUT') {
      saved = route.request().postDataJSON()
      return route.fulfill({ status: 204 })
    }
    return route.fulfill({
      json: { enabled: true, default_target_id: 'c', state: 'new', daily_limit: 5, overrides: [blocked] },
    })
  })
  await page.goto('/en-US/issues')
  const save = page.getByRole('button', { name: 'Save task settings' })
  await expect(save).toBeDisabled()
  await page.getByRole('switch', { name: 'Create windkraft tasks automatically' }).click()
  await save.click()
  await expect(page.getByText('Task settings saved.').first()).toBeVisible()
  expect(saved).toMatchObject({ enabled: false, overrides: [blocked] })
})

test('members do not load automation settings', async ({ page }) => {
  let requested = false
  await page.route('**/v1/me', async (route) => {
    const res = await route.fetch()
    const data = await res.json()
    data.organizations[0].role = 'member'
    await route.fulfill({ response: res, json: data })
  })
  await page.route('**/windkraft-automation', (route) => {
    requested = true
    return route.fallback()
  })
  await page.goto('/en-US/issues')
  await expect(page.getByRole('heading', { name: 'windkraft projects' })).toBeVisible()
  await expect(page.getByText('Automatic windkraft tasks')).toHaveCount(0)
  expect(requested).toBe(false)
})

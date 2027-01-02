// SPDX-License-Identifier: Elastic-2.0

import type { Page } from '@playwright/test'
import { apiOrigin, expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

const server = 'https://windkraft.example.com'
const serverPanel = `/en-US/integrations?panel=${encodeURIComponent(server)}`

test.beforeEach(async ({ context }) => {
  await signIn(context)
})

/** Signs the person in as a member and counts the requests for the automatic tasks. */
async function asMember(page: Page) {
  const requests = { settings: 0 }
  await page.route('**/v1/me', async (route) => {
    const response = await route.fetch()
    const json = await response.json()
    json.organizations[0].role = 'member'
    await route.fulfill({ response, json })
  })
  await page.route('**/windkraft-automation', (route) => {
    requests.settings++
    return route.fallback()
  })
  return requests
}

for (const [locale, heading, message] of [
  ['en-US', 'Integrations', 'write access'],
  ['de-DE', 'Integrationen', 'Schreibzugriff'],
] as const) {
  test('the old address keeps the answer of GitHub in ' + locale, async ({ page }) => {
    await page.goto(`/${locale}/issues?error=not_available`)
    await expect(page.getByRole('heading', { level: 1, name: heading })).toBeVisible()
    await expect(page.getByRole('alert')).toContainText(message)
    await expect(page).toHaveURL(new RegExp(`/${locale}/integrations$`))
    await expectAccessible(page)
  })
}

test('adds and removes a repository', async ({ page }) => {
  await page.goto('/en-US/integrations')
  await expect(page.getByText('1 repository', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'GitHub' }).click()
  const panel = page.getByRole('dialog', { name: 'GitHub' })
  await expect(page).toHaveURL(/\?panel=github$/)
  await expectAccessible(page)
  await panel.getByRole('button', { name: 'Continue at GitHub' }).click()
  await expect(panel.getByText('Enter the repository as owner/name.')).toBeVisible()
  await expect(panel.getByLabel('Repository')).toBeFocused()
  await panel.getByLabel('Repository').fill('example/tools')
  await panel.getByRole('button', { name: 'Continue at GitHub' }).click()
  await expect(page.getByRole('status').filter({ hasText: 'The repository is added.' })).toBeVisible()
  await expect(page.getByText('2 repositories', { exact: true })).toBeVisible()

  await page.getByRole('button', { name: 'GitHub' }).click()
  for (const name of ['example/tools', 'example/shop']) {
    await panel.getByRole('button', { name: 'Remove ' + name }).click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Remove repository' }).click()
    await expect(panel.getByRole('listitem').filter({ hasText: name })).toHaveCount(0)
  }
  await page.keyboard.press('Escape')
  await expect(page.getByRole('heading', { level: 2, name: 'Connected' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Add repository' })).toBeFocused()
})

test('connects a server, adds a project to it and removes it', async ({ page }) => {
  await page.goto('/en-US/integrations')
  await page.getByRole('button', { name: 'Connect server' }).click()
  const panel = page.getByRole('dialog')
  const connect = async () => {
    await panel.getByLabel('Token').fill('wkp_test')
    await panel.getByRole('button', { name: 'List projects' }).click()
    await panel.getByRole('button', { name: 'Save project' }).click()
  }
  await panel.getByLabel('API address').fill(server)
  await connect()
  await expect(page).toHaveURL(/\?panel=https:\/\/windkraft\.example\.com$|panel=https%3A/)
  await expect(panel.getByRole('heading', { name: 'Windkraft', exact: true })).toBeFocused()

  await panel.getByRole('button', { name: 'Projects', exact: true }).click()
  await panel.getByRole('button', { name: 'Add project' }).click()
  await expect(panel.getByLabel('API address')).toHaveValue(server)
  await expect(panel.getByLabel('Token')).toHaveValue('')
  await connect()
  await expect(panel.getByRole('button', { name: 'Add project' })).toBeVisible()

  await panel.getByRole('button', { name: 'Remove Shop' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Remove project' }).click()
  await expect(panel).toHaveCount(0)
  await expect(page.getByText('windkraft.example.com')).toHaveCount(0)
  await expect(page).toHaveURL(/\/integrations$/)
})

test('a second server adds its host to the projects', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/integrations`)
  await page.goto('/en-US/integrations?panel=windkraft-new')
  const panel = page.getByRole('dialog', { name: 'Another Windkraft server' })
  await panel.getByLabel('API address').fill('https://other.example.com')
  await panel.getByLabel('Token').fill('wkp_test')
  await panel.getByRole('button', { name: 'List projects' }).click()
  await panel.getByRole('button', { name: 'Save project' }).click()
  const opened = page.getByRole('dialog', { name: 'Windkraft', exact: true })
  await expect(opened).toContainText('apply to all Windkraft servers')
  await expect(opened.getByLabel('Cluster')).toContainText('Shop · other.example.com')
})

test.describe('disconnecting', () => {
  test.use({ allowStatuses: [401, 503] })
  test('says how many projects are left when a removal fails', async ({ page, request }) => {
    await request.post(`${apiOrigin}/__mock/integrations`)
    await page.goto(serverPanel)
    const panel = page.getByRole('dialog')
    const question = page.getByRole('alertdialog')
    await panel.getByLabel('At most per day').fill('7')
    await request.post(`${apiOrigin}/__mock/keep-target`)
    await panel.getByRole('button', { name: 'Disconnect' }).click()
    await expect(question).toContainText('infrastructure, monitoring, and webshop')
    await expect(question).toContainText('Automatic tasks stop, because the default project is among them.')
    await expect(question).toContainText('not saved yet')
    await question.getByRole('button', { name: 'Disconnect' }).click()
    await expect(panel.getByRole('alert').first()).toContainText('1 project is still connected.')
    // The form shows what the server has now.
    await expect(panel.getByLabel('At most per day')).toHaveValue('5')

    await panel.getByRole('button', { name: 'Disconnect' }).click()
    await question.getByRole('button', { name: 'Disconnect' }).click()
    await expect(panel).toHaveCount(0)
    await expect(page.getByText('windkraft.example.com')).toHaveCount(0)
    await expect(page.getByRole('heading', { level: 1 })).toBeFocused()
  })
})

test('saves every setting and shows it again', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/integrations`)
  await page.goto(serverPanel)
  const panel = page.getByRole('dialog')
  const more = panel.getByRole('button', { name: 'More settings' })
  await panel.getByLabel('From severity').selectOption('critical')
  await panel.getByLabel('At most per day').fill('9')
  await panel.getByLabel('Cluster').selectOption('No tasks')
  await panel.getByLabel('Uptime Kuma').selectOption('infrastructure (default)')
  await panel.getByLabel('Webshop').selectOption('webshop')
  await more.click()
  await panel.getByLabel('Default project').selectOption('monitoring')
  await panel.getByLabel('Initial state').selectOption('Backlog')
  await panel.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(page.getByText('Task settings saved.').first()).toBeVisible()

  await page.reload()
  const selected = (label: string) => panel.getByLabel(label).locator('option:checked')
  await expect(panel.getByRole('switch', { name: 'Create automatically' })).toBeChecked()
  await expect(selected('From severity')).toHaveText('Critical')
  await expect(panel.getByLabel('At most per day')).toHaveValue('9')
  await expect(selected('Cluster')).toHaveText('No tasks')
  await expect(selected('Uptime Kuma')).toHaveText('monitoring (default)')
  await expect(selected('Webshop')).toHaveText('webshop')
  await more.click()
  await expect(selected('Default project')).toHaveText('monitoring')
  await expect(selected('Initial state')).toHaveText('Backlog')
})

test.describe('a refused save', () => {
  test.use({ allowStatuses: [401, 400] })
  test('keeps the input', async ({ page, request }) => {
    await request.post(`${apiOrigin}/__mock/integrations`)
    await page.route('**/windkraft-automation', (route) =>
      route.request().method() === 'PUT'
        ? route.fulfill({
            status: 400,
            contentType: 'application/problem+json',
            json: { title: 'invalid', status: 400, code: 'invalid_request' },
          })
        : route.fallback(),
    )
    await page.goto(serverPanel)
    const panel = page.getByRole('dialog')
    await panel.getByLabel('At most per day').fill('9')
    await panel.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(page.getByText(/The API refused the input/).first()).toBeVisible()
    await expect(panel.getByLabel('At most per day')).toHaveValue('9')
  })
})

test('shows the notice when the tasks are turned on', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/integrations`)
  await page.goto(serverPanel)
  const panel = page.getByRole('dialog')
  const notice = panel.getByText(/New can start an agent immediately/)
  const on = panel.getByRole('switch', { name: 'Create automatically' })
  await expect(on).toBeChecked()
  await expect(notice).toBeHidden()
  await on.click()
  await expect(notice).toBeHidden()
  await on.click()
  await expect(notice).toBeVisible()
})

test('a removed project blocks its source until someone chooses', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/integrations`)
  await page.goto(serverPanel)
  const panel = page.getByRole('dialog')
  const save = panel.getByRole('button', { name: 'Save', exact: true })
  await panel.getByLabel('Cluster').selectOption('monitoring')
  await save.click()
  await expect(page.getByText('Task settings saved.').first()).toBeVisible()
  await panel.getByRole('button', { name: 'Projects', exact: true }).click()
  await panel.getByRole('button', { name: 'Remove monitoring' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Remove project' }).click()

  const cluster = panel.getByLabel('Cluster')
  await expect(cluster).toHaveValue('blocked')
  await expect(save).toBeDisabled()
  await expect(panel.getByText('Choose again for each blocked source to save.')).toBeVisible()
  await cluster.selectOption('No tasks')
  await expect(cluster.getByRole('option', { name: 'Blocked until reassigned' })).toHaveCount(0)
  await save.click()
  await expect(panel.getByRole('alert')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.getByText('Automatic on')).toBeVisible()
})

test('a blocked source does not stop turning the tasks off', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/integrations`)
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
  await page.goto('/en-US/integrations')
  await expect(page.getByText('Source without a project')).toBeVisible()
  await page.getByRole('button', { name: 'Windkraft', exact: true }).click()
  const panel = page.getByRole('dialog')
  await expect(panel.getByRole('button', { name: 'Save', exact: true })).toBeDisabled()
  await panel.getByRole('switch', { name: 'Create automatically' }).click()
  await panel.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(page.getByText('Task settings saved.').first()).toBeVisible()
  expect(saved).toEqual({
    enabled: false,
    default_target_id: 'c',
    state: 'new',
    daily_limit: 5,
    minimum_severity: 'info',
    overrides: [blocked],
    excluded_source_ids: [],
  })
})

test.describe('when the settings cannot be read', () => {
  test.use({ allowStatuses: [401, 503] })
  test('says so and tries again', async ({ page, request }) => {
    await request.post(`${apiOrigin}/__mock/integrations`)
    let broken = true
    await page.route('**/windkraft-automation', (route) =>
      broken
        ? route.fulfill({
            status: 503,
            contentType: 'application/problem+json',
            json: { title: 'unavailable', status: 503, code: 'unavailable' },
          })
        : route.fallback(),
    )
    await page.goto('/en-US/integrations')
    await expect(page.getByText('Status unknown')).toBeVisible()
    await page.getByRole('button', { name: 'Windkraft', exact: true }).click()
    const panel = page.getByRole('dialog')
    await expect(panel.getByRole('alert')).toContainText('Could not load automatic task settings.')
    await expect(panel.getByRole('button', { name: 'Disconnect' })).toBeVisible()
    await expectAccessible(page)
    broken = false
    await panel.getByRole('button', { name: 'Try again' }).click()
    await expect(panel.getByRole('switch', { name: 'Create automatically' })).toBeChecked()
  })
})

test.describe('when the sources cannot be read', () => {
  test.use({ allowStatuses: [401, 503] })
  test('says so, tries again and still turns the tasks off', async ({ page, request }) => {
    await request.post(`${apiOrigin}/__mock/integrations`)
    await page.route('**/windkraft-automation', async (route) => {
      if (route.request().method() !== 'GET') return route.fallback()
      const response = await route.fetch()
      const json = await response.json()
      json.overrides[0].blocked = true
      await route.fulfill({ response, json })
    })
    let answer = () => {}
    const held = new Promise<void>((resolve) => (answer = resolve))
    let broken = true
    await page.route('**/sources?*', async (route) => {
      if (!broken) return route.fallback()
      await held
      await route.fulfill({
        status: 503,
        contentType: 'application/problem+json',
        json: { title: 'unavailable', status: 503, code: 'unavailable' },
      })
    })
    await page.goto(serverPanel)
    const panel = page.getByRole('dialog')
    const save = panel.getByRole('button', { name: 'Save', exact: true })
    const on = panel.getByRole('switch', { name: 'Create automatically' })
    await expect(on).toBeChecked()
    await expect(panel.getByRole('status').filter({ hasText: 'Loading' })).toBeVisible()
    answer()
    const message = panel.getByRole('alert').filter({ hasText: 'Could not load the sources.' })
    await expect(message).toBeVisible()
    await expect(panel.getByRole('status').filter({ hasText: 'Loading' })).toHaveCount(0)
    await expectAccessible(page)

    await expect(save).toBeDisabled()
    await on.click()
    await expect(save).toBeEnabled()
    await on.click()

    broken = false
    await message.getByRole('button', { name: 'Try again' }).click()
    await expect(panel.getByLabel('Cluster')).toHaveValue('blocked')
    await expect(message).toHaveCount(0)
    await panel.getByLabel('Cluster').selectOption('No tasks')
    await expect(save).toBeEnabled()
  })
})

test('members see the projects and never ask for the settings', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/integrations`)
  const requests = await asMember(page)
  await page.goto('/en-US/integrations')
  await expect(page.getByText('3 projects', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Windkraft', exact: true }).click()
  const panel = page.getByRole('dialog')
  await expect(panel).toContainText('Owners and admins manage the automatic tasks.')
  await panel.getByRole('button', { name: 'Projects', exact: true }).click()
  await expect(panel.getByRole('listitem')).toHaveCount(3)
  await expect(panel.getByRole('button', { name: 'Disconnect' })).toBeVisible()
  await expect(panel.getByRole('switch')).toHaveCount(0)
  await expectAccessible(page)
  expect(requests.settings).toBe(0)
})

test('links the guide without a GitHub App', async ({ page, request }) => {
  const guide = 'https://docs.alert-board.dev/de-DE/guides/create-github-issues'
  await page.route('**/targets*', async (route) => {
    const response = await route.fetch()
    const { items } = await response.json()
    await route.fulfill({ response, json: { items } })
  })
  await page.goto('/de-DE/integrations')
  await expect(page.getByText('GitHub-App fehlt')).toBeVisible()
  await page.getByRole('button', { name: 'GitHub', exact: true }).click()
  const panel = page.getByRole('dialog', { name: 'GitHub' })
  await expect(panel.getByRole('link', { name: 'Anleitung lesen' })).toHaveAttribute('href', guide)
  await expect(panel.getByRole('textbox')).toHaveCount(0)
  await expect(panel.getByRole('button', { name: 'Entfernen example/shop' })).toBeVisible()

  await request.post(`${apiOrigin}/__mock/no-app`)
  await page.goto('/de-DE/integrations')
  await expect(page.getByText('Auf diesem Server ist keine GitHub-App eingerichtet.')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Anleitung lesen' })).toHaveAttribute('href', guide)
})

test('opens the panel from its address and returns the focus', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/integrations`)
  const tile = page.getByRole('button', { name: 'Windkraft', exact: true })
  await page.goto('/en-US/integrations?panel=elsewhere')
  await expect(tile).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0)

  await page.goto(serverPanel)
  await expect(page.getByRole('dialog')).toContainText('windkraft.example.com')
  await page.keyboard.press('Escape')
  await expect(page).toHaveURL(/\/integrations$/)
  await expect(tile).toBeFocused()

  await page.keyboard.press('Enter')
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(tile).toBeFocused()
})

test('the page and its panels fit on a phone', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/integrations`)
  await page.setViewportSize({ width: 360, height: 800 })
  for (const [address, text] of [
    ['/en-US/integrations', 'Connect server'],
    [serverPanel, 'More settings'],
    ['/en-US/integrations?panel=github', 'Continue at GitHub'],
  ] as const) {
    await page.goto(address)
    await expect(page.getByRole(address.includes('panel') ? 'dialog' : 'main')).toContainText(text)
    await expectNoSidewaysScroll(page)
    if (address.includes('panel')) {
      const wide = await page.getByRole('dialog').evaluate((panel) => panel.scrollWidth - panel.clientWidth)
      expect(wide).toBe(0)
    }
    await expectAccessible(page)
  }
})

for (const [query, role, text] of [
  ['added=1', 'status', 'The repository is added.'],
  ['error=denied', 'alert', 'You did not confirm at GitHub'],
] as const) {
  test('shows the answer of GitHub once: ' + query, async ({ page }) => {
    const message = page.getByRole(role).filter({ hasText: text })
    await page.goto(`/en-US/integrations?keep=yes&${query}#top`)
    await expect(message).toBeVisible()
    await expect(page).toHaveURL(/\/integrations\?keep=yes#top$/)
    await page.getByRole('button', { name: 'GitHub', exact: true }).click()
    await expect(page.getByRole('dialog')).toBeVisible()
    await expect(message).toHaveCount(0)
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/\/integrations\?keep=yes(#top)?$/)
    await expect(message).toHaveCount(0)
    await page.goBack()
    await page.reload()
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
    await expect(message).toHaveCount(0)
  })
  test('keeps the panel of the address with ' + query, async ({ page }) => {
    await page.goto(`/en-US/integrations?panel=github&${query}`)
    await expect(page).toHaveURL(/\/integrations\?panel=github$/)
    await expect(page.getByRole('dialog', { name: 'GitHub' })).toBeVisible()
    await expect(page.getByText(text)).toBeVisible()
  })
}

test.describe('unsaved settings', () => {
  test.use({ allowStatuses: [401, 503] })

  const exits = {
    Escape: (page: Page) => page.keyboard.press('Escape'),
    'the close button': (page: Page) =>
      page.getByRole('dialog').getByRole('button', { name: 'Close' }).click(),
    'the backdrop': (page: Page) => page.mouse.click(20, 400),
    Back: (page: Page) => page.goBack(),
  }
  for (const [name, exit] of Object.entries(exits)) {
    test('ask before they are lost by ' + name, async ({ page, request }) => {
      await request.post(`${apiOrigin}/__mock/integrations`)
      await page.goto('/en-US/heartbeats')
      await page.getByRole('link', { name: 'Integrations' }).click()
      await page.getByRole('button', { name: 'Windkraft', exact: true }).click()
      const panel = page.getByRole('dialog')
      const question = page.getByRole('alertdialog', { name: 'Discard the changes?' })
      const limit = panel.getByLabel('At most per day')
      await expect(limit).toHaveValue('5')
      const address = page.url()
      await limit.fill('9')

      await exit(page)
      await expect(question).toContainText('not saved yet and will be lost')
      await question.getByRole('button', { name: 'Cancel' }).click()
      await expect(question).toHaveCount(0)
      await expect(page).toHaveURL(address)
      await expect(limit).toHaveValue('9')
      // The focus is back where it was: in the field, or on the button that was pressed.
      await expect(
        name === 'the close button' ? panel.getByRole('button', { name: 'Close' }) : limit,
      ).toBeFocused()

      await exit(page)
      await question.getByRole('button', { name: 'Discard changes' }).click()
      await expect(panel).toHaveCount(0)
      await expect(page).toHaveURL(/\/integrations$/)
      const tile = page.getByRole('button', { name: 'Windkraft', exact: true })
      await expect(tile).toBeFocused()

      await tile.click()
      await expect(panel.getByRole('heading', { name: 'Windkraft', exact: true })).toBeFocused()
      await expect(limit).toHaveValue('5')
      await exit(page)
      await expect(panel).toHaveCount(0)
      await expect(question).toHaveCount(0)
      // One step was taken, not two.
      await page.goBack()
      await expect(page).toHaveURL(name === 'Back' ? /\/heartbeats$/ : /\/integrations$/)
    })
  }

  test('ask once when Back is pressed again, and leave the page after that', async ({ page, request }) => {
    await request.post(`${apiOrigin}/__mock/integrations`)
    await page.goto('/en-US/heartbeats')
    await page.getByRole('link', { name: 'Integrations' }).click()
    await page.getByRole('button', { name: 'Windkraft', exact: true }).click()
    const limit = page.getByLabel('At most per day')
    await limit.fill('9')
    const address = page.url()
    await page.evaluate(() => history.go(-2))
    const question = page.getByRole('alertdialog')
    await expect(question).toBeVisible()
    await expect(page).toHaveURL(address)
    await page.evaluate(() => history.go(-2))
    await expect(page).toHaveURL(address)
    await question.getByRole('button', { name: 'Discard changes' }).click()
    await expect(page).toHaveURL(/\/heartbeats$/)
    await expect(question).toHaveCount(0)
  })

  test('stay after a failed save and close without a question after a good one', async ({
    page,
    request,
  }) => {
    await request.post(`${apiOrigin}/__mock/integrations`)
    let broken = true
    await page.route('**/windkraft-automation', (route) =>
      broken && route.request().method() === 'PUT'
        ? route.fulfill({
            status: 503,
            contentType: 'application/problem+json',
            json: { title: 'unavailable', status: 503, code: 'unavailable' },
          })
        : route.fallback(),
    )
    await page.goto(serverPanel)
    const panel = page.getByRole('dialog')
    const question = page.getByRole('alertdialog')
    const limit = panel.getByLabel('At most per day')
    const save = panel.getByRole('button', { name: 'Save', exact: true })
    await limit.fill('9')
    await save.click()
    await expect(page.getByText(/The server cannot do this right now/).first()).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(question).toBeVisible()
    await question.getByRole('button', { name: 'Cancel' }).click()
    await expect(limit).toHaveValue('9')

    broken = false
    await save.click()
    await expect(page.getByText('Task settings saved.').first()).toBeVisible()
    await panel.getByRole('button', { name: 'Close' }).click()
    await expect(panel).toHaveCount(0)
    await expect(question).toHaveCount(0)
    await page.goto(serverPanel)
    await expect(limit).toHaveValue('9')
  })
  for (const asked of [false, true]) {
    test(`do not hold the page when the server is gone${asked ? ' while the question is open' : ''}`, async ({
      page,
      request,
    }) => {
      await request.post(`${apiOrigin}/__mock/integrations`)
      await page.clock.install()
      await page.goto(serverPanel)
      const panel = page.getByRole('dialog')
      const question = page.getByRole('alertdialog')
      await panel.getByLabel('At most per day').fill('9')
      if (asked) {
        await page.keyboard.press('Escape')
        await expect(question).toBeVisible()
      }

      // Someone else disconnects the server. The list is read again when the person returns to the tab.
      await request.post(`${apiOrigin}/__mock/no-targets`)
      await page.clock.fastForward(11_000)
      await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
      await expect(panel).toHaveCount(0)
      await expect(question).toHaveCount(0)
      await expect(page.getByRole('heading', { level: 1 })).toBeFocused()

      await page.getByRole('link', { name: 'Heartbeats' }).click()
      await expect(page).toHaveURL(/\/heartbeats$/)
      await expect(question).toHaveCount(0)
    })
  }
})

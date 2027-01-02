// SPDX-License-Identifier: Elastic-2.0

import { id, orgId, seed, type State } from './data.ts'
import { apiOrigin, expect, expectAccessible, expectNoSidewaysScroll, signIn, test } from './fixtures.ts'

const longName = 'W'.repeat(80)

async function phoneWithLongSource(page: import('@playwright/test').Page) {
  await page.setViewportSize({ width: 360, height: 800 })
  await page.route(
    (url) =>
      ['sources', 'alerts'].some((resource) => url.pathname === `/v1/organizations/${orgId}/${resource}`),
    async (route) => {
      const response = await route.fetch()
      const json: { items: State['sources'] | State['alerts'] } = await response.json()
      for (const item of json.items) {
        const source = 'source' in item ? item.source : item
        if (source.id === id(10)) source.name = longName
      }
      await route.fulfill({ response, json })
    },
  )
}

async function expectVersion(page: import('@playwright/test').Page, german = false) {
  const row = page.getByRole('navigation', { name: german ? 'Rechtliches' : 'Legal' })
  const version = process.env.VERSION?.trim()
  if (!version || version === 'dev') {
    await expect(row.getByText('dev', { exact: true })).toBeVisible()
    await expect(
      row.getByText(german ? 'Entwicklungsversion' : 'Development build', { exact: true }),
    ).toBeAttached()
    await expect(row.locator('a[href*="/releases/tag/"]')).toHaveCount(0)
    return
  }
  const name = german ? `Versionshinweise für Version ${version}` : `Release notes for version ${version}`
  const link = row.getByRole('link', { name, exact: true })
  await expect(link.getByText(`v${version}`, { exact: true })).toBeVisible()
  await expect(link).toHaveAttribute(
    'href',
    `https://github.com/ostendorf-cloud/alert-board/releases/tag/v${version}`,
  )
}

test.describe('without a session', () => {
  test.use({ allowStatuses: [401, 403] })

  test('the version stays when both legal addresses are absent', async ({ page }) => {
    await page.route('**/config.json', (route) => route.fulfill({ json: { api_url: apiOrigin } }))
    await page.goto('/de-DE/sign-in')
    await expectVersion(page, true)
    await expect(page.getByRole('link', { name: /Impressum|Datenschutz/ })).toHaveCount(0)
  })

  test('every page leads to the sign-in, and the sign-in to the board', async ({ page }) => {
    await page.goto('/en-US/sources')
    await expect(page).toHaveURL(/\/en-US\/sign-in$/)
    await expect(page.getByText('Alert Board', { exact: true })).toBeVisible()
    await expect(page).toHaveTitle(/Alert Board$/)
    await expect(page.getByRole('link', { name: 'Imprint' })).toBeVisible()
    await expectVersion(page)
    await expectAccessible(page)
    await page.getByRole('button', { name: 'Sign in with Example Login' }).click()
    await expect(page.getByRole('heading', { level: 1, name: 'Board' })).toBeVisible()
    await expectVersion(page)
  })

  test('a refused sign-in says why, in German', async ({ page, request }) => {
    await request.post(`${apiOrigin}/__mock/accounts-refuse`)
    await page.goto('/de-DE/sign-in')
    await page.getByRole('button', { name: 'Anmelden mit Example Login' }).click()
    await expect(page).toHaveTitle(/Alert Board$/)
    await expect(page.getByText('Alert Board', { exact: true })).toBeVisible()
    await expect(page.getByText('Deine Adresse ist hier nicht erlaubt')).toBeVisible()
    await expectAccessible(page)
  })
})

test.describe('board', () => {
  test.beforeEach(async ({ context }) => {
    await signIn(context)
  })

  test('shows one group without sorting with the critical ones first', async ({ page }) => {
    await page.goto('/en-US')
    await expect(page).toHaveTitle(/Alert Board$/)
    await expect(page.getByRole('complementary')).toContainText('Alert Board')
    const groups = page.getByRole('main').getByRole('heading', { level: 2 })
    await expect(groups).toHaveText([/Alerts.*5/])
    const rows = page.getByRole('region', { name: /Alerts/ }).getByRole('listitem')
    await expect(rows).toHaveCount(5)
    await expect(rows.first()).toContainText('Critical')
    await expect(rows.last()).toContainText('Info')
    await page.getByRole('searchbox').fill('diskfillingup')
    await expect(rows).toHaveCount(1)
    await rows.getByRole('link').click()
    await expect(page.getByRole('dialog')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.getByRole('searchbox')).toHaveValue('diskfillingup')
    await expectAccessible(page)
  })

  test('keeps the filters in the address', async ({ page }) => {
    await page.goto('/en-US')
    await page.getByLabel('Severity').selectOption('warning')
    await expect(page).toHaveURL(/severity=warning/)
    await expect(page.getByRole('link', { name: /85 percent full/ })).toBeVisible()
    await expect(page.getByRole('link', { name: /requests fail/ })).toHaveCount(0)

    await page.reload()
    await expect(page.getByLabel('Severity')).toHaveValue('warning')

    await page.getByLabel('State').selectOption('resolved')
    await expect(page.getByText('No alerts match the filters')).toBeVisible()
    await page.getByRole('button', { name: 'Clear filters' }).click()
    await expect(page.getByRole('link', { name: /requests fail/ })).toBeVisible()
  })

  test('returns to the same board filters after opening an alert', async ({ page }) => {
    await page.goto(`/en-US?severity=warning&source=${id(10)}`)
    const alert = page.getByRole('link', { name: /85 percent full/ })
    await alert.focus()
    await page.keyboard.press('Enter')
    await expect(page.getByRole('heading', { level: 1, name: /85 percent full/ })).toBeVisible()

    await page.reload()
    const back = page.getByRole('button', { name: 'Back to the board' })
    await back.focus()
    await page.keyboard.press('Enter')

    await expect(page.getByLabel('Severity')).toHaveValue('warning')
    await expect(page.getByLabel('Source')).toHaveValue(id(10))
    await expect(alert).toBeVisible()
    await expect(page.getByRole('link', { name: /requests fail/ })).toHaveCount(0)
  })

  test('adds an alert without a reload', async ({ page, request }) => {
    await page.goto('/en-US')
    await expect(page.getByRole('link', { name: /requests fail/ })).toBeVisible()
    await request.post(`${apiOrigin}/__mock/alert`)
    await expect(page.getByRole('link', { name: /expires in 5 days/ })).toBeVisible()
  })

  test('says when each source last delivered while nothing is open', async ({ page, request }) => {
    await phoneWithLongSource(page)
    await page.goto('/en-US')
    await request.post(`${apiOrigin}/__mock/quiet`)
    await page.reload()
    await expect(page.getByText('No open alerts')).toBeVisible()
    await expect(page.getByRole('listitem').filter({ hasText: 'Websites' })).toContainText(
      /Last delivery\s+18 minutes ago/,
    )
    await expect(page.getByRole('listitem').filter({ hasText: longName })).toContainText('Last delivery')
    await expectNoSidewaysScroll(page)
    await expectAccessible(page)
  })

  test('offers to create a source when there is none', async ({ page, request }) => {
    await page.goto('/en-US')
    await request.post(`${apiOrigin}/__mock/empty`)
    await page.reload()
    await expect(page.getByText('No sources yet')).toBeVisible()
    await page.getByRole('link', { name: 'Create source' }).click()
    await expect(page.getByRole('dialog', { name: 'Create a source' })).toBeVisible()
  })

  test('opens an alert with its history and resolves it', async ({ page }) => {
    await page.goto('/en-US')
    await page.getByRole('link', { name: /requests fail/ }).click()
    await expect(page.getByRole('heading', { level: 1, name: /requests fail/ })).toBeVisible()
    await page.getByText('History', { exact: true }).click()
    await expect(page.getByText('Resolved by the source')).toBeVisible()
    await expect(page.getByRole('link', { name: /Open at the source/ })).toHaveAttribute('rel', /noopener/)
    await expectAccessible(page)
    await page.getByRole('button', { name: 'Resolve' }).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toContainText('The source is not told')
    await dialog.getByRole('button', { name: 'Resolve' }).click()
    await expect(page.getByText('Resolved by hand', { exact: true })).toBeVisible()
    await expect(page.getByRole('dialog')).toContainText(/Critical · Resolved · (now|\d+ seconds? ago)/)
    await expect(page.getByRole('button', { name: 'Resolve' })).toHaveCount(0)
  })

  test('acknowledges an alert and removes the mark again', async ({ page }) => {
    await page.goto('/en-US')
    await page.getByRole('link', { name: /requests fail/ }).click()
    await page.getByRole('button', { name: 'Acknowledge', exact: true }).click()
    await expect(page.getByRole('button', { name: 'Remove acknowledgment' })).toBeVisible()
    await expect(page.getByRole('term').filter({ hasText: 'Acknowledged' })).toBeVisible()
    await page.getByRole('button', { name: 'Back to the board' }).click()
    const row = page.getByRole('main').getByRole('listitem').filter({ hasText: 'requests fail' })
    await expect(row).toContainText('Acknowledged')
    await page.getByRole('link', { name: /requests fail/ }).click()
    await page.getByRole('button', { name: 'Remove acknowledgment' }).click()
    await expect(page.getByRole('button', { name: 'Acknowledge', exact: true })).toBeVisible()
    await expect(page.getByRole('term').filter({ hasText: 'Acknowledged' })).toHaveCount(0)
  })

  test('silences an alert for a duration and for an own time, and ends it', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 })
    await page.goto('/en-US')
    await page.getByRole('link', { name: /requests fail/ }).click()
    await page.getByRole('button', { name: 'Silence', exact: true }).click()
    const dialog = page.getByRole('dialog', { name: /Silence/ })
    await expect(dialog).toBeVisible()
    await expectAccessible(page)
    await dialog.getByLabel('Duration').selectOption('4h')
    await dialog.getByRole('button', { name: 'Silence' }).click()
    await expect(dialog).toHaveCount(0)
    await expect(page.getByRole('term').filter({ hasText: 'Silenced until' })).toBeVisible()
    await expectNoSidewaysScroll(page)

    await page.getByRole('button', { name: 'Change silence' }).click()
    await dialog.getByLabel('Duration').selectOption('custom')
    const own = dialog.getByLabel('Silenced until')
    await own.fill('2020-01-01T10:00')
    await dialog.getByRole('button', { name: 'Silence' }).click()
    await expect(dialog.getByText('Choose a time in the future.')).toBeVisible()
    // Two days from now, as the field takes it.
    await own.fill(new Date(Date.now() + 2 * 86_400_000).toISOString().slice(0, 16))
    await dialog.getByRole('button', { name: 'Silence' }).click()
    await expect(dialog).toHaveCount(0)

    await page.getByRole('button', { name: 'Back to the board' }).click()
    const row = page.getByRole('main').getByRole('listitem').filter({ hasText: 'requests fail' })
    await expect(row).toContainText('Silenced until')
    await expectNoSidewaysScroll(page)
    await page.getByRole('link', { name: /requests fail/ }).click()
    await page.getByRole('button', { name: 'End silence' }).click()
    await expect(page.getByRole('button', { name: 'Silence', exact: true })).toBeVisible()
    await expect(page.getByRole('term').filter({ hasText: 'Silenced until' })).toHaveCount(0)
  })

  test('marks an alert that needs a person and shows each judgment', async ({ page }) => {
    await page.goto(`/en-US?source=${id(10)}`)
    await page.route('**/alerts?*', async (route) => {
      const response = await route.fetch()
      const json = await response.json()
      const first = json.items.find((item: { id: string }) => item.id === id(101))
      first.grouping = {
        external: true,
        disputed: false,
        needs_person: true,
        relevant: true,
        related_alert_ids: [],
      }
      await route.fulfill({ json })
    })
    await page.reload()
    const rows = page.getByRole('main').getByRole('listitem')
    await expect(page.getByRole('region', { name: /Needs a person/ })).toContainText('requests fail')
    await expect(rows.filter({ hasText: '85 percent full' })).not.toContainText('Needs a person')

    await page.getByRole('link', { name: /requests fail/ }).click()
    const judgments = page.getByRole('region', { name: 'Judgments' })
    const builtin = judgments.getByRole('listitem').filter({ hasText: 'Model claude-haiku-5-5' })
    await expect(builtin).toContainText('Needs a person')
    await expect(builtin).toContainText('Customers get errors from the API right now.')
    await expect(builtin).not.toContainText('has changed since')
    await judgments.getByText(/Other judgments/).click()
    const external = judgments
      .getByRole('listitem')
      .filter({ hasText: 'External model with the token Model' })
    await expect(external).toContainText('The alert has changed since this judgment.')
    // A reason is plain text, whatever a model wrote into it.
    await expect(external).toContainText('<b>A restart</b> often helped before.')
    await expectAccessible(page)
    await judgments.getByRole('link', { name: /85 percent full/ }).click()
    await expect(page.getByRole('heading', { level: 1, name: /85 percent full/ })).toBeVisible()
    await expect(page.getByRole('region', { name: 'Judgments' })).toHaveCount(0)
    await page.getByRole('button', { name: 'Back to the board' }).click()
    await expect(page.getByLabel('Source')).toHaveValue(id(10))
  })

  test('shows the judgments of two tokens with the same name', async ({ page, request }) => {
    await page.goto('/en-US')
    await request.post(`${apiOrigin}/__mock/namesake`)
    await page.getByRole('link', { name: /requests fail/ }).click()
    await page.getByText(/Other judgments/).click()
    const entries = page.getByRole('region', { name: 'Judgments' }).getByRole('heading', { level: 3 })
    const names = [
      'Model claude-haiku-5-5',
      'External model with the token Model',
      'External model with the token Model',
      'External model with the token Other',
    ]
    await expect(entries).toHaveText(names)
    // A live update that moves entries leaves stale ones behind when two of them share a key.
    await request.post(`${apiOrigin}/__mock/reorder`)
    await expect(entries).toHaveText(names.toReversed())
  })

  test('closes the mobile sidebar after keyboard navigation', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    await page.goto('/en-US')
    const toggle = page.getByRole('button', { name: 'Toggle the sidebar' })
    await toggle.focus()
    await page.keyboard.press('Enter')
    const sidebar = page.getByRole('dialog', { name: 'Sidebar' })
    const sources = sidebar.getByRole('link', { name: 'Sources' })
    await sources.focus()
    await page.keyboard.press('Enter')

    await expect(sidebar).toBeHidden()
    await expect(page.getByRole('heading', { level: 1, name: 'Sources' })).toBeVisible()
  })

  test('closes the mobile sidebar when Board clears the filters', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    await page.goto('/en-US/sources')
    const toggle = page.getByRole('button', { name: 'Toggle the sidebar' })
    const sidebar = page.getByRole('dialog', { name: 'Sidebar' })
    const board = sidebar.getByRole('link', { name: 'Board' })

    await toggle.press('Enter')
    await board.press('Enter')
    await expect(sidebar).toBeHidden()

    const severity = page.getByLabel('Severity')
    await severity.selectOption('warning')
    await expect(page).toHaveURL(/severity=warning/)
    await expect(page.getByRole('link', { name: /requests fail/ })).toHaveCount(0)

    await toggle.press('Enter')
    await board.press('Enter')
    await expect(page).toHaveURL(/\/en-US\/?$/)
    await expect(sidebar).toBeHidden()
    await expect(severity).toHaveValue('')
    await expect(page.getByRole('link', { name: /requests fail/ })).toBeVisible()
  })

  test('fits a phone', async ({ page }) => {
    await phoneWithLongSource(page)
    await page.goto('/en-US')
    await expect(page.getByRole('link', { name: /requests fail/ })).toBeVisible()
    await expect(
      page
        .getByRole('listitem')
        .filter({ hasText: 'requests fail' })
        .getByText(longName + ' ·'),
    ).toBeVisible()
    await expectNoSidewaysScroll(page)
    await page.getByRole('button', { name: 'Toggle the sidebar' }).click()
    await expect(page.getByRole('link', { name: 'Heartbeats' })).toBeVisible()
  })
})

test('the board centers beside navigation and alert metadata stacks on phones', async ({ context, page }) => {
  await signIn(context)
  await page.setViewportSize({ width: 1920, height: 1000 })
  await page.goto('/en-US')
  const alert = page.getByRole('link', { name: /requests fail/ })
  await expect(alert).toBeVisible()
  const header = page.getByRole('heading', { name: 'Board', level: 1 }).locator('xpath=ancestor::header')
  const inset = (await page.getByRole('main').boundingBox())!
  const frame = (await header.boundingBox())!
  expect(frame.width).toBe(1280)
  expect(frame.x + frame.width / 2).toBeCloseTo(inset.x + inset.width / 2, 0)
  await alert.click()
  const panel = page.getByRole('dialog')
  await expect(panel).toBeVisible()
  await expect(panel.getByText('Last seen', { exact: true })).toBeVisible()
  await page.setViewportSize({ width: 360, height: 800 })
  await expectNoSidewaysScroll(page)
  await page.evaluate(() => {
    document.documentElement.style.fontSize = '200%'
  })
  await expectNoSidewaysScroll(page)
  await panel.getByRole('button', { name: 'Back to the board' }).click()
  await expect(alert).toBeVisible()
})

test('filters a cause before acknowledging and retries only a failed member', async ({ context, page }) => {
  await signIn(context)
  await page.route(
    (url) => url.pathname.endsWith('/alerts'),
    async (route) => {
      const response = await route.fetch()
      const json: { items: State['alerts'] } = await response.json()
      for (const alert of json.items)
        alert.grouping = {
          external: true,
          disputed: false,
          needs_person: true,
          relevant: true,
          related_alert_ids: alert.id === id(101) ? [id(102), id(104)] : [],
        }
      await route.fulfill({ response, json })
    },
  )
  const sent: string[] = []
  await page.route('**/acknowledgment', async (route) => {
    const member = route.request().url().split('/').at(-2)!
    sent.push(member)
    if (member === id(102) && sent.filter((value) => value === member).length === 1)
      await route.fulfill({ status: 200, body: 'invalid response' })
    else await route.continue()
  })
  await page.goto('/en-US/alerts/' + id(101) + '?source=' + id(10))
  const panel = page.getByRole('dialog')
  await panel.getByRole('button', { name: 'Acknowledge (2)' }).click()
  await panel
    .getByRole('button', { name: /\(1\)/ })
    .filter({ hasText: /Retry|Try again/ })
    .click()
  await expect.poll(() => sent).toHaveLength(3)
  expect(sent.sort()).toEqual([id(101), id(102), id(102)])
  await page.keyboard.press('Escape')
  await expect(page.getByLabel('Source')).toHaveValue(id(10))
})

test('a revision change cancels a pending resolution', async ({ context, page }) => {
  await signIn(context)
  let changed = false
  let writes = 0
  await page.route(
    (url) => url.pathname.endsWith('/alerts'),
    async (route) => {
      const response = await route.fetch()
      const json: { items: State['alerts'] } = await response.json()
      if (changed) json.items[0]!.revision++
      await route.fulfill({ response, json })
    },
  )
  page.on('request', (request) => {
    if (request.url().endsWith('/resolve')) writes++
  })
  await page.goto('/en-US/alerts/' + id(101))
  await page.getByRole('button', { name: 'Resolve' }).click()
  changed = true
  await page.getByRole('alertdialog').getByRole('button', { name: 'Resolve' }).click()
  await expect(page.getByText(/The group changed/)).toBeVisible()
  expect(writes).toBe(0)
})

test('keeps urgent and waiting targets separate after disabling sorting', async ({ context, page }) => {
  await signIn(context)
  const items = seed(Date.now(), apiOrigin).alerts.slice(0, 2)
  for (const alert of items)
    alert.grouping = {
      external: false,
      disputed: false,
      needs_person: alert.id === id(101),
      relevant: true,
      related_alert_ids: alert.id === id(101) ? [id(102)] : [],
    }
  await page.route(
    (url) => url.pathname.endsWith('/alerts'),
    (route) => route.fulfill({ json: { items } }),
  )
  const sent: string[] = []
  await page.route('**/acknowledgment', async (route) => {
    sent.push(route.request().url().split('/').at(-2)!)
    await route.continue()
  })
  await page.goto('/en-US')
  await expect(page.getByRole('link', { name: /85 percent full/ })).toBeVisible()
  await page.getByRole('link', { name: /requests fail/ }).click()
  await page.getByRole('button', { name: 'Acknowledge', exact: true }).click()
  await expect(page.getByRole('button', { name: /Remove acknowledgment/ })).toBeVisible()
  expect(sent).toEqual([id(101)])
})

for (const state of ['resolved', 'stale'] as const) {
  test('changes and ends only the selected ' + state + ' silence', async ({ context, page }) => {
    await signIn(context)
    const alert = seed(Date.now(), apiOrigin).alerts[0]!
    alert.state = state
    alert.silenced_until = new Date(Date.now() + 60000).toISOString()
    await page.route('**/alerts/' + alert.id, (route) => route.fulfill({ json: alert }))
    const sent: string[] = []
    await page.route('**/silence', async (route) => {
      sent.push(route.request().method() + ' ' + route.request().url().split('/').at(-2))
      await route.continue()
    })
    await page.goto('/en-US/alerts/' + alert.id + '?state=' + state)
    await page.getByRole('button', { name: 'Change silence' }).click()
    await page
      .getByRole('dialog', { name: /Silence/ })
      .getByRole('button', { name: 'Silence' })
      .click()
    await page.getByRole('button', { name: 'End silence' }).click()
    await expect.poll(() => sent).toEqual(['POST ' + alert.id, 'DELETE ' + alert.id])
    await expect(page.getByRole('button', { name: /Resolve|Acknowledge/ })).toHaveCount(0)
  })
}

for (const close of ['Escape', 'Back']) {
  test(close + ' restores an irrelevant row after member navigation', async ({ page, context }) => {
    await signIn(context)
    const items = seed(Date.now(), apiOrigin).alerts.slice(1, 3)
    for (const alert of items)
      alert.grouping = {
        external: true,
        disputed: false,
        needs_person: false,
        relevant: false,
        related_alert_ids: alert.id === id(102) ? [id(103)] : [],
      }
    await page.route(
      (url) => url.pathname.endsWith('/alerts'),
      (route) => route.fulfill({ json: { items } }),
    )
    await page.goto('/en-US?source=' + id(10))
    await page.getByText('Irrelevant', { exact: false }).first().click()
    const link = page.getByRole('link', { name: /85 percent full/ })
    await link.click()
    await page
      .getByRole('dialog')
      .getByRole('link', { name: /node joined/ })
      .click()
    await expect(page.getByRole('heading', { name: /node joined/ })).toBeVisible()
    if (close === 'Back') {
      await page.goBack()
      await expect(page.getByRole('heading', { name: /85 percent full/ })).toBeVisible()
      await page.goBack()
    } else await page.keyboard.press('Escape')
    await expect(link).toBeFocused()
    await expect(link).toBeVisible()
    await expect(page.getByLabel('Source')).toHaveValue(id(10))
  })

  test(close + ' restores the loaded history past 1000 alerts', async ({ page, context }) => {
    await signIn(context)
    const alert = seed(Date.now(), apiOrigin).alerts[1]!
    alert.state = 'resolved'
    await page.route(
      (url) => url.pathname.endsWith('/alerts') && url.searchParams.get('state') === 'resolved',
      (route) => {
        const cursor = Number(new URL(route.request().url()).searchParams.get('cursor'))
        const items =
          cursor === 5
            ? [alert]
            : Array.from({ length: 200 }, (_, i) => ({
                ...alert,
                id: id(2000 + cursor * 200 + i),
                title: i < 5 ? 'Older disk incident' : 'Older incident',
                labels: {},
                started_at: '2025-01-01T00:00:00Z',
              }))
        return route.fulfill({ json: { items, next_cursor: cursor === 5 ? undefined : String(cursor + 1) } })
      },
    )
    await page.goto('/en-US?state=resolved&q=Disk')
    await page.getByRole('button', { name: 'Load more alerts' }).click()
    const link = page.getByRole('link', { name: /85 percent full/ })
    await link.click()
    await expect(page.getByRole('dialog')).toBeVisible()
    if (close === 'Back') await page.goBack()
    else await page.keyboard.press('Escape')
    await expect(link).toBeFocused()
    await expect(link).toBeInViewport()
    await expect(page.getByRole('searchbox')).toHaveValue('Disk')
  })
}

test('lines up the sources, marks the opened cause and focuses its heading', async ({ context, page }) => {
  await signIn(context)
  const items = seed(Date.now(), apiOrigin).alerts.slice(0, 3)
  items[2]!.source = { ...items[2]!.source, name: 'alertmanager.example.com' }
  for (const alert of items)
    alert.grouping = {
      external: true,
      disputed: false,
      needs_person: false,
      relevant: true,
      related_alert_ids: alert.id === id(101) ? [id(102)] : [],
    }
  await page.route(
    (url) => url.pathname.endsWith('/alerts'),
    (route) => route.fulfill({ json: { items } }),
  )
  let release = () => {}
  const held = new Promise<void>((resolve) => (release = resolve))
  await page.route('**/v1/**/alerts/' + id(102), async (route) => {
    await held
    await route.continue()
  })
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto('/en-US')
  const rows = page.getByRole('main').getByRole('listitem')
  await expect(rows).toHaveCount(2)
  await expect(page.locator('[aria-current=true]')).toHaveCount(0)
  const left = async (row: number) => (await rows.nth(row).locator('> span').nth(1).boundingBox())!.x
  expect(await left(0)).toBe(await left(1))

  // The second member of the cause opens, and its alert arrives after the panel.
  await page.goto('/en-US/alerts/' + id(102))
  const heading = page.getByRole('dialog').locator('h1')
  await expect(heading).toBeFocused()
  await expect(heading).toHaveText('Alert')
  release()
  await expect(heading).toHaveText(/85 percent full/)
  await expect(heading).toBeFocused()
  const marked = page.locator('main li:has([aria-current=true])')
  await expect(marked).toHaveCount(1)
  await expect(marked).toContainText('requests fail')
  const color = (row: import('@playwright/test').Locator) =>
    row.evaluate((element) => getComputedStyle(element).backgroundColor)
  expect(await color(marked)).not.toBe(await color(page.locator('main li:not(:has([aria-current]))')))

  await page
    .getByRole('dialog')
    .getByRole('link', { name: /requests fail/ })
    .last()
    .click()
  await expect(heading).toHaveText(/requests fail/)
  await expect(heading).toBeFocused()
})

test('says nothing about judgments when none will come', async ({ context, page }) => {
  await signIn(context)
  await page.goto('/en-US')
  const main = page.getByRole('main')
  await expect(main.getByText('Open alerts: 5', { exact: true })).toBeVisible()
  // The one judgment that is there stays.
  await expect(main.getByText('Customers get errors from the API right now.')).toBeVisible()
  await expect(main.getByText('No judgment yet.')).toHaveCount(0)
  // On a phone the source stays on a line of its own below the title.
  await page.setViewportSize({ width: 390, height: 800 })
  const row = main.getByRole('listitem').filter({ hasText: 'www.example.com' })
  const title = (await row.getByRole('link').boundingBox())!
  const source = (await row.getByText(/^Websites ·/).boundingBox())!
  expect(source.y).toBeGreaterThanOrEqual(title.y + title.height)
  await main.getByRole('link', { name: 'www.example.com' }).click()
  const panel = page.getByRole('dialog')
  await expect(panel.getByRole('button', { name: 'Acknowledge' })).toBeVisible()
  await expect(panel.getByText('No judgment yet.')).toHaveCount(0)
})

for (const mode of ['sorting', 'an external judgment'] as const) {
  test('shows pending judgments and a zero with ' + mode, async ({ context, page }) => {
    await signIn(context)
    if (mode === 'sorting')
      await page.route('**/model-settings', async (route) => {
        const response = await route.fetch()
        await route.fulfill({ response, json: { ...(await response.json()), enabled: true } })
      })
    else
      await page.route('**/alerts?*', async (route) => {
        const response = await route.fetch()
        const json = await response.json()
        json.items[0].grouping = {
          external: true,
          disputed: false,
          needs_person: false,
          relevant: true,
          related_alert_ids: [],
        }
        await route.fulfill({ response, json })
      })
    await page.goto('/en-US')
    const main = page.getByRole('main')
    await expect(main.getByText('Open alerts: 5 · Needs a person: 0')).toBeVisible()
    await expect(main.getByText('No judgment yet.')).toHaveCount(4)
    // The filter hides the judged alert and keeps the mode.
    await main.getByRole('searchbox').fill('www.example')
    await expect(main.getByText('Open alerts: 1 · Needs a person: 0')).toBeVisible()
    await expect(main.getByText('No judgment yet.')).toHaveCount(1)
  })
}

test('lists ended alerts by their end and says when they ended', async ({ context, page }) => {
  await signIn(context)
  const day = 86_400_000
  await page.route('**/alerts?*', async (route) => {
    const response = await route.fetch()
    const json = await response.json()
    if (new URL(route.request().url()).searchParams.get('state') !== 'resolved')
      return route.fulfill({ response, json })
    json.items = [
      ['critical', 360, 300],
      ['info', 200, 1],
      ['warning', 30, 20],
    ].map(([severity, started, ended]) => ({
      id: id(600 + Number(ended)),
      source: { kind: 'alertmanager', id: id(10), name: 'Cluster' },
      title: `Ended ${ended} days ago`,
      description: '',
      severity,
      state: 'resolved',
      labels: {},
      started_at: new Date(Date.now() - Number(started) * day).toISOString(),
      ended_at: new Date(Date.now() - Number(ended) * day - 1000).toISOString(),
      last_seen_at: new Date().toISOString(),
      revision: 1,
      judgments: [],
      tickets: [],
      episodes: [],
    }))
    await route.fulfill({ response, json })
  })
  await page.route('**/alerts/' + id(620), async (route) =>
    route.fulfill({
      json: {
        id: id(620),
        source: { kind: 'alertmanager', id: id(10), name: 'Cluster' },
        title: 'Ended 20 days ago',
        description: '',
        severity: 'warning',
        state: 'resolved',
        labels: {},
        started_at: new Date(Date.now() - 30 * day).toISOString(),
        ended_at: new Date(Date.now() - 20 * day - 1000).toISOString(),
        last_seen_at: new Date().toISOString(),
        revision: 1,
        judgments: [],
        tickets: [],
        episodes: [],
      },
    }),
  )
  await page.goto('/en-US?state=resolved')
  const rows = page.getByRole('main').getByRole('listitem')
  await expect(rows).toContainText(['Ended 1 days ago', 'Ended 20 days ago', 'Ended 300 days ago'])
  await rows.nth(1).getByRole('link').click()
  await expect(page.getByRole('dialog')).toContainText('Warning · Resolved · 20 days ago')
})

test('clearing the filters moves the focus to the heading', async ({ context, page }) => {
  await signIn(context)
  await page.goto('/en-US?q=nothing')
  await page.getByRole('button', { name: 'Clear filters' }).press('Enter')
  await expect(page.getByRole('main').getByRole('listitem')).toHaveCount(5)
  await expect(page.getByRole('heading', { level: 1, name: 'Board' })).toBeFocused()
})

// SPDX-License-Identifier: Elastic-2.0
import { expect, type Page } from '@playwright/test'
import { checkAccountPlacement } from '@ostendorf-cloud/ui/scripts/layout.mjs'
import { id, orgId } from './data.ts'

const longName = 'Production-EU-West-Monitoring-Cluster-Frankfurt-Primary-Platform-Operations-01'
export function layouts(locale: string) {
  const prefix = '/' + locale
  const loggedIn = [
    ['', 'More than 5 percent of requests fail'],
    ['/alerts/' + id(101), 'api.example.com answered'],
    ['/heartbeats', 'Nightly backup'],
    ['/integrations', 'github.com'],
    ['/sources', longName],
    ['/account', 'alex@example.com'],
    ['/settings?tab=organization', orgId],
    ['/settings?tab=channels', 'On call'],
    ['/settings?tab=tokens', 'Model'],
    ['/settings?tab=ai', 'Example Inference'],
  ] as const
  return [
    ...loggedIn.map(([path, text]) => ({ url: prefix + path, text, signedIn: true })),
    { url: prefix + '/sign-in', text: 'Example Login', signedIn: false },
    { url: '/account/confirm-email#' + 'a'.repeat(43), text: 'confirm-email', signedIn: false },
    { url: '/account/deletion#' + 'a'.repeat(43), text: 'reader@example.org', signedIn: false },
    { url: '/account/return', text: 'return', signedIn: false },
  ]
}
export type Layout = ReturnType<typeof layouts>[number]

export function checkTabs(visible: string[], urls: string[]) {
  const measured = urls.flatMap((url) => new URL(url, 'http://localhost').searchParams.getAll('tab'))
  expect([...visible].sort()).toEqual(measured.sort())
}

export async function layoutData(page: Page) {
  await page.route(
    (url) => url.pathname === '/v1/organizations/' + orgId + '/sources',
    async (route) => {
      const response = await route.fetch()
      const data = await response.json()
      data.items[0].name = longName
      await route.fulfill({ response, json: data })
    },
  )
  await page.route('**/model-settings', (route) =>
    route.fulfill({
      json: {
        edit: true,
        allow_own: true,
        enabled: false,
        own_saved: false,
        has_key: false,
        budget_limited: true,
        source: 'operator',
        shared_eligible: true,
        shared_name: 'Example Inference',
        shared_recipient: 'Example Compute',
        shared_country: 'DE',
        recipient: 'Example Compute',
        country: 'DE',
        selection: 'a'.repeat(64),
      },
    }),
  )
}

export async function readyLayout(page: Page, item: Layout, theme: 'light' | 'dark', locale: string) {
  if (item.text === 'return') {
    await expect(page).toHaveURL(/\/sign-in$/)
    if (!page.url().endsWith('/' + locale + '/sign-in'))
      await page.goto(new URL('/' + locale + '/sign-in', page.url()).href)
    await page.getByRole('button', { name: /Example Login/ }).click()
    await expect(
      page.getByRole('heading', { name: locale === 'de-DE' ? 'Anmeldung bestätigen' : 'Confirm sign-in' }),
    ).toBeVisible()
  }
  await expect(page).toHaveURL(new URL(item.url.split('#')[0]!, page.url()).href)
  const panel = item.url.includes('/alerts/')
  const main = page.getByRole(panel ? 'dialog' : 'main')
  if (item.text === 'confirm-email')
    await expect(
      main.getByRole('button', { name: /Confirm email address|E-Mail-Adresse bestätigen/ }),
    ).toBeVisible()
  else if (item.text !== 'return') await expect(main).toContainText(item.text)
  await expect(page.locator('html')).toHaveClass(theme === 'dark' ? /dark/ : /^((?!dark).)*$/)
  if (item.signedIn) {
    await expect(main.locator('h1')).toBeVisible()
    await checkAccountPlacement(page)
  }
  const tab = new URL(page.url()).searchParams.get('tab')
  if (tab) {
    const tabs = page.locator('[data-layout-settings-tabs]')
    await expect(tabs.locator('[aria-current=page]')).toHaveAttribute('href', item.url)
    checkTabs(
      await tabs
        .getByRole('link')
        .evaluateAll((links) =>
          links.map((a) => new URL((a as HTMLAnchorElement).href).searchParams.get('tab') ?? ''),
        ),
      layouts(locale).map((entry) => entry.url),
    )
  }
  await page.evaluate(async () => {
    await document.fonts.ready
  })
}

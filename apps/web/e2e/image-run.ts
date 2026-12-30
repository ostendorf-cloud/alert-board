// SPDX-License-Identifier: Elastic-2.0

import { chromium, expect, type Page } from '@playwright/test'

const baseURL = `http://localhost:${process.env.WEB_PORT}`
const browser = await chromium.launch()
const callback = '/account/return'
let redemptions = 0

async function open(locale: string) {
  const page = await browser.newPage({ baseURL, locale })
  page.on('request', (request) => {
    if (new URL(request.url()).pathname === '/v1/oidc/results') redemptions++
  })
  return page
}

async function directory(page: Page, path: string) {
  const response = await page.waitForResponse((r) => r.url() === baseURL + path)
  expect(response.status()).toBe(301)
  expect(new URL(response.headers().location!, baseURL).href).toBe(baseURL + path + '/')
}

async function signIn() {
  const page = await open('en-US')
  await page.goto('/de-DE/sign-in')
  const board = page.getByRole('heading', { name: 'Board', level: 1 })
  await Promise.all([
    directory(page, callback),
    page.getByRole('button', { name: 'Anmelden mit Local sign-in' }).click(),
  ])
  await expect(board).toBeVisible()
  await page.reload()
  await expect(board).toBeVisible()
  expect(new URL(page.url()).pathname).toMatch(/^\/de-DE\/?$/)
  expect(redemptions).toBe(1)
  await page.close()
}

async function arrival(path: string, suffix: string) {
  const page = await open('en-US')
  const email = path === '/account/confirm-email'
  let previews = 0
  let confirmations = 0
  page.on('request', (request) => {
    const route = new URL(request.url()).pathname
    if (route === '/v1/account-deletions/preview') previews++
    if (route.endsWith('/confirm')) confirmations++
  })
  const fragment = path === callback ? '' : '#' + 'a'.repeat(43)
  await Promise.all([suffix ? undefined : directory(page, path), page.goto(path + suffix + fragment)])
  if (path === callback) {
    await expect(page.getByText('This sign-in has expired.', { exact: false })).toBeVisible()
    await expect(page).toHaveURL('/en-US/sign-in')
    await page.reload()
    await expect(page.getByLabel('Email address')).toBeVisible()
  } else {
    await expect(page).toHaveURL(path + '/')
    if (email) {
      await expect(page.getByRole('button', { name: 'Confirm email address' })).toBeVisible()
    } else {
      await expect(page.getByRole('heading', { name: 'Delete this account?' })).toBeVisible()
      await expect.poll(() => previews).toBe(1)
    }
    expect(confirmations).toBe(0)
  }
  expect(redemptions).toBe(1)
  await page.close()
}

let stage = 'provider sign-in'
try {
  await signIn()
  for (const path of [callback, '/account/confirm-email', '/account/deletion']) {
    for (const suffix of ['', '/']) {
      stage = path + suffix
      await arrival(path, suffix)
    }
  }
} catch {
  // Browser diagnostics may include the callback query or a mail fragment.
  console.error('Image check failed at ' + stage)
  process.exitCode = 1
} finally {
  await browser.close()
}

// SPDX-License-Identifier: Elastic-2.0

// Writes the screenshots of the board for the landing page, from the built web app against the mock
// API with the example data of data.ts. Run `task build:web` first, then in apps/web:
// `node e2e/screenshot.ts`. With `--all <folder>` it writes every page at review widths into the
// folder instead, to look at them.
import { spawn } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { mkdir } from 'node:fs/promises'
import { chromium, type Browser } from '@playwright/test'
import { sessionCookie } from './mock-accounts.ts'

const app = 'http://127.0.0.1:4191'
const api = 'http://127.0.0.1:8791'
const session = { name: sessionCookie, value: '1', url: app }
const here = (path: string) => fileURLToPath(new URL(path, import.meta.url))

const servers = ['mock-api.ts', 'static-server.ts'].map((file) =>
  spawn(process.execPath, [here(file)], { stdio: 'ignore' }),
)

async function ready(url: string) {
  for (let attempt = 0; attempt < 50; attempt++) {
    try {
      if ((await fetch(url)).ok) return
    } catch {
      await new Promise((resolve) => setTimeout(resolve, 100))
    }
  }
  throw new Error(`${url} does not answer`)
}

async function open(
  browser: Browser,
  locale: string,
  mode: 'light' | 'dark',
  width: number,
  height: number,
  scale: number,
) {
  const context = await browser.newContext({
    locale,
    colorScheme: mode,
    viewport: { width, height },
    deviceScaleFactor: scale,
    reducedMotion: 'reduce',
  })
  await context.addCookies([session])
  return { context, page: await context.newPage() }
}

try {
  await ready(`${api}/health`)
  await ready(`${app}/config.json`)
  const browser = await chromium.launch()
  const all = process.argv[2] === '--all' ? process.argv[3] : null
  if (all) {
    await mkdir(all, { recursive: true })
    const paths = [
      '',
      'issues',
      'heartbeats',
      'sources',
      'settings',
      'settings?tab=channels',
      'settings?tab=tokens',
      'settings?tab=ai',
      'sign-in',
    ]
    paths.push('alerts/0192f0a0-0000-7000-8000-000000000101')
    for (const width of [390, 1280, 1920, 2560]) {
      for (const mode of ['light', 'dark'] as const) {
        const { context, page } = await open(browser, 'de-DE', mode, width, 900, 1)
        await page.route('**/v1/me', async (route) => {
          const response = await route.fetch()
          if (!response.ok()) return route.fulfill({ response })
          await route.fulfill({ response, json: { ...(await response.json()), name: 'Demo' } })
        })
        for (const path of paths) {
          if (path === 'sign-in') await context.clearCookies()
          else await context.addCookies([session])
          await page.goto(`${app}/de-DE/${path}`)
          await page.getByRole('heading', { level: 1 }).waitFor()
          await page.waitForTimeout(400)
          const name = `${path.replace('?tab=', '-').split('/')[0] || 'board'}-${width}-${mode}.png`
          await page.screenshot({ path: `${all}/${name}`, fullPage: true })
        }
        await context.close()
      }
    }
  } else {
    for (const locale of ['en-US', 'de-DE']) {
      for (const mode of ['light', 'dark'] as const) {
        const { context, page } = await open(browser, locale, mode, 1280, 800, 1.5)
        await page.goto(`${app}/${locale}`)
        await page.getByRole('heading', { level: 2 }).first().waitFor()
        await page.waitForTimeout(400)
        await page.screenshot({ path: here(`../../landing/public/board-${locale}-${mode}.png`) })
        await context.close()
      }
      // The picture of a link preview.
      const { context, page } = await open(browser, locale, 'light', 1200, 630, 1)
      await page.goto(`${app}/${locale}`)
      await page.getByRole('heading', { level: 2 }).first().waitFor()
      await page.waitForTimeout(400)
      await page.screenshot({ path: here(`../../landing/public/og-${locale}.png`) })
      await context.close()
    }
  }
  await browser.close()
} finally {
  for (const server of servers) server.kill()
}

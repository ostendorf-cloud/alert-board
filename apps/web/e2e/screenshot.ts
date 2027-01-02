// SPDX-License-Identifier: Elastic-2.0

// Writes the screenshots of the board for the landing page, from the built web app against the mock
// API with the example data of data.ts. Run `task build:web` first, then in apps/web:
// `node e2e/screenshot.ts`. With `--all <folder>` it writes every page at review widths into the
// folder instead, to look at them. The page of the integrations comes with its panels too.
import { layoutData, layouts, readyLayout } from './layout.ts'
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

/** The page of the integrations with the data of its draft, alone and with each panel open. */
async function integrations(browser: Browser, folder: string) {
  const server = encodeURIComponent('https://windkraft.example.com')
  const pictures = [
    ...[390, 1440, 2560].flatMap((width) =>
      (['light', 'dark'] as const).flatMap((mode) => [
        { name: 'draft-data', panel: '', width, mode },
        { name: 'windkraft', panel: server, width, mode },
      ]),
    ),
    { name: 'github', panel: 'github', width: 1440, mode: 'dark' as const },
    { name: 'new-server', panel: 'windkraft-new', width: 1440, mode: 'dark' as const },
  ]
  await fetch(api + '/__mock/reset', { method: 'POST' })
  await fetch(api + '/__mock/integrations', { method: 'POST' })
  for (const { name, panel, width, mode } of pictures) {
    const { context, page } = await open(browser, 'de-DE', mode, width, 1000, 1)
    await page.goto(`${app}/de-DE/integrations${panel && '?panel=' + panel}`)
    await page
      .getByRole(panel ? 'dialog' : 'main')
      .locator('h1,h2')
      .first()
      .waitFor()
    await page.getByText('Server verbinden').waitFor()
    await page.evaluate(() => document.fonts.ready.then(() => undefined))
    // The panel slides in.
    await page.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'))
    await page.screenshot({ path: `${folder}/integrations-${name}-${width}-${mode}.png` })
    await context.close()
  }
}

try {
  await ready(`${api}/health`)
  await ready(`${app}/config.json`)
  const browser = await chromium.launch()
  const all = process.argv[2] === '--all' ? process.argv[3] : null
  if (all) {
    await mkdir(all, { recursive: true })
    await integrations(browser, all)

    for (const width of [390, 1440, 1920, 2560]) {
      for (const mode of ['light', 'dark'] as const) {
        const { context, page } = await open(browser, 'de-DE', mode, width, 900, 1)
        await layoutData(page)
        for (const item of layouts('de-DE')) {
          await fetch(api + '/__mock/reset', { method: 'POST' })
          if (item.url.includes('/deletion'))
            await fetch(api + '/__mock/accounts-pending', { method: 'POST' })
          if (item.text === 'return') await fetch(api + '/__mock/accounts-totp', { method: 'POST' })
          if (!item.signedIn) await context.clearCookies()
          await page.goto(app + item.url)
          await readyLayout(page, item, mode, 'de-DE')
          const name =
            item.url
              .split('#')[0]!
              .replace(/^\/de-DE/, '')
              .replace(/^\//, '')
              .replace(/\W+/g, '-') || 'board'
          await page.screenshot({
            path: all + '/' + name + '-' + width + '-' + mode + '.png',
            fullPage: true,
          })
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

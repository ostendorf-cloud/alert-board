// SPDX-License-Identifier: Elastic-2.0
import { checkLayout, checkLayoutCoverage } from '@ostendorf-cloud/ui/scripts/layout.mjs'
import { apiOrigin, expect, signIn, test } from './fixtures.ts'
import { checkTabs, layoutData, layouts, readyLayout } from './layout.ts'
import { id } from './data.ts'

for (const locale of ['en-US', 'de-DE']) {
  test.describe(locale, () => {
    test.use({ locale })
    const cases = layouts(locale)
    const urls = cases.map((item) => item.url)
    const routes = {
      'index.vue': '/' + locale,
      'account/index.vue': '/' + locale + '/account',
      'alerts/[id].vue': '/' + locale + '/alerts/' + id(101),
      ...Object.fromEntries(
        ['heartbeats', 'integrations', 'sources', 'settings', 'sign-in'].map((name) => [
          name + '.vue',
          '/' + locale + '/' + name,
        ]),
      ),
    }
    const exceptions = {
      'issues.vue': 'Redirects to Integrations',
      'notifications.vue': 'Redirects to Channels',
      'tokens.vue': 'Redirects to API tokens',
    }
    test('layout coverage', () => {
      checkLayoutCoverage('app/pages', urls, { routes, exceptions })
      expect(() => checkLayoutCoverage('app/pages', urls.slice(1), { routes, exceptions })).toThrow(
        /Missing measured/,
      )
      expect(() =>
        checkLayoutCoverage('app/pages', urls, { routes, exceptions: { ...exceptions, 'tokens.vue': ' ' } }),
      ).toThrow(/Missing layout exception/)
      expect(() => checkTabs(['tokens'], [])).toThrow()
    })
    for (const item of cases) {
      test('layout ' + item.url.split('#')[0], async ({ context, page, request }, info) => {
        await layoutData(page)
        if (item.signedIn) await signIn(context)
        if (item.url.includes('/deletion')) await request.post(apiOrigin + '/__mock/accounts-pending')
        if (item.text === 'return') await request.post(apiOrigin + '/__mock/accounts-totp')
        let active: 'light' | 'dark' = 'light'
        try {
          await checkLayout(page, [item.url], async (p, _, mode) => {
            active = mode
            await readyLayout(p, item, mode, locale)
          })
        } catch (error) {
          const failures = new Set(
            Array.from(String(error).matchAll(/ (\d+)px (light|dark) /g), (m) => m[1] + '-' + m[2]),
          )
          if (!failures.size) failures.add('390-' + active)
          for (const failure of failures) {
            const [width, theme] = failure.split('-')
            const mode = theme === 'dark' ? 'dark' : 'light'
            const name =
              'layout-' + locale + '-' + item.url.split('#')[0]!.replace(/\W+/g, '-') + '-' + failure + '.png'
            await page.emulateMedia({ colorScheme: mode, reducedMotion: 'reduce' })
            await page.setViewportSize({ width: Number(width), height: 900 })
            await page.goto(item.url)
            await readyLayout(page, item, mode, locale).catch(() => undefined)
            const path = info.outputPath(name)
            await page.screenshot({ path, fullPage: true })
            await info.attach(name, { path, contentType: 'image/png' })
          }
          throw error
        }
      })
    }
  })
}

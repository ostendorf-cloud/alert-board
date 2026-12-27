// SPDX-License-Identifier: Elastic-2.0

import { expect, type Page } from '@playwright/test'

export async function expectRunTabs(page: Page, repository: string) {
  const prefix = repository ? `git clone ${repository}\ncd alert-board\n` : ''
  const commands = [
    ['Docker Compose', prefix + 'docker compose --profile app up --build --detach'],
    ['Podman Compose', prefix + 'podman compose --profile app up --build --detach'],
    [
      'Helm',
      'helm install alert-board oci://ghcr.io/ostendorf-cloud/charts/alert-board \\\n  --namespace alert-board --values values.yaml',
    ],
  ] as const
  for (const [name, command] of commands) {
    const tab = page.getByRole('tab', { name, exact: true })
    if (name === 'Docker Compose') {
      await expect(tab).toHaveAttribute('aria-selected', 'true')
      await tab.focus()
    } else await page.keyboard.press('ArrowRight')
    await expect(tab).toBeFocused()
    await expect(tab).toHaveAttribute('aria-selected', 'true')
    const panel = page.getByRole('tabpanel', { name })
    await expect.poll(() => panel.locator('code').innerText()).toBe(command)
    await expect(panel.locator('pre')).toHaveAttribute('tabindex', '0')
    await expect(page.locator('body')).not.toContainText(/\b(mise|task)\b/i)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360)
  }
}

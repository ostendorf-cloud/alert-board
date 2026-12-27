// SPDX-License-Identifier: Elastic-2.0

import { readdirSync, readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

// The colors of the web app, the landing page and the documentation are oklch values in one file.
// This reads them, converts them to sRGB and checks the contrast of every pair that the apps use:
// 4.5:1 for text, 3:1 for the border of a control and the focus ring. It also checks that the three
// apps take their colors from that file.
const apps = new URL('../../', import.meta.url)
const read = (path: string) => readFileSync(new URL(path, apps), 'utf8')
const css = read('../packages/theme/tokens.css')

type Color = [lightness: number, chroma: number, hue: number]

function tokens(selector: ':root' | '.dark'): Record<string, Color> {
  const start = css.indexOf(`\n${selector} {`)
  const block = css.slice(start, css.indexOf('}', start))
  return Object.fromEntries(
    [...block.matchAll(/--([\w-]+): oklch\(([\d.]+) ([\d.]+) ([\d.]+)\);/g)].map((match) => [
      match[1]!,
      [Number(match[2]), Number(match[3]), Number(match[4])],
    ]),
  )
}

/** The linear sRGB channels of an oklch color, by the matrices of the definition of Oklab. */
function linearRgb([lightness, chroma, hue]: Color): number[] {
  const a = chroma * Math.cos((hue * Math.PI) / 180)
  const b = chroma * Math.sin((hue * Math.PI) / 180)
  const l = (lightness + 0.3963377774 * a + 0.2158037573 * b) ** 3
  const m = (lightness - 0.1055613458 * a - 0.0638541728 * b) ** 3
  const s = (lightness - 0.0894841775 * a - 1.291485548 * b) ** 3
  return [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ].map((channel) => Math.min(1, Math.max(0, channel)))
}

function luminance(color: Color): number {
  const [r, g, b] = linearRgb(color)
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
}

function contrast(one: Color, other: Color): number {
  const [light, dark] = [luminance(one), luminance(other)].sort((x, y) => y - x)
  return (light! + 0.05) / (dark! + 0.05)
}

const surfaces = ['background', 'card', 'popover', 'muted', 'accent', 'sidebar']

const textPairs: [string, string][] = [
  ...[
    'foreground',
    'muted-foreground',
    'primary',
    'severity-critical',
    'severity-warning',
    'severity-info',
    'severity-unknown',
  ].flatMap((text) => surfaces.map((surface): [string, string] => [text, surface])),
  ['card-foreground', 'card'],
  ['popover-foreground', 'popover'],
  ['primary-foreground', 'primary'],
  ['secondary-foreground', 'secondary'],
  ['accent-foreground', 'accent'],
  ['destructive', 'background'],
  ['destructive', 'card'],
  ['destructive', 'popover'],
  ['sidebar-foreground', 'sidebar'],
  ['sidebar-primary-foreground', 'sidebar-primary'],
  ['sidebar-accent-foreground', 'sidebar-accent'],
]

// `accent` is the highlight of a hovered or chosen entry. No control with a border sits on it, so it
// is not a surface of a control.
const controlPairs: [string, string][] = [
  ...['input', 'ring'].flatMap((control) =>
    ['background', 'card', 'popover', 'muted'].map((surface): [string, string] => [control, surface]),
  ),
  ['sidebar-ring', 'sidebar'],
]

describe('the conversion to sRGB', () => {
  it('has 21:1 for white on black', () => {
    expect(contrast([1, 0, 0], [0, 0, 0])).toBeCloseTo(21, 1)
  })
})

describe.each([':root', '.dark'] as const)('the tokens of %s', (selector) => {
  const theme = tokens(selector)

  it('define every color the test checks', () => {
    for (const name of [...textPairs, ...controlPairs].flat()) expect(theme[name], name).toBeDefined()
  })
  it.each(textPairs)('%s on %s has 4.5:1 for text', (text, surface) => {
    expect(contrast(theme[text]!, theme[surface]!)).toBeGreaterThanOrEqual(4.5)
  })
  it.each(controlPairs)('%s on %s has 3:1 for a control', (control, surface) => {
    expect(contrast(theme[control]!, theme[surface]!)).toBeGreaterThanOrEqual(3)
  })
})

describe('the two themes', () => {
  it('define the same colors', () => {
    expect(Object.keys(tokens('.dark')).sort()).toEqual(Object.keys(tokens(':root')).sort())
  })
})

describe.each(['web', 'landing', 'docs'])('the app %s', (name) => {
  it('loads the shared tokens', () => {
    expect(read(`${name}/nuxt.config.ts`)).toMatch(/^\s*css: \[[^\]]*'@alert-board\/theme\/tokens\.css'/m)
  })

  it('sets no color of its own in a stylesheet', () => {
    const styles = readdirSync(new URL(`${name}/app/`, apps), { recursive: true, encoding: 'utf8' }).filter(
      (file) => file.endsWith('.css'),
    )
    for (const file of styles) {
      const text = read(`${name}/app/${file}`)
      for (const token of Object.keys(tokens(':root'))) {
        expect(text, file).not.toMatch(new RegExp(`--${token}\\s*:`))
      }
      // `color-mix(in oklch, …)` names a color space and no value, so `oklch(` does not match it.
      expect(text, file).not.toMatch(/#(?:[0-9a-f]{3,4}){1,2}\b|\b(?:rgba?|hsla?|oklch)\(/i)
    }
  })
})

// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it } from 'vitest'
import { browserStorage, privacySections } from '../app/legal/text'

// The German text is the binding one, so the English one has to say the same: the same sections and
// paragraphs with the same names of cookies and of what the browser stores.
const names = (paragraphs: readonly string[]) =>
  paragraphs.map((text) =>
    [...text.matchAll(/[„"]((?:__Host-|alert-board_|sidebar_|duxt|nuxt|content_|ui-)[A-Za-z0-9_:…-]*)[“"]/g)]
      .map((match) => match[1])
      .sort(),
  )
const german = privacySections['de-DE']
const english = privacySections['en-US']

describe('the own text of the privacy page', () => {
  it('has the sections of this product in both languages', () => {
    expect(german.map((section) => section.id)).toEqual([
      'scope',
      'account',
      'setup',
      'alerts',
      'retention',
      'telegram',
      'model',
      'github',
      'tokens',
      'ip-and-logs',
      'cookies',
    ])
    expect(english.map((section) => section.id)).toEqual(german.map((section) => section.id))
  })

  it('has the same paragraphs and names in each section', () => {
    for (const [index, section] of german.entries()) {
      expect(english[index]!.paragraphs, section.id).toHaveLength(section.paragraphs.length)
      expect(names(english[index]!.paragraphs), section.id).toEqual(names(section.paragraphs))
    }
  })

  it('promises the deletion of expired sessions only at the next sign-in', () => {
    const account = (sections: typeof german) =>
      sections.find((section) => section.id === 'account')!.paragraphs.join(' ')
    expect(account(german)).toContain(
      'Eine abgelaufene Sitzung, die niemand mehr benutzt, löscht er bei der nächsten Anmeldung',
    )
    expect(account(english)).toContain(
      'An expired session that no one uses any more is deleted at the next sign-in',
    )
  })

  it('says that a token of the scope judge writes judgments', () => {
    const tokens = (sections: typeof german) =>
      sections.find((section) => section.id === 'tokens')!.paragraphs.join(' ')
    expect(tokens(german)).toContain('„judge“ kann er auch Einschätzungen schreiben')
    expect(tokens(english)).toContain('"judge" they can also write judgments')
  })

  it('has the same paragraphs and names on the browser storage', () => {
    expect(browserStorage['en-US']).toHaveLength(browserStorage['de-DE'].length)
    expect(names(browserStorage['en-US'])).toEqual(names(browserStorage['de-DE']))
  })

  it('names every cookie and key of the web app and the documentation', () => {
    const all = [...german.flatMap((section) => section.paragraphs), ...browserStorage['de-DE']]
    expect(new Set(names(all).flat())).toEqual(
      new Set([
        '__Host-alert-board_session',
        '__Host-alert-board_login_…',
        'alert-board_locale',
        'sidebar_state',
        'duxt_locale',
        'duxt-request-sample',
        'duxt-request-body-view',
        'nuxt-color-mode',
        'duxt:recent-pages',
        'duxt:announcements',
        'content_',
      ]),
    )
  })
})

it('names the product in both privacy policies', () => {
  for (const sections of Object.values(privacySections)) {
    const text = sections.flatMap((section) => section.paragraphs).join(' ')
    expect(text).toContain('Alert Board')
    expect(text).not.toContain('{productName}')
  }
})

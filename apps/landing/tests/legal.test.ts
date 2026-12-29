// SPDX-License-Identifier: Elastic-2.0

import { describe, expect, it } from 'vitest'
import { browserStorage, privacySections } from '../app/legal/text'

// The German text is the binding one, so the English one has to say the same: the same sections and
// paragraphs with the same names of cookies and of what the browser stores.
const names = (paragraphs: readonly string[]) =>
  paragraphs.map((text) =>
    [
      ...text.matchAll(
        /[„"]((?:__Host-|alert-board_|accounts:|sidebar_|duxt|nuxt|content_|ui-)[A-Za-z0-9_:…-]*)[“"]/g,
      ),
    ]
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
      'export',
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

  it('says what a deletion of the account removes and what stays', () => {
    const retention = (sections: typeof german) =>
      sections.find((section) => section.id === 'retention')!.paragraphs.join(' ')
    expect(text(english, 'account')).toContain('hash of the link')
    expect(text(german, 'account')).toContain('Hash des Links')
    expect(retention(english)).toContain('last owner')
    expect(retention(german)).toContain('letzter Eigentümer')
    expect(retention(german)).toContain('jede Organisation ohne weitere aktive Mitglieder') // spelling-ok: German text
    expect(retention(german)).toContain('Sicherungskopien enthalten gelöschte Daten noch')
    expect(retention(english)).toContain('each organization with no other active members')
    expect(retention(english)).toContain('Backups still hold deleted data')
  })

  const text = (sections: typeof german, id: string) =>
    sections.find((section) => section.id === id)!.paragraphs.join(' ')

  it('says what a token of each scope may do', () => {
    expect(text(german, 'tokens')).toContain('„read“ kann er ihre Alerts, Heartbeats')
    expect(text(english, 'tokens')).toContain('"read" they can read its alerts, Heartbeats')
    expect(text(german, 'tokens')).toContain('„judge“ kann er auch Einschätzungen schreiben')
    expect(text(english, 'tokens')).toContain('"judge" they can also write judgments')
    expect(text(german, 'tokens')).toMatch(/„manage“ kann er Quellen, .* umleiten, aber keine Alerts lesen/)
    expect(text(english, 'tokens')).toMatch(/"manage" they can read, .* another chat, but read no alerts/)
  })

  it('says that the log names who changed the setup', () => {
    expect(text(german, 'ip-and-logs')).toContain(
      'die Kennung der angemeldeten Person oder Name und Kennung des API-Tokens',
    )
    expect(text(english, 'ip-and-logs')).toContain(
      'the ID of the signed-in person, or the name and ID of the API token',
    )
  })

  it('has the same paragraphs and names on the browser storage', () => {
    expect(browserStorage['en-US']).toHaveLength(browserStorage['de-DE'].length)
    expect(names(browserStorage['en-US'])).toEqual(names(browserStorage['de-DE']))
  })

  it('names every cookie and key of the web app and the documentation', () => {
    const all = [...german.flatMap((section) => section.paragraphs), ...browserStorage['de-DE']]
    expect(new Set(names(all).flat())).toEqual(
      new Set([
        '__Host-alert-board_account',
        '__Host-alert-board_csrf',
        '__Host-alert-board_oidc',
        '__Host-alert-board_name',
        '__Host-alert-board_passkey',
        'accounts:provider:',
        'alert-board_language',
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

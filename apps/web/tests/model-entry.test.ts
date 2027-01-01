// SPDX-License-Identifier: Elastic-2.0

import { expect, it } from 'vitest'
import { canActivate, modelEntry } from '../app/utils/model-entry'

const model = { name: 'sample', endpoint: 'https://model.example.org/v1', protocol: 'openai' } as const

it('omits a key when retaining the existing one', () => {
  const request = modelEntry({ ...model, retain: true }, ' de ')
  expect(request).toEqual({ ...model, country: 'DE', retain: true })
  expect(request).not.toHaveProperty('key')
})

it('includes the replacement only in the draft or save request', () => {
  const request = modelEntry({ ...model, retain: false, key: 'example' }, 'FR')
  expect(request).toEqual({ ...model, country: 'FR', retain: false, key: 'example' })
  expect(model).not.toHaveProperty('key')
})

it('never authorizes a fallback or a change in processing country', () => {
  const view = {
    edit: true,
    judgment_language: 'en-US',
    allow_own: true,
    enabled: false,
    own_saved: false,
    has_key: false,
    budget_limited: true,
    source: 'operator',
    shared_eligible: true,
    shared_recipient: 'Example',
    shared_country: 'DE',
    recipient: 'Example',
    country: 'DE',
    selection: 'current',
  } as const
  expect(canActivate(view)).toBe(true)
  for (const change of [
    { own_saved: true },
    { shared_eligible: false },
    { country: 'FR' },
    { edit: false },
    { selection: '' },
  ]) {
    expect(canActivate({ ...view, ...change })).toBe(false)
  }
})

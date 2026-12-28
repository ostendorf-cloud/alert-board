// SPDX-License-Identifier: Elastic-2.0

import { expect, it } from 'vitest'
import { modelEntry } from '../app/utils/model-entry'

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

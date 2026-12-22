// SPDX-License-Identifier: Elastic-2.0

import { ApiError } from '@alert-board/api-client'

/** The message key of a failed request. A bad name, a failure of the API and an unreachable API each have a text. */
export function errorMessageKey(error: unknown): string {
  if (error instanceof ApiError) {
    return error.status === 400 ? 'errors.invalidName' : 'errors.server'
  }
  return 'errors.network'
}

// SPDX-License-Identifier: Elastic-2.0

import { ApiError, type ErrorCode } from '@alert-board/api-client'
import { messageKey } from './message-key'

// The keys are declared with messageKey, so that the i18n check can see them.
const byCode: Record<ErrorCode, string> = {
  invalid_request: messageKey('errors.code.invalidRequest'),
  unauthenticated: messageKey('errors.code.unauthenticated'),
  forbidden: messageKey('errors.code.forbidden'),
  not_found: messageKey('errors.code.notFound'),
  method_not_allowed: messageKey('errors.code.server'),
  conflict: messageKey('errors.code.conflict'),
  too_large: messageKey('errors.code.tooLarge'),
  rate_limited: messageKey('errors.code.rateLimited'),
  channel_failed: messageKey('errors.code.channelFailed'),
  target_failed: messageKey('errors.code.targetFailed'),
  unavailable: messageKey('errors.code.unavailable'),
  internal: messageKey('errors.code.server'),
}

/** The message key of a failed request: one text per error code, one for an unreachable API. */
export function errorMessageKey(error: unknown): string {
  if (error instanceof ApiError) {
    return (error.code && byCode[error.code]) || messageKey('errors.code.server')
  }
  return messageKey('errors.network')
}

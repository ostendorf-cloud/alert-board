// SPDX-License-Identifier: Elastic-2.0

import { ApiError, type ErrorCode, type Problem } from '@alert-board/api-client'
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

const byReason: Record<NonNullable<Problem['reason']>, string> = {
  windkraft_access: messageKey('windkraft.reason.access'),
  windkraft_old: messageKey('windkraft.reason.old'),
  windkraft_invalid: messageKey('windkraft.reason.invalid'),
  windkraft_forbidden: messageKey('windkraft.reason.forbidden'),
  windkraft_limited: messageKey('windkraft.reason.limited'),
  windkraft_refused: messageKey('windkraft.reason.refused'),
  windkraft_unreachable: messageKey('windkraft.reason.unreachable'),
  windkraft_unclear: messageKey('windkraft.reason.unclear'),
  windkraft_renew: messageKey('windkraft.reason.renew'),
  windkraft_project: messageKey('windkraft.reason.project'),
  unclear: messageKey('alert.issue.reason.unclear'),
  issues_off: messageKey('alert.issue.reason.issuesOff'),
  not_permitted: messageKey('alert.issue.reason.notPermitted'),
  repository_unavailable: messageKey('alert.issue.reason.repositoryUnavailable'),
  refused: messageKey('alert.issue.reason.refused'),
  limited: messageKey('alert.issue.reason.limited'),
  unreachable: messageKey('alert.issue.reason.unreachable'),
}

/** The message key that says why an issue was not created, when the API named a known reason. */
export function issueReasonKey(error: unknown): string | undefined {
  const reason = error instanceof ApiError ? error.problem?.reason : undefined
  return reason && byReason[reason]
}

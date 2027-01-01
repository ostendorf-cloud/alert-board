// SPDX-License-Identifier: Elastic-2.0

import type { Schemas } from '@alert-board/api-client'

type Settings = Schemas['WindkraftAutomation']
export type SourceRules = Pick<Settings, 'overrides' | 'excluded_source_ids'>

/** The choices of a source beside the projects. An empty one follows the default project. */
export const noTasks = 'none'
export const stillBlocked = 'blocked'

/** What is chosen for a source: a project, nothing for the default, no tasks or still blocked. */
export function routeChoice(rules: SourceRules, source: string): string {
  if (rules.excluded_source_ids?.includes(source)) return noTasks
  const route = rules.overrides.find((entry) => entry.source_id === source)
  return route?.blocked ? stillBlocked : (route?.target_id ?? '')
}

export function routeChange(rules: SourceRules, source: string, choice: string) {
  const overrides = rules.overrides.filter((route) => route.source_id !== source)
  const excluded_source_ids = (rules.excluded_source_ids ?? []).filter((id) => id !== source)
  if (choice === noTasks) excluded_source_ids.push(source)
  else if (choice) overrides.push({ source_id: source, target_id: choice })
  return { overrides, excluded_source_ids }
}

export function routesToSave(rules: SourceRules) {
  return {
    overrides: rules.overrides.map(({ source_id, target_id, blocked }) => ({
      source_id,
      target_id,
      ...(blocked && { blocked }),
    })),
    excluded_source_ids: [...(rules.excluded_source_ids ?? [])],
  }
}

/** The settings as the server takes them, without the values it only reports. */
export function automationToSave(draft: Settings): Settings {
  return {
    enabled: draft.enabled,
    default_target_id: draft.default_target_id,
    state: draft.state,
    daily_limit: draft.daily_limit,
    minimum_severity: draft.minimum_severity ?? 'info',
    ...routesToSave(draft),
  }
}

/** What keeps the settings from being saved. A removed project does so only while tasks are created. */
export function automationProblem(draft: Settings): 'project' | 'blocked' | undefined {
  if (!draft.enabled) return undefined
  if (!draft.default_target_id) return 'project'
  return draft.overrides.some((route) => route.blocked) ? 'blocked' : undefined
}

export function automationReady(draft: Settings) {
  return automationProblem(draft) === undefined
}

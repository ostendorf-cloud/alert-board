// SPDX-License-Identifier: Elastic-2.0

// The title and the text that a person gets prefilled for an issue. Text from other systems goes
// into fenced blocks, so that mentions, issue numbers, images and HTML in an alert do nothing on
// GitHub.
import type { AlertDetail } from '@alert-board/api-client'
import { safeLink } from './safe-link'

export const maxIssueTitle = 256
export const maxIssueText = 60_000
// A long description or many labels are cut inside their block, so that the block still closes.
const maxDescription = 30_000
const maxLabels = 20_000

/** The words of the text in the language of the page. */
export interface IssueWords {
  severity: string
  severityValue: string
  source: string
  sourceKind: string
  started: string
  ended: string
  sourceLink: string
  boardLink: string
  description: string
  labels: string
  judgment: string
}

/** Cuts to a number of characters as the server counts them, never inside one. */
export function cut(value: string, max: number): string {
  if (value.length <= max) return value
  return Array.from(value).slice(0, max).join('')
}

/** A code block whose fence is longer than any run of backticks in the text. */
export function fenced(text: string): string {
  const longest = (text.match(/`+/g) ?? []).reduce((most, run) => Math.max(most, run.length), 0)
  const fence = '`'.repeat(Math.max(3, longest + 1))
  return `${fence}\n${text}\n${fence}`
}

export function issueTitle(title: string, limit = maxIssueTitle): string {
  return cut(title.replace(/[\s\0]+/g, ' ').trim(), limit)
}

export function issueText(
  alert: AlertDetail,
  words: IssueWords,
  dateTime: (value: string) => string,
  boardUrl: string,
): string {
  const facts = [
    `- ${words.severity}: ${words.severityValue}`,
    `- ${words.started}: ${dateTime(alert.started_at)}`,
    ...(alert.ended_at ? [`- ${words.ended}: ${dateTime(alert.ended_at)}`] : []),
    `- ${words.boardLink}: <${boardUrl}>`,
  ]
  // The address of a parsed web link holds no space and no angle bracket.
  const link = safeLink(alert.link)
  if (link) facts.push(`- ${words.sourceLink}: <${link}>`)

  const parts = [facts.join('\n')]
  const block = (heading: string, text: string) => parts.push(`### ${heading}\n\n${fenced(text)}`)
  block(words.source, `${words.sourceKind}: ${alert.source.name}`)
  if (alert.link && !link) block(words.sourceLink, cut(alert.link, maxLabels))
  if (alert.description) block(words.description, cut(alert.description, maxDescription))
  const labels = Object.entries(alert.labels)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([name, value]) => `${name}: ${value}`)
  if (labels.length > 0) block(words.labels, cut(labels.join('\n'), maxLabels))
  const newest = [...alert.judgments].sort((a, b) => Date.parse(b.judged_at) - Date.parse(a.judged_at))[0]
  if (newest) block(words.judgment, newest.reason)

  return cut(parts.join('\n\n').replaceAll('\0', ''), maxIssueText)
}

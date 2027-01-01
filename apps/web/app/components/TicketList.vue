<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { ExternalLink } from '@lucide/vue'
import type { AlertDetail, Target, Ticket } from '@alert-board/api-client'

// A confirmed task can have a number without a link.
const props = defineProps<{ alert: AlertDetail; offered: Target[] }>()
const emit = defineEmits<{ again: [targetId: string] }>()
const { t } = useI18n()
const { dateTime } = useFormat()

const nameOf = (ticket: Ticket) => `${ticket.repository ?? ticket.project_name}#${ticket.number}`
const again = (episodeId: string, targetId: string) =>
  episodeId === props.alert.episodes[0]?.id && props.offered.some((target) => target.id === targetId)

const linkClass =
  'inline-flex items-center gap-1.5 rounded-sm break-all text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50'
</script>

<template>
  <section aria-labelledby="alert-tickets">
    <h2 id="alert-tickets" class="mb-2 font-semibold">{{ t('alert.issue.section') }}</h2>
    <ul class="divide-y rounded-lg border text-sm">
      <li
        v-for="ticket in alert.tickets"
        :key="ticket.id"
        class="flex flex-wrap items-center justify-between gap-2 p-3"
      >
        <span v-if="ticket.automatic">{{ t('automation.automatic') }}</span><span v-if="ticket.shared">{{
          t('automation.shared')
        }}</span
        ><span v-if="ticket.kind === 'windkraft' && ticket.episode_id !== alert.episodes[0]?.id">{{
          t('automation.earlier')
        }}</span>
        <template v-if="ticket.number !== undefined">
          <a
            v-if="safeLink(ticket.url)"
            :href="safeLink(ticket.url)!"
            target="_blank"
            rel="noopener noreferrer nofollow"
            :class="linkClass"
          >
            {{ nameOf(ticket) }}
            <ExternalLink class="size-4 shrink-0" aria-hidden="true" />
            <span class="sr-only">{{ t('legal.newTab') }}</span>
          </a>
          <span v-else class="break-all">{{ nameOf(ticket) }}</span>
        </template>
        <div v-else class="flex min-w-0 flex-col items-start gap-2">
          <p v-if="ticket.refused">{{ t('automation.refused') }}</p>
          <p v-else-if="ticket.kind === 'windkraft'" class="break-all">
            {{ t('windkraft.unconfirmed', { name: ticket.project_name ?? '' }) }}
          </p>
          <p v-else>{{ t('alert.issue.unconfirmed', { repository: ticket.repository }) }}</p>
          <a
            v-if="ticket.kind === 'github'"
            :href="`https://github.com/${ticket.repository}/issues`"
            target="_blank"
            rel="noopener noreferrer nofollow"
            :class="linkClass"
          >
            {{ t('alert.issue.look', { repository: ticket.repository }) }}
            <ExternalLink class="size-4 shrink-0" aria-hidden="true" />
            <span class="sr-only">{{ t('legal.newTab') }}</span>
          </a>
          <UiButton
            v-if="!ticket.shared && again(ticket.episode_id, ticket.target_id)"
            variant="outline"
            size="sm"
            class="max-md:h-11"
            @click="emit('again', ticket.target_id)"
          >
            {{ t('alert.issue.again') }}
          </UiButton>
        </div>
        <span class="text-muted-foreground tabular-nums">
          {{ t('alert.issue.requested', { time: dateTime(ticket.created_at) }) }}
        </span>
      </li>
    </ul>
  </section>
</template>

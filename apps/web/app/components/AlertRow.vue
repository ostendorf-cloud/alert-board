<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { ChevronRight, Sparkles } from '@lucide/vue'
import type { Alert } from '@alert-board/api-client'

// One alert of the board: severity, title, since when and when the source last reported it.
const props = defineProps<{
  alert: Alert
  members: Alert[]
  /** Whether open alerts get judgments, so that a missing one is still to come. */
  judged: boolean
  now: number
  boardQuery: Record<string, string>
  pages: number
}>()
const { t } = useI18n()
const route = useRoute()
const opened = computed(() => props.members.some((a) => a.id === (route.params as { id?: string }).id))
const localePath = useLocalePath()
const position = useBoardPosition()
function rememberBoard(id: string) {
  position.value = { id, top: window.scrollY, pages: props.pages }
}
const { dateTime, ago } = useFormat()

const since = computed(() => (props.alert.state === 'open' ? props.alert.started_at : props.alert.ended_at))
const current = computed(() => props.alert.judgments.find((j) => j.revision === props.alert.revision))
const acknowledged = computed(() => props.members.filter((a) => a.acknowledged_at).length)
const silent = computed(() => props.members.filter((a) => a.silenced_until).length)
</script>
<template>
  <li
    class="relative grid grid-cols-[2.25rem_minmax(0,1fr)_1rem] items-start gap-4 px-4 py-3.5 lg:grid-cols-[2.25rem_minmax(0,1fr)_11.875rem_7.5rem_1rem] lg:items-center"
    :class="opened ? 'bg-primary/10' : 'hover:bg-muted/50'"
  >
    <SeverityBadge :severity="alert.severity" compact />
    <div class="min-w-0">
      <NuxtLink
        :id="'alert-' + alert.id"
        :to="localePath({ path: '/alerts/' + alert.id, query: boardQuery })"
        :aria-current="opened ? 'true' : undefined"
        class="text-[0.9375rem] font-semibold wrap-anywhere after:absolute after:inset-0"
        @click="rememberBoard(alert.id)"
        >{{ alert.title }}</NuxtLink
      >
      <UiBadge v-if="members.length > 1" class="ml-2" variant="outline">{{
        t('board.members', { count: members.length })
      }}</UiBadge>
      <UiBadge v-if="current?.auto_resolvable" class="ml-2" variant="outline">{{ t('board.auto') }}</UiBadge>
      <UiBadge v-if="current?.flapping" class="ml-2" variant="outline">{{ t('board.flapping') }}</UiBadge>
      <p
        v-if="current || (judged && alert.state === 'open')"
        class="line-clamp-4 text-sm lg:line-clamp-2 wrap-anywhere text-muted-foreground"
      >
        <Sparkles aria-hidden="true" class="mr-1 inline size-3 text-primary" />{{
          current?.reason ?? t('board.absent')
        }}
      </p>
      <p v-if="acknowledged && alert.state === 'open'" class="text-sm">
        {{ t('board.acknowledged') }} {{ acknowledged }}/{{ members.length }}
      </p>
      <p v-if="silent" class="text-sm">
        {{
          members.length === 1 && alert.silenced_until
            ? t('board.silencedUntil', { time: dateTime(alert.silenced_until) })
            : t('board.silent', { count: silent, total: members.length })
        }}
      </p>
      <span class="block text-sm wrap-anywhere text-muted-foreground lg:hidden"
        >{{ alert.source.name }} · {{ since && ago(since, now) }}</span
      >
    </div>
    <span class="hidden text-sm wrap-anywhere text-muted-foreground lg:block">{{ alert.source.name }}</span>
    <time
      v-if="since"
      class="hidden text-sm text-muted-foreground lg:block"
      :datetime="since"
      :title="t(`board.row.${alert.state}`) + ' · ' + dateTime(since)"
      >{{ ago(since, now) }}</time
    >
    <ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
  </li>
</template>

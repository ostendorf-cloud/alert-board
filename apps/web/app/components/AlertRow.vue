<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { ChevronRight, Sparkles } from '@lucide/vue'
import type { Alert } from '@alert-board/api-client'

// One alert of the board: severity, title, since when and when the source last reported it.
const props = defineProps<{
  alert: Alert
  members: Alert[]
  now: number
  boardQuery: Record<string, string>
  pages: number
}>()
const { t } = useI18n()
const localePath = useLocalePath()
const position = useBoardPosition()
function rememberBoard(id: string) {
  position.value = { id, top: window.scrollY, pages: props.pages }
}
const { dateTime, relative } = useFormat()

const since = computed(() => (props.alert.state === 'open' ? props.alert.started_at : props.alert.ended_at))
const current = computed(() => props.alert.judgments.find((j) => j.revision === props.alert.revision))
const acknowledged = computed(() => props.members.filter((a) => a.acknowledged_at).length)
const silent = computed(() => props.members.filter((a) => a.silenced_until).length)
</script>
<template>
  <li class="relative flex items-start md:items-center gap-4 px-4 py-3 hover:bg-muted/50">
    <SeverityBadge :severity="alert.severity" compact />
    <div class="min-w-0 flex-1">
      <NuxtLink
        :id="'alert-' + alert.id"
        :to="localePath({ path: '/alerts/' + alert.id, query: boardQuery })"
        class="font-semibold wrap-anywhere after:absolute after:inset-0"
        @click="rememberBoard(alert.id)"
        >{{ alert.title }}</NuxtLink
      >
      <UiBadge v-if="members.length > 1" class="ml-2" variant="outline">{{
        t('board.members', { count: members.length })
      }}</UiBadge>
      <UiBadge v-if="current?.auto_resolvable" class="ml-2" variant="outline">{{ t('board.auto') }}</UiBadge>
      <UiBadge v-if="current?.flapping" class="ml-2" variant="outline">{{ t('board.flapping') }}</UiBadge>
      <p class="line-clamp-2 text-sm wrap-anywhere text-muted-foreground">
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
      <span class="text-sm wrap-anywhere text-muted-foreground md:hidden"
        >{{ alert.source.name }} · {{ since && relative(since, now) }}</span
      >
    </div>
    <span class="hidden max-w-56 text-sm wrap-anywhere text-muted-foreground md:block">{{
      alert.source.name
    }}</span>
    <time
      v-if="since"
      class="hidden w-28 text-sm text-muted-foreground md:block"
      :datetime="since"
      :title="t(`board.row.${alert.state}`) + ' · ' + dateTime(since)"
      >{{ relative(since, now) }}</time
    >
    <ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
  </li>
</template>

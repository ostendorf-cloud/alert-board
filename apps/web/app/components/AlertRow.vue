<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { Alert } from '@alert-board/api-client'

// One alert of the board: severity, title, since when and when the source last reported it.
const props = defineProps<{ alert: Alert; now: number; boardQuery: Record<string, string> }>()
const { t } = useI18n()
const localePath = useLocalePath()
const { dateTime, relative } = useFormat()

const since = computed(() => (props.alert.state === 'open' ? props.alert.started_at : props.alert.ended_at))
const marked = computed(() => needsPerson(props.alert))
</script>

<template>
  <li class="relative flex flex-col gap-1 p-4 hover:bg-muted/50 sm:flex-row sm:items-start sm:gap-4">
    <SeverityBadge :severity="alert.severity" class="sm:w-28 sm:shrink-0" />
    <div class="min-w-0 flex-1">
      <!-- The link covers the whole row. -->
      <NuxtLink
        :to="localePath({ path: `/alerts/${alert.id}`, query: boardQuery })"
        class="rounded-sm font-medium wrap-anywhere underline-offset-4 outline-none after:absolute after:inset-0 hover:underline focus-visible:ring-[3px] focus-visible:ring-ring/50"
        >{{ alert.title }}</NuxtLink
      >
      <UiBadge v-if="marked" variant="outline" class="ml-2 align-middle">
        {{ t('board.needsPerson') }}
      </UiBadge>
      <UiBadge
        v-if="alert.state === 'open' && alert.acknowledged_at"
        variant="outline"
        class="ml-2 align-middle"
      >
        {{ t('board.acknowledged') }}
      </UiBadge>
      <UiBadge v-if="alert.silenced_until" variant="outline" class="ml-2 align-middle whitespace-normal">
        {{ t('board.silencedUntil', { time: dateTime(alert.silenced_until) }) }}
      </UiBadge>
      <p v-if="alert.description" class="line-clamp-2 text-sm wrap-anywhere text-muted-foreground">
        {{ alert.description }}
      </p>
    </div>
    <dl
      class="flex flex-wrap gap-x-4 text-sm text-muted-foreground tabular-nums min-w-0 sm:basis-52 sm:flex-col"
    >
      <div v-if="since" class="flex flex-wrap gap-1">
        <dt>{{ t(`board.row.${alert.state}`) }}</dt>
        <dd>
          <time :datetime="since" :title="dateTime(since)">{{ relative(since, now) }}</time>
        </dd>
      </div>
      <div class="flex flex-wrap gap-1">
        <dt>{{ t('board.row.lastSeen') }}</dt>
        <dd>
          <time :datetime="alert.last_seen_at" :title="dateTime(alert.last_seen_at)">{{
            relative(alert.last_seen_at, now)
          }}</time>
        </dd>
      </div>
    </dl>
  </li>
</template>

<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { CircleCheck, CirclePause, Clock, OctagonAlert } from '@lucide/vue'
import type { HeartbeatState } from '@alert-board/api-client'

// The state of a Heartbeat as an icon and a word. Down is a critical alert, so it has its color.
defineProps<{ state: HeartbeatState }>()
const { t } = useI18n()
const icons = { waiting: Clock, up: CircleCheck, down: OctagonAlert, paused: CirclePause }
</script>

<template>
  <span
    class="inline-flex items-center gap-1.5 text-sm font-medium"
    :class="{ 'severity-critical': state === 'down' }"
  >
    <component :is="icons[state]" class="size-4 shrink-0" aria-hidden="true" />
    {{ t(`heartbeatState.${state}`) }}
  </span>
</template>

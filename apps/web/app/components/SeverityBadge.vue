<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { CircleHelp, Info, OctagonAlert, TriangleAlert } from '@lucide/vue'
import type { Severity } from '@alert-board/api-client'

// The severity as an icon and a word. Color alone never says it.
defineProps<{ severity: Severity }>()
const { t } = useI18n()
const icons = { critical: OctagonAlert, warning: TriangleAlert, info: Info, unknown: CircleHelp }
</script>

<template>
  <span :class="['inline-flex items-center gap-1.5 text-sm font-medium', `severity-${severity}`]">
    <component :is="icons[severity]" class="size-4 shrink-0" aria-hidden="true" />
    {{ t(`severity.${severity}`) }}
  </span>
</template>

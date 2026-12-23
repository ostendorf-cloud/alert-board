<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
// The ping address of a new Heartbeat and how two services call it.
defineProps<{ pingUrl: string }>()
const { t } = useI18n()
</script>

<template>
  <CopyBlock :label="t('heartbeats.setup.address')" :value="pingUrl" />
  <p class="text-sm">{{ t('heartbeats.setup.kuma') }}</p>
  <CopyBlock :label="t('heartbeats.setup.watchdog')" :value="watchdogConfig(pingUrl)" />
</template>

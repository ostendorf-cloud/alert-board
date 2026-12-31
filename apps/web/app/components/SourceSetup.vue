<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { SourceSecret } from '@alert-board/api-client'

// The ready configuration of a new source or a new token, to copy into the source.
defineProps<{ secret: SourceSecret }>()
const { t } = useI18n()
</script>

<template>
  <template v-if="secret.source.kind === 'alertmanager'">
    <CopyBlock
      :label="t('sources.setup.alertmanager.config')"
      :value="alertmanagerConfig(secret.source.intake_url, secret.token)"
    />
    <p class="text-sm text-muted-foreground">
      {{ t('sources.setup.alertmanager.hint', { hours: secret.source.stale_after_hours }) }}
    </p>
  </template>
  <template v-else-if="secret.source.kind === 'opsgenie'">
    <p class="text-sm">{{ t('sources.setup.opsgenie.steps') }}</p>
    <CopyBlock :label="t('sources.setup.opsgenie.url')" :value="secret.source.intake_url" />
    <CopyBlock :label="t('sources.setup.opsgenie.key')" :value="secret.token" />
  </template>
  <template v-else>
    <p class="text-sm">{{ t('sources.setup.kuma.steps') }}</p>
    <CopyBlock :label="t('sources.setup.kuma.url')" :value="secret.source.intake_url" />
    <CopyBlock :label="t('sources.setup.kuma.headers')" :value="uptimeKumaHeaders(secret.token)" />
  </template>
</template>

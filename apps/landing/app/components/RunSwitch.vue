<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const command = [
  'helm install alert-board oci://ghcr.io/ostendorf-cloud/charts/alert-board \\',
  '  --namespace alert-board --values values.yaml',
].join('\n')
</script>
<template>
  <div>
    <pre
      tabindex="0"
      class="overflow-x-auto rounded-lg border bg-card p-4 font-mono text-xs outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 sm:text-sm"
    ><code>{{ command }}</code></pre>
    <p class="mt-2 text-center text-sm text-muted-foreground">{{ t('run.helmNote') }}</p>
  </div>
</template>

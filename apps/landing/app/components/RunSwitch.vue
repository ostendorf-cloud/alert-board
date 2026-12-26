<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
// The two ways to run alert-board that exist, with the commands of the documentation.
const { t } = useI18n()
const links = useSiteLinks()

// The lines that need the address of the repository are an element of their own, so the file server
// can remove them together when the address is empty.
const ways = computed(() => [
  {
    value: 'compose',
    label: 'run.compose',
    note: 'run.composeNote',
    clone: links.value.repository.map((href) => ({ href, text: `git clone ${href}\ncd alert-board\n` })),
    commands: ['mise install', 'mise exec -- task up'].join('\n'),
  },
  {
    value: 'helm',
    label: 'run.helm',
    note: 'run.helmNote',
    clone: [],
    commands: [
      'helm install alert-board oci://ghcr.io/ostendorf-cloud/charts/alert-board \\',
      '  --namespace alert-board --values values.yaml',
    ].join('\n'),
  },
])
</script>

<template>
  <UiTabs default-value="compose">
    <UiTabsList :aria-label="t('run.label')" class="mx-auto">
      <UiTabsTrigger v-for="way in ways" :key="way.value" :value="way.value" class="px-4">
        {{ t(way.label) }}
      </UiTabsTrigger>
    </UiTabsList>
    <UiTabsContent v-for="way in ways" :key="way.value" :value="way.value">
      <pre
        tabindex="0"
        class="overflow-x-auto rounded-lg border bg-card p-4 font-mono text-xs outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 sm:text-sm"
      ><code><span v-for="item in way.clone" :key="item.href" :data-ss-any="item.href">{{ item.text }}</span>{{ way.commands }}</code></pre>
      <p class="mt-2 text-center text-sm text-muted-foreground">{{ t(way.note) }}</p>
    </UiTabsContent>
  </UiTabs>
</template>

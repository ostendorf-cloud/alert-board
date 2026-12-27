<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const links = useSiteLinks()

// The lines that need the address of the repository are an element of their own, so the file server
// can remove them together when the address is empty.
const clone = computed(() =>
  links.value.repository.map((href) => ({ href, text: `git clone ${href}\ncd alert-board\n` })),
)
const ways = computed(() => [
  {
    value: 'docker',
    label: 'run.docker',
    note: 'run.dockerNote',
    clone: clone.value,
    commands: 'docker compose --profile app up --build --detach',
  },
  {
    value: 'podman',
    label: 'run.podman',
    note: 'run.podmanNote',
    clone: clone.value,
    commands: 'podman compose --profile app up --build --detach',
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
  <UiTabs default-value="docker">
    <UiTabsList :aria-label="t('run.label')" class="mx-auto">
      <UiTabsTrigger
        v-for="way in ways"
        :key="way.value"
        :value="way.value"
        class="px-1 text-xs sm:px-4 sm:text-sm"
      >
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

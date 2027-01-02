<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { Target } from '@alert-board/api-client'

// The side panel of one system. `panel` is the value in the address: GitHub, a new server or the
// address of a connected server.
const props = defineProps<{
  panel: string | null
  servers: WindkraftServer[]
  repositories: Target[]
  projects: Target[]
  installUrl: string | null
  guide: string
}>()
const emit = defineEmits<{ close: []; saved: [server: string] }>()
const { t } = useI18n()

// The content stays while the panel slides out.
const shown = ref(props.panel)
const lastServer = shallowRef<WindkraftServer>()
watch(
  () => props.panel,
  (panel) => {
    if (panel) shown.value = panel
  },
)
watch(
  () => props.servers.find((server) => server.url === shown.value),
  (server) => {
    if (server) lastServer.value = server
  },
  { immediate: true },
)
const github = computed(() => shown.value === githubPanel)
const server = computed(() => (lastServer.value?.url === shown.value ? lastServer.value : undefined))

const title = useTemplateRef<HTMLElement>('title')
function focusTitle(event?: Event) {
  event?.preventDefault()
  title.value?.focus()
}
// After a server is connected, the panel shows that server. The focus goes along.
watch(shown, () => void nextTick(() => props.panel && focusTitle()))

// The panel has no trigger that it could find again: it also opens from the address.
function focusTile(event: Event) {
  event.preventDefault()
  const tile = document.querySelector<HTMLElement>(`[data-panel="${CSS.escape(shown.value ?? '')}"]`)
  ;(tile ?? document.querySelector<HTMLElement>('main h1'))?.focus()
}
</script>

<template>
  <UiSheet
    :open="panel !== null"
    @update:open="
      (open) => {
        if (!open) emit('close')
      }
    "
  >
    <CustomSheetContent
      :close-label="t('dialog.close')"
      class="w-full gap-0 overflow-y-auto bg-card px-4 py-5 sm:max-w-[520px] sm:p-6.5"
      @open-auto-focus="focusTitle"
      @close-auto-focus="focusTile"
    >
      <div class="flex items-center gap-3 pr-10">
        <IntegrationMark :system="github ? 'github' : 'windkraft'" />
        <div class="min-w-0 wrap-anywhere">
          <UiSheetTitle as-child>
            <h2 ref="title" tabindex="-1" class="text-lg outline-none">
              {{
                github
                  ? t('integrations.github.name')
                  : server || !servers.length
                    ? t('integrations.windkraft.name')
                    : t('integrations.windkraft.another')
              }}
            </h2>
          </UiSheetTitle>
          <UiSheetDescription>
            {{ github ? githubHost : (server?.host ?? t('integrations.windkraft.text')) }}
          </UiSheetDescription>
        </div>
      </div>

      <GitHubPanel v-if="github" :repositories="repositories" :install-url="installUrl" :guide="guide" />
      <WindkraftPanel
        v-else-if="server"
        :key="server.url"
        :server="server"
        :projects="projects"
        :several-servers="servers.length > 1"
        @saved="emit('saved', $event)"
        @gone="emit('close')"
      />
      <WindkraftProjectForm v-else class="mt-6" @saved="emit('saved', $event)" />
    </CustomSheetContent>
  </UiSheet>
</template>

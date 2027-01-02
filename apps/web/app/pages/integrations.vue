<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { CircleAlert, CircleCheck } from '@lucide/vue'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
useHead({ title: () => t('integrations.title') })

const targets = useTargetsQuery()
const { allowed, query: automation } = useAutomation()
const repositories = computed(() => targets.data.value?.repositories ?? [])
const projects = computed(() => targets.data.value?.projects ?? [])
const installUrl = computed(() => targets.data.value?.installUrl ?? null)
const servers = computed(() => windkraftServers(projects.value))

const status = computed<ViewStatus>(() => {
  const view = pickViewStatus(targets.status.value, targets.data.value ? 1 : 0)
  return view === 'content' && allowed.value && automation.status.value === 'pending' ? 'loading' : view
})

const failures: Record<string, string> = {
  denied: messageKey('integrations.github.failure.denied'),
  not_available: messageKey('integrations.github.failure.notAvailable'),
  failed: messageKey('integrations.github.failure.failed'),
}
// What GitHub came back with is in the address. It is shown once: the address loses it at once, and
// the next navigation takes the message away.
const answer = ref<{ added: boolean; text: string }>()
function readAnswer() {
  const { added, error, ...query } = route.query
  const failure = failures[String(error)]
  answer.value =
    added === '1'
      ? { added: true, text: messageKey('integrations.github.added') }
      : failure
        ? { added: false, text: failure }
        : undefined
  if (added === undefined && error === undefined) return
  void router.replace({ query, hash: route.hash })
}
onMounted(readAnswer)
watch(
  () => route.fullPath,
  (_to, from) => {
    const before = router.resolve(from).query
    // This is the address that readAnswer cleaned.
    if (before.added === undefined && before.error === undefined) readAnswer()
  },
)

const guide = computed(
  () => `https://docs.alert-board.dev${locale.value === 'de-DE' ? '/de-DE' : ''}/guides/create-github-issues`,
)

const panel = computed(() =>
  status.value === 'content' ? openPanel(route.query.panel, servers.value) : null,
)
const open = (value: string) => router.push({ query: { ...route.query, panel: value } })
const { dirty, asking, leave, guard, discard, forget } = useUnsavedChanges(
  (to) => to.path === route.path && to.query.panel === route.query.panel,
)
// The server can disappear while its panel is open, and the form goes with it.
watch(
  () => panel.value === null && dirty.value,
  (lost) => {
    if (lost) forget()
  },
)
onBeforeRouteUpdate(guard)
onBeforeRouteLeave(guard)
function close() {
  leave(() => {
    const { panel: _, ...query } = route.query
    return router.replace({ query, hash: route.hash })
  })
}
async function saved(server: string) {
  // The panel opens only for a server that is in the list.
  await targets.refetch()
  await router.replace({ query: { ...route.query, panel: server } })
}

const windkraftState = computed(() => {
  if (!allowed.value) return { state: t('integrations.state.connected'), tone: 'success' as const }
  const settings = automation.data.value
  if (!settings) return { state: t('integrations.state.unknown') }
  const text = settings.enabled
    ? t('integrations.windkraft.automatic', { today: settings.tasks_today ?? 0, limit: settings.daily_limit })
    : t('integrations.windkraft.manual')
  if (settings.overrides.some((entry) => entry.blocked))
    return { text, state: t('integrations.state.blocked'), tone: 'destructive' as const }
  return settings.enabled
    ? { text, state: t('integrations.state.automatic'), tone: 'success' as const }
    : { text, state: t('integrations.state.manual') }
})
const grid = 'grid grid-cols-[repeat(auto-fill,minmax(min(100%,18.75rem),1fr))] gap-4 *:rounded-xl'
</script>

<template>
  <div class="mx-auto flex w-full max-w-7xl flex-col gap-4">
    <UiAlert v-if="answer?.added" role="status">
      <CircleCheck />
      <UiAlertDescription>{{ t(answer.text) }}</UiAlertDescription>
    </UiAlert>
    <UiAlert v-else-if="answer" variant="destructive" role="alert">
      <CircleAlert />
      <UiAlertDescription>{{ t(answer.text) }}</UiAlertDescription>
    </UiAlert>

    <ViewFrame
      :title="t('integrations.title')"
      :description="t('integrations.text')"
      :status="status"
      :error="targets.error.value"
      @retry="targets.refetch()"
    >
      <div class="flex flex-col gap-7 pt-1">
        <section v-if="servers.length || repositories.length" class="flex flex-col gap-3">
          <h2 class="text-base font-semibold">{{ t('integrations.connected') }}</h2>
          <div :class="grid">
            <CustomConnectionTile
              v-for="server in servers"
              :key="server.url"
              :data-panel="server.url"
              :title="t('integrations.windkraft.name')"
              :access="server.host"
              :accounts="
                t(
                  'integrations.windkraft.projects',
                  { count: server.projects.length },
                  server.projects.length,
                )
              "
              :last-sync="windkraftState.text"
              :state="windkraftState.state"
              :tone="windkraftState.tone"
              @open="open(server.url)"
            >
              <template #mark><IntegrationMark system="windkraft" /></template>
            </CustomConnectionTile>
            <CustomConnectionTile
              v-if="repositories.length"
              :data-panel="githubPanel"
              :title="t('integrations.github.name')"
              :access="githubHost"
              :accounts="
                t('integrations.github.repositories', { count: repositories.length }, repositories.length)
              "
              :last-sync="t('integrations.github.manual')"
              :state="installUrl ? t('integrations.state.connected') : t('integrations.state.noApp')"
              :tone="installUrl ? 'success' : 'destructive'"
              @open="open(githubPanel)"
            >
              <template #mark><IntegrationMark system="github" /></template>
            </CustomConnectionTile>
          </div>
        </section>

        <section class="flex flex-col gap-3">
          <h2 class="text-base font-semibold">{{ t('integrations.add') }}</h2>
          <div :class="grid">
            <IntegrationAddTile
              v-if="!repositories.length"
              system="github"
              :data-panel="githubPanel"
              :title="t('integrations.github.name')"
              :text="installUrl ? t('integrations.github.text') : t('integrations.github.noApp')"
              :action="installUrl ? t('integrations.github.add.action') : t('integrations.github.guide')"
              :href="installUrl ? undefined : guide"
              @open="open(githubPanel)"
            />
            <IntegrationAddTile
              system="windkraft"
              :data-panel="newServerPanel"
              :title="servers.length ? t('integrations.windkraft.another') : t('integrations.windkraft.name')"
              :text="t('integrations.windkraft.text')"
              :action="t('integrations.windkraft.connect')"
              @open="open(newServerPanel)"
            />
          </div>
        </section>
      </div>

      <template #dialogs>
        <IntegrationPanel
          v-model:dirty="dirty"
          v-model:asking="asking"
          :panel="panel"
          :servers="servers"
          :repositories="repositories"
          :projects="projects"
          :install-url="installUrl"
          :guide="guide"
          @close="close"
          @discard="discard"
          @saved="saved"
        />
      </template>
    </ViewFrame>
  </div>
</template>

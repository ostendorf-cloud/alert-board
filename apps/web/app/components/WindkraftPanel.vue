<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { Target } from '@alert-board/api-client'
import { ChevronDown, CircleAlert, Plus } from '@lucide/vue'

// What the panel of a connected server shows: the automatic tasks, the way to disconnect and the
// projects.
const props = defineProps<{ server: WindkraftServer; projects: Target[]; severalServers: boolean }>()
const emit = defineEmits<{ saved: [server: string]; gone: [] }>()
const { t, locale } = useI18n()
const notify = useNotify()
const { deleteTarget } = useMutations()
const { allowed, query } = useAutomation()

const dirty = defineModel<boolean>('dirty', { required: true })
const listed = ref(false)
const adding = ref(false)
const left = ref(0)

/** Removing a project changes the settings on the server, so the form starts again from there. */
async function reload() {
  dirty.value = false
  if (allowed.value) await query.refetch()
}

/** The person agreed to lose the settings together with the server. */
function gone() {
  dirty.value = false
  emit('gone')
}

const removing = ref<Target | null>(null)
const removeOpen = computed({
  get: () => removing.value !== null,
  set: (open) => {
    if (!open) removing.value = null
  },
})
const unsaved = computed(() => (dirty.value ? [t('integrations.windkraft.unsaved')] : []))
async function remove() {
  const target = removing.value
  if (!target) return
  const last = props.server.projects.length === 1
  try {
    await deleteTarget.mutateAsync(target.id)
    notify.success(t('windkraft.removed'))
    if (last) gone()
    else await reload()
  } catch (error) {
    notify.failure(error)
  }
}

const disconnecting = ref(false)
const busy = ref(false)
const consequences = computed(() => {
  const names = props.server.projects.map((project) => project.project_name ?? '')
  const settings = query.data.value
  const holdsDefault = props.server.projects.some((project) => project.id === settings?.default_target_id)
  return [
    t('integrations.windkraft.disconnect.text', { names: new Intl.ListFormat(locale.value).format(names) }),
    ...(settings
      ? settings.enabled && holdsDefault
        ? [t('integrations.windkraft.disconnect.stops')]
        : []
      : [t('integrations.windkraft.disconnect.mayStop')]),
    t('integrations.windkraft.disconnect.sources'),
    ...unsaved.value,
  ].join(' ')
})
async function disconnect() {
  busy.value = true
  left.value = 0
  const all = props.server.projects
  const failed = await applyMembers(all, (id) => deleteTarget.mutateAsync(id))
  busy.value = false
  if (failed.length === 0) {
    notify.success(t('integrations.windkraft.disconnect.done'))
    gone()
    return
  }
  left.value = failed.length
  if (failed.length < all.length) await reload()
}

function saved(server: string) {
  adding.value = false
  emit('saved', server)
}
</script>

<template>
  <div>
    <UiAlert v-if="left" variant="destructive" role="alert" class="mt-6">
      <CircleAlert />
      <UiAlertDescription>
        {{ t('integrations.windkraft.disconnect.failed', { count: left }, left) }}
      </UiAlertDescription>
    </UiAlert>

    <WindkraftAutomation
      v-if="allowed"
      v-model:dirty="dirty"
      :projects="projects"
      :several-servers="severalServers"
    >
      <UiButton
        type="button"
        variant="outline"
        class="max-md:h-11"
        :disabled="busy"
        @click="disconnecting = true"
      >
        {{ t('integrations.windkraft.disconnect.action') }}
      </UiButton>
    </WindkraftAutomation>
    <template v-else>
      <p class="mt-6 text-sm text-muted-foreground">{{ t('integrations.windkraft.members') }}</p>
      <UiButton variant="outline" class="mt-4 max-md:h-11" :disabled="busy" @click="disconnecting = true">
        {{ t('integrations.windkraft.disconnect.action') }}
      </UiButton>
    </template>

    <UiCollapsible v-model:open="listed" class="mt-6 border-t">
      <UiCollapsibleTrigger as-child>
        <UiButton
          type="button"
          variant="ghost"
          class="group -mx-2 w-[calc(100%+1rem)] justify-between has-[>svg]:px-2 max-md:h-11"
        >
          {{ t('integrations.windkraft.list') }}
          <ChevronDown
            aria-hidden="true"
            class="text-muted-foreground group-data-[state=open]:rotate-180 motion-safe:transition-transform"
          />
        </UiButton>
      </UiCollapsibleTrigger>
      <UiCollapsibleContent class="flex flex-col gap-4">
        <ul class="divide-y">
          <li
            v-for="project in server.projects"
            :key="project.id"
            class="flex items-center justify-between gap-3 py-2"
          >
            <span class="min-w-0 text-sm font-semibold break-words">{{ project.project_name }}</span>
            <UiButton variant="ghost" size="sm" class="max-md:h-11" @click="removing = project">
              {{ t('integrations.remove') }} <span class="sr-only">{{ project.project_name }}</span>
            </UiButton>
          </li>
        </ul>
        <WindkraftProjectForm v-if="adding" :server="server.url" @saved="saved" />
        <UiButton v-else variant="outline" class="self-start max-md:h-11" @click="adding = true">
          <Plus aria-hidden="true" />
          {{ t('windkraft.add') }}
        </UiButton>
      </UiCollapsibleContent>
    </UiCollapsible>

    <ConfirmDialog
      v-model:open="removeOpen"
      :title="t('windkraft.removeTitle', { name: removing?.project_name ?? '' })"
      :description="[t('windkraft.removeText'), ...unsaved].join(' ')"
      :confirm-label="t('windkraft.remove')"
      @confirm="remove"
    />
    <ConfirmDialog
      v-model:open="disconnecting"
      :title="t('integrations.windkraft.disconnect.title', { host: server.host })"
      :description="consequences"
      :confirm-label="t('integrations.windkraft.disconnect.action')"
      @confirm="disconnect"
    />
  </div>
</template>

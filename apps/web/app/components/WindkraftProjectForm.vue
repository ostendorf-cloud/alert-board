<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'

// Connects a project, or replaces the token of a connected one. It lists the projects of the token
// first. The token is gone as soon as the form is.
const props = defineProps<{ server?: string }>()
const emit = defineEmits<{ saved: [server: string] }>()
const { t } = useI18n()
const notify = useNotify()
const { windkraftProjects, addWindkraftTarget } = useMutations()
const server = ref(props.server ?? '')
const token = ref('')
const project = ref('')
const options = ref<{ value: string; label: string }[]>([])
const failure = ref<unknown>(null)
const reason = computed(
  () => issueReasonKey(failure.value) ?? (failure.value ? errorMessageKey(failure.value) : undefined),
)
const busy = ref(false)
const empty = ref(false)
let revision = 0

function restart() {
  revision++
  options.value = []
  project.value = ''
  empty.value = false
  failure.value = null
}
watch([server, token], restart, { flush: 'sync' })
onBeforeUnmount(() => {
  token.value = ''
  restart()
})

async function submit() {
  if (busy.value) return
  const current = revision
  const credentials = { server_url: server.value.trim(), token: token.value.trim() }
  busy.value = true
  failure.value = null
  try {
    if (!project.value) {
      const { items } = await windkraftProjects(credentials)
      if (current !== revision) return
      options.value = items.map(({ id, name }) => ({ value: id, label: name }))
      project.value = items[0]?.id ?? ''
      empty.value = items.length === 0
    } else {
      const target = await addWindkraftTarget({ ...credentials, project_id: project.value })
      notify.success(t('windkraft.saved'))
      if (current !== revision) return
      token.value = ''
      emit('saved', target.server_url ?? credentials.server_url)
    }
  } catch (error) {
    if (current === revision) failure.value = error
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <form novalidate class="flex min-w-0 flex-col gap-4" @submit.prevent="submit">
    <p class="text-sm text-muted-foreground">{{ t('windkraft.hint') }}</p>
    <UiAlert v-if="reason" variant="destructive" role="alert">
      <CircleAlert />
      <UiAlertDescription>{{ t(reason) }}</UiAlertDescription>
    </UiAlert>
    <TextField v-model="server" :label="t('windkraft.server')" type="url" :maxlength="500" required />
    <TextField v-model="token" :label="t('windkraft.token')" type="password" :maxlength="200" required />
    <SelectField v-if="project" v-model="project" :options="options" :label="t('windkraft.project')" />
    <p v-if="empty" role="status" class="text-sm">{{ t('windkraft.empty') }}</p>
    <UiButton type="submit" class="self-start max-md:h-11" :disabled="busy">
      {{ project ? t('windkraft.save') : t('windkraft.list') }}
    </UiButton>
  </form>
</template>

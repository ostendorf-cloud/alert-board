<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
const notify = useNotify()
const { windkraftProjects, addWindkraftTarget } = useMutations()
const server = ref('')
const token = ref('')
const project = ref('')
const options = ref<{ value: string; label: string }[]>([])
const failure = ref<unknown>(null)
const reason = computed(() => issueReasonKey(failure.value))
const busy = ref(false)
const empty = ref(false)
let revision = 0

watch(
  [server, token, open],
  () => {
    revision++
    options.value = []
    project.value = ''
    empty.value = false
    failure.value = null
    if (!open.value) token.value = ''
  },
  { flush: 'sync' },
)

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
      await addWindkraftTarget({ ...credentials, project_id: project.value })
      if (current === revision) open.value = false
      notify.success(t('windkraft.saved'))
    }
  } catch (error) {
    if (current === revision) failure.value = error
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="t('windkraft.add')"
    :description="t('windkraft.hint')"
    :submit-label="project ? t('windkraft.save') : t('windkraft.list')"
    :busy="busy"
    :failure="reason ? null : failure"
    @submit="submit"
  >
    <p v-if="reason" role="alert" class="text-sm text-destructive">{{ t(reason) }}</p>
    <TextField v-model="server" :label="t('windkraft.server')" type="url" :maxlength="500" required />
    <TextField v-model="token" :label="t('windkraft.token')" type="password" :maxlength="200" required />
    <SelectField v-if="project" v-model="project" :options="options" :label="t('windkraft.project')" />
    <p v-if="empty" role="status">{{ t('windkraft.empty') }}</p>
  </FormDialog>
</template>

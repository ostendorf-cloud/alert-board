<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { AlertDetail, Target } from '@alert-board/api-client'

// Creates an issue from an alert. The text is built when the dialog opens and then belongs to the
// person: a live update of the alert changes nothing in it.
const props = defineProps<{
  alert: AlertDetail
  targets: Target[]
  kind: Target['kind']
  preferred?: string
}>()
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
const { dateTime } = useFormat()
const router = useRouter()
const localePath = useLocalePath()
const notify = useNotify()
const { createTicket } = useMutations()
const textId = useId()

const task = computed(() => props.kind === 'windkraft')
const limit = computed(() => (task.value ? 200 : maxIssueTitle))
const state = ref<'new' | 'backlog'>('new')
const form = reactive({ target: '', title: '', text: '' })
const options = ref<{ value: string; label: string }[]>([])
const titleError = ref<string>()
const failure = ref<unknown>(null)
/** Why ticket creation failed, in the language of the page. */
const reason = computed(() => issueReasonKey(failure.value))

watch(open, (value) => {
  if (!value) return
  const alert = props.alert
  options.value = props.targets.map((target) => ({
    value: target.id,
    label: target.repository ?? target.project_name + ' (' + target.server_url + ')',
  }))
  form.target =
    props.targets.find((target) => target.id === props.preferred)?.id ?? props.targets[0]?.id ?? ''
  state.value = 'new'
  form.title = issueTitle(alert.title, limit.value)
  const board = new URL(router.resolve(localePath(`/alerts/${alert.id}`)).href, window.location.origin)
  form.text = issueText(
    alert,
    {
      severity: t('alert.issue.words.severity'),
      severityValue: t(`severity.${alert.severity}`),
      source: t('alert.issue.words.source'),
      sourceKind: t(`sourceKind.${alert.source.kind}`),
      started: t('alert.issue.words.started'),
      ended: t('alert.issue.words.ended'),
      sourceLink: t('alert.issue.words.sourceLink'),
      boardLink: t('alert.issue.words.boardLink'),
      description: t('alert.issue.words.description'),
      labels: t('alert.issue.words.labels'),
      judgment: t('alert.issue.words.judgment'),
    },
    dateTime,
    board.href,
  )
  titleError.value = undefined
  failure.value = null
})

async function submit() {
  titleError.value = form.title.trim() ? undefined : messageKey('form.required')
  if (titleError.value) return
  failure.value = null
  try {
    const ticket = await createTicket.mutateAsync({
      alertId: props.alert.id,
      ticket: {
        target_id: form.target,
        title: form.title.trim(),
        body: form.text,
        ...(task.value ? { state: state.value } : {}),
      },
    })
    open.value = false
    notify.success(
      task.value
        ? t('windkraft.created', { number: ticket.number ?? 0 })
        : t('alert.issue.done', { name: `${ticket.repository}#${ticket.number}` }),
    )
  } catch (error) {
    failure.value = error
  }
}
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="task ? t('windkraft.create') : t('alert.issue.title')"
    :description="task ? t('windkraft.warning') : t('alert.issue.text')"
    :submit-label="task ? t('windkraft.create') : t('alert.issue.action')"
    :busy="createTicket.asyncStatus.value === 'loading'"
    :failure="task && reason ? null : failure"
    @submit="submit"
  >
    <p v-if="reason" :role="task ? 'alert' : undefined" class="text-sm break-words text-destructive">
      {{ t(reason) }}
    </p>
    <SelectField
      v-model="form.target"
      :label="task ? t('windkraft.project') : t('alert.issue.repository')"
      :options="options"
    />
    <UiRadioGroup v-if="task" v-model="state" :aria-label="t('windkraft.state')" class="flex flex-wrap gap-4">
      <label class="flex items-center gap-2"><UiRadioGroupItem value="new" />{{ t('windkraft.new') }}</label>
      <label class="flex items-center gap-2"
        ><UiRadioGroupItem value="backlog" />{{ t('windkraft.backlog') }}</label
      >
    </UiRadioGroup>
    <TextField
      v-model="form.title"
      :label="t('alert.issue.field.title')"
      :error="titleError"
      :maxlength="limit"
      required
    />
    <UiField>
      <UiFieldLabel :for="textId">{{ t('alert.issue.field.text') }}</UiFieldLabel>
      <UiTextarea :id="textId" v-model="form.text" :maxlength="60000" class="max-h-72 font-mono text-xs" />
    </UiField>
  </FormDialog>
</template>

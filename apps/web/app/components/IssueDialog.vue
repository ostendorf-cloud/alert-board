<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { ApiError, type AlertDetail, type Target } from '@alert-board/api-client'

// Creates an issue from an alert. The text is built when the dialog opens and then belongs to the
// person: a live update of the alert changes nothing in it.
const props = defineProps<{ alert: AlertDetail; targets: Target[]; preferred?: string }>()
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
const { dateTime } = useFormat()
const router = useRouter()
const localePath = useLocalePath()
const notify = useNotify()
const { createTicket } = useMutations()
const textId = useId()

const form = reactive({ target: '', title: '', text: '' })
const options = ref<{ value: string; label: string }[]>([])
const titleError = ref<string>()
const failure = ref<unknown>(null)
/** What GitHub refused, as the server says it. */
const reason = computed(() =>
  failure.value instanceof ApiError && failure.value.code === 'target_failed'
    ? failure.value.problem?.detail
    : undefined,
)

watch(open, (value) => {
  if (!value) return
  const alert = props.alert
  options.value = props.targets.map((target) => ({ value: target.id, label: target.repository }))
  form.target =
    props.targets.find((target) => target.id === props.preferred)?.id ?? props.targets[0]?.id ?? ''
  form.title = issueTitle(alert.title)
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
      ticket: { target_id: form.target, title: form.title.trim(), body: form.text },
    })
    open.value = false
    notify.success(t('alert.issue.done', { name: `${ticket.repository}#${ticket.number}` }))
  } catch (error) {
    failure.value = error
  }
}
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="t('alert.issue.title')"
    :description="t('alert.issue.text')"
    :submit-label="t('alert.issue.action')"
    :busy="createTicket.asyncStatus.value === 'loading'"
    :failure="failure"
    @submit="submit"
  >
    <p v-if="reason" class="text-sm break-words text-destructive">{{ reason }}</p>
    <SelectField v-model="form.target" :label="t('alert.issue.repository')" :options="options" />
    <TextField
      v-model="form.title"
      :label="t('alert.issue.field.title')"
      :error="titleError"
      :maxlength="256"
      required
    />
    <UiField>
      <UiFieldLabel :for="textId">{{ t('alert.issue.field.text') }}</UiFieldLabel>
      <UiTextarea :id="textId" v-model="form.text" :maxlength="60000" class="max-h-72 font-mono text-xs" />
    </UiField>
  </FormDialog>
</template>

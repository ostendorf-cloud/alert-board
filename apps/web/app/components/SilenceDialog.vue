<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
// Asks until when an alert is silenced, and silences it.
const props = defineProps<{ alertId: string; title: string }>()
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()
const { dateTime, duration } = useFormat()
const notify = useNotify()
const { silenceAlert } = useMutations()

const choice = ref<SilenceChoice>('1h')
const own = ref('')
const error = ref<string>()
const failure = ref<unknown>(null)
watch(open, (value) => {
  if (!value) return
  choice.value = '1h'
  own.value = ''
  error.value = undefined
  failure.value = null
})
watch([choice, own], () => (error.value = undefined))

const options = computed(() => [
  ...Object.entries(silenceDurations).map(([value, seconds]) => ({ value, label: duration(seconds) })),
  { value: 'custom', label: t('alert.silence.custom') },
])

async function submit() {
  const end = silenceEnd(choice.value, own.value, Date.now())
  if ('error' in end) {
    error.value = end.error
    return
  }
  failure.value = null
  try {
    await silenceAlert.mutateAsync({ id: props.alertId, until: end.until })
  } catch (cause) {
    // The dialog shows it and keeps the input.
    failure.value = cause
    return
  }
  open.value = false
  notify.success(t('alert.silence.done', { time: dateTime(end.until) }))
}
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="t('alert.silence.title', { title })"
    :description="t('alert.silence.text')"
    :submit-label="t('alert.silence.action')"
    :busy="silenceAlert.asyncStatus.value === 'loading'"
    :failure="failure"
    @submit="submit"
  >
    <SelectField v-model="choice" :label="t('alert.silence.duration')" :options="options" />
    <TextField
      v-if="choice === 'custom'"
      v-model="own"
      type="datetime-local"
      :label="t('alert.silence.until')"
      :hint="t('alert.silence.untilHint')"
      :error="error"
      required
    />
  </FormDialog>
</template>

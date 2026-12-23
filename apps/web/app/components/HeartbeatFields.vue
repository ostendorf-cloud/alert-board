<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
// The fields of a Heartbeat, the same when it is created and when it is changed.
defineProps<{
  errors: { name?: string; interval?: string; grace?: string }
  unitOptions: { value: string; label: string }[]
}>()
const form = defineModel<{
  name: string
  interval: string
  intervalUnit: string
  grace: string
  graceUnit: string
}>({ required: true })
const { t } = useI18n()
</script>

<template>
  <TextField
    v-model="form.name"
    :label="t('form.name')"
    :hint="t('heartbeats.field.nameHint')"
    :error="errors.name"
    :maxlength="80"
    required
  />
  <div class="grid grid-cols-[1fr_9rem] items-start gap-3">
    <TextField
      v-model="form.interval"
      :label="t('heartbeats.field.interval')"
      :hint="t('heartbeats.field.intervalHint')"
      :error="errors.interval"
      inputmode="numeric"
      required
    />
    <SelectField
      v-model="form.intervalUnit"
      :label="t('heartbeats.field.intervalUnit')"
      :options="unitOptions"
    />
  </div>
  <div class="grid grid-cols-[1fr_9rem] items-start gap-3">
    <TextField
      v-model="form.grace"
      :label="t('heartbeats.field.grace')"
      :hint="t('heartbeats.field.graceHint')"
      :error="errors.grace"
      inputmode="numeric"
      required
    />
    <SelectField v-model="form.graceUnit" :label="t('heartbeats.field.graceUnit')" :options="unitOptions" />
  </div>
</template>

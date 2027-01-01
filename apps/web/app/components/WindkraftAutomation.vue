<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { Schemas, Source } from '@alert-board/api-client'
defineProps<{ sources?: Source[] }>()
const { t } = useI18n()
const notify = useNotify()
const { allowed, query, save } = useAutomation()
const targets = useTargetsQuery()
const options = computed(() =>
  (targets.data.value?.projects ?? []).map((p) => ({
    value: p.id,
    label: p.project_name + ' · ' + p.server_url,
  })),
)
const draft = ref<Schemas['WindkraftAutomation']>()
const dirty = ref(false)
const busy = ref(false)
watch(
  query.data,
  (value) => {
    if (value && !dirty.value) draft.value = { ...value, overrides: [...value.overrides] }
  },
  { immediate: true },
)
const blocked = computed(() => draft.value?.overrides.some((r) => r.blocked))
function change(source: string, target: string) {
  if (draft.value) draft.value.overrides = routeChange(draft.value.overrides, source, target)
  dirty.value = true
}
async function submit() {
  if (!draft.value) return
  busy.value = true
  try {
    await save({
      ...draft.value,
      limit_reached: undefined,
      overrides: draft.value.overrides.map((r) => ({ source_id: r.source_id, target_id: r.target_id })),
    })
    dirty.value = false
    notify.success(t('automation.saved'))
  } catch (error) {
    notify.failure(error)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <section v-if="allowed" class="flex flex-col gap-3">
    <h2 class="font-semibold">{{ t('automation.title') }}</h2>
    <p v-if="query.error.value" role="alert">{{ t('automation.error') }}</p>
    <form
      v-else-if="draft"
      class="flex max-w-2xl flex-col gap-4 rounded-lg border bg-card p-4"
      @submit.prevent="submit"
      @change="dirty = true"
    >
      <p class="text-sm text-muted-foreground">{{ t('automation.disclosure') }}</p>
      <p v-if="query.data.value?.limit_reached" role="status">{{ t('automation.full') }}</p>
      <p v-if="blocked" role="alert">{{ t('automation.blocked') }}</p>
      <template v-if="sources">
        <SelectField
          v-for="source in sources"
          :key="source.id"
          :label="source.name"
          :model-value="
            draft.overrides.find((r) => r.source_id === source.id)?.blocked
              ? 'blocked'
              : (draft.overrides.find((r) => r.source_id === source.id)?.target_id ?? '')
          "
          :options="[
            { value: '', label: t('automation.inherit') },
            ...(draft.overrides.some((r) => r.source_id === source.id && r.blocked)
              ? [{ value: 'blocked', label: t('automation.removed') }]
              : []),
            ...options,
          ]"
          @update:model-value="change(source.id, $event)"
        />
      </template>
      <template v-else>
        <div class="flex items-center gap-3">
          <UiSwitch id="automatic-tasks" v-model="draft.enabled" @update:model-value="dirty = true" />
          <UiLabel for="automatic-tasks">{{ t('automation.enable') }}</UiLabel>
        </div>
        <SelectField
          :label="t('automation.project')"
          :model-value="draft.default_target_id ?? ''"
          :options="[{ value: '', label: t('automation.none') }, ...options]"
          @update:model-value="draft.default_target_id = $event || undefined"
        />
        <SelectField
          :label="t('windkraft.state')"
          :model-value="draft.state"
          :options="[
            { value: 'new', label: t('windkraft.new') },
            { value: 'backlog', label: t('windkraft.backlog') },
          ]"
          @update:model-value="draft.state = $event === 'new' ? 'new' : 'backlog'"
        />
        <UiField
          ><UiFieldLabel for="task-limit">{{ t('automation.cap') }}</UiFieldLabel
          ><UiInput
            id="task-limit"
            v-model.number="draft.daily_limit"
            type="number"
            min="1"
            max="2147483647"
            required
        /></UiField>
      </template>
      <UiButton
        class="self-start"
        type="submit"
        :disabled="busy || blocked || (draft.enabled && !draft.default_target_id)"
        >{{ t('automation.save') }}</UiButton
      >
    </form>
  </section>
</template>

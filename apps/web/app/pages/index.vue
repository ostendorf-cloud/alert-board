<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
useHead({ title: () => t('hello.title') })

// The name lives in the URL, so a reload and a shared link show the same greeting. The parameter
// is absent until somebody asks. `?name=` asks for the world.
const param = useQueryParam('name')
const query = useHelloQuery(param)

const draft = ref(param.value ?? '')
watch(param, (value) => {
  draft.value = value ?? ''
})

const status = computed<ViewStatus>(() => {
  if (param.value === null) return 'empty'
  return pickViewStatus(query.status.value, query.data.value ? 1 : 0)
})

function greet() {
  param.value = draft.value.trim()
}
</script>

<template>
  <ViewFrame
    :title="t('hello.title')"
    :status="status"
    :error="query.error.value"
    :empty-title="t('hello.empty.title')"
    :empty-text="t('hello.empty.text')"
    @retry="query.refetch()"
  >
    <template #filters>
      <form class="flex flex-wrap items-end gap-3" @submit.prevent="greet">
        <div class="flex flex-col gap-1.5">
          <UiLabel for="hello-name">{{ t('hello.name.label') }}</UiLabel>
          <UiInput id="hello-name" v-model="draft" maxlength="64" aria-describedby="hello-name-hint" />
          <p id="hello-name-hint" class="text-sm text-muted-foreground">{{ t('hello.name.hint') }}</p>
        </div>
        <UiButton type="submit">{{ t('hello.greet') }}</UiButton>
      </form>
    </template>
    <template #empty-action>
      <UiButton @click="param = ''">{{ t('hello.empty.action') }}</UiButton>
    </template>
    <UiCard>
      <UiCardHeader>
        <UiCardDescription>{{ t('hello.answer') }}</UiCardDescription>
        <p class="text-2xl font-semibold tracking-tight">{{ query.data.value?.message }}</p>
      </UiCardHeader>
    </UiCard>
  </ViewFrame>
</template>

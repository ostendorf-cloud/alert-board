<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { productName } from '../../shared/product'

import { CircleAlert, Plus } from '@lucide/vue'
import type { Channel, Language } from '@alert-board/api-client'

const { t, locale, locales } = useI18n()
const { dateTime } = useFormat()
const notify = useNotify()
const props = defineProps<{ active: boolean }>()

const query = useChannelsQuery()
const items = computed(() => query.data.value ?? [])
const status = useViewState(query, () => items.value.length)
const { createChannel, updateChannel, deleteChannel, testChannel } = useMutations()

const creating = ref(false)
const editing = ref<Channel | null>(null)
const form = reactive({ name: '', chat: '', token: '', language: 'en-US' as string })
const errors = reactive<{ name?: string; chat?: string; token?: string }>({})
const failure = ref<unknown>(null)

function reset(channel: Channel | null) {
  Object.assign(form, {
    name: channel?.name ?? '',
    chat: channel?.chat_id ?? '',
    token: '',
    language: channel?.language ?? locale.value,
  })
  Object.assign(errors, { name: undefined, chat: undefined, token: undefined })
  failure.value = null
}
function create() {
  reset(null)
  creating.value = true
}
function edit(channel: Channel) {
  reset(channel)
  editing.value = channel
}

function valid(needsToken: boolean): boolean {
  errors.name = form.name.trim() ? undefined : messageKey('form.required')
  errors.chat = form.chat.trim() ? undefined : messageKey('form.required')
  errors.token = !needsToken || form.token.trim() ? undefined : messageKey('form.required')
  return !errors.name && !errors.chat && !errors.token
}

async function submitCreate() {
  if (!valid(true)) return
  failure.value = null
  try {
    await createChannel.mutateAsync({
      name: form.name.trim(),
      chat_id: form.chat.trim(),
      bot_token: form.token.trim(),
      language: form.language as Language,
    })
    creating.value = false
    notify.success(t('channels.create.done'))
  } catch (error) {
    failure.value = error
  }
}

const unsaved = reactive<Record<string, Language | undefined>>({})
async function changeLanguage(channel: Channel, language: Language) {
  unsaved[channel.id] = language
  try {
    await updateChannel.mutateAsync({ id: channel.id, changes: { language } })
    unsaved[channel.id] = undefined
    notify.success(t('channels.edit.done'))
  } catch (error) {
    notify.failure(error)
  }
}

async function submitEdit() {
  const channel = editing.value
  if (!channel || !valid(false)) return
  failure.value = null
  try {
    await updateChannel.mutateAsync({
      id: channel.id,
      changes: {
        name: form.name.trim(),
        chat_id: form.chat.trim(),
        ...(form.token.trim() ? { bot_token: form.token.trim() } : {}),
      },
    })
    editing.value = null
    notify.success(t('channels.edit.done'))
  } catch (error) {
    failure.value = error
  }
}

async function test(channel: Channel) {
  try {
    await testChannel.mutateAsync(channel.id)
    notify.success(t('channels.test.done', { name: channel.name }))
  } catch (error) {
    notify.failure(error)
  }
}

const deleting = ref<Channel | null>(null)
async function remove() {
  const channel = deleting.value
  if (!channel) return
  try {
    await deleteChannel.mutateAsync(channel.id)
    notify.success(t('channels.delete.done'))
  } catch (error) {
    notify.failure(error)
  }
}

const deleteOpen = computed({
  get: () => deleting.value !== null,
  set: (open) => {
    if (!open) deleting.value = null
  },
})
const editOpen = computed({
  get: () => editing.value !== null,
  set: (open) => {
    if (!open) editing.value = null
  },
})
const languageOptions = computed(() =>
  locales.value.map((item) => ({ value: item.code as string, label: item.name ?? item.code })),
)
const languageName = (code: string) =>
  languageOptions.value.find((item) => item.value === code)?.label ?? code
watch(
  () => props.active,
  (active) => {
    if (!active) {
      creating.value = false
      editOpen.value = false
      deleteOpen.value = false
    }
  },
)
</script>

<template>
  <CustomSettingsCard :title="t('channels.title')" :description="t('channels.text')">
    <div class="flex justify-end">
      <UiButton class="max-md:h-11" @click="create">
        <Plus aria-hidden="true" />
        {{ t('channels.create.action') }}
      </UiButton>
    </div>
    <div class="grid min-w-0 gap-4">
      <ViewStates
        :status="status"
        :error="query.error.value"
        :empty-title="t('channels.empty.title')"
        :empty-text="t('channels.empty.text', { productName })"
        @retry="query.refetch()"
      >
        <template #empty-action>
          <UiButton @click="create">{{ t('channels.create.action') }}</UiButton>
        </template>

        <ul class="divide-y">
          <li v-for="channel in items" :key="channel.id" class="flex flex-col gap-3 py-2">
            <CustomSettingsRow>
              <div class="min-w-0">
                <h3 class="font-semibold break-words">{{ channel.name }}</h3>
                <p class="text-sm break-words text-muted-foreground">
                  {{
                    t('channels.summary', { chat: channel.chat_id, language: languageName(channel.language) })
                  }}
                </p>
              </div>
              <template #control>
                <UiButton variant="outline" size="sm" class="max-md:h-11" @click="test(channel)">
                  {{ t('channels.test.action') }} <span class="sr-only">{{ channel.name }}</span>
                </UiButton>
                <UiButton variant="outline" size="sm" class="max-md:h-11" @click="edit(channel)">
                  {{ t('actions.edit') }} <span class="sr-only">{{ channel.name }}</span>
                </UiButton>
                <UiButton variant="ghost" size="sm" class="max-md:h-11" @click="deleting = channel">
                  {{ t('actions.delete') }} <span class="sr-only">{{ channel.name }}</span>
                </UiButton>
              </template>
            </CustomSettingsRow>
            <CustomSettingsRow>
              {{ t('channels.field.language') }}
              <template #control>
                <UiNativeSelect
                  :aria-label="t('channels.languageFor', { name: channel.name })"
                  :model-value="unsaved[channel.id] ?? channel.language"
                  :disabled="updateChannel.asyncStatus.value === 'loading'"
                  @update:model-value="changeLanguage(channel, $event as Language)"
                >
                  <UiNativeSelectOption
                    v-for="option in languageOptions"
                    :key="option.value"
                    :value="option.value"
                    >{{ option.label }}</UiNativeSelectOption
                  >
                </UiNativeSelect>
                <UiButton
                  v-if="unsaved[channel.id] && updateChannel.asyncStatus.value !== 'loading'"
                  @click="changeLanguage(channel, unsaved[channel.id]!)"
                  >{{ t('states.error.retry') }}</UiButton
                >
              </template>
            </CustomSettingsRow>
            <UiAlert v-if="channel.last_error" variant="destructive">
              <CircleAlert />
              <UiAlertDescription>
                {{
                  t('channels.lastError', {
                    time: channel.last_error_at ? dateTime(channel.last_error_at) : '',
                  })
                }}
                <span class="break-words">{{ channel.last_error }}</span>
              </UiAlertDescription>
            </UiAlert>
          </li>
        </ul>
      </ViewStates>
      <FormDialog
        v-model:open="creating"
        :title="t('channels.create.title')"
        :description="t('channels.create.text')"
        :submit-label="t('channels.create.action')"
        :failure="failure"
        :busy="createChannel.asyncStatus.value === 'loading'"
        @submit="submitCreate"
      >
        <TextField
          v-model="form.name"
          :label="t('form.name')"
          :hint="t('channels.field.nameHint')"
          :error="errors.name"
          :maxlength="80"
          required
        />
        <TextField
          v-model="form.token"
          type="password"
          :label="t('channels.field.token')"
          :hint="t('channels.field.tokenHint')"
          :error="errors.token"
          :maxlength="128"
          required
        />
        <TextField
          v-model="form.chat"
          :label="t('channels.field.chat')"
          :hint="t('channels.field.chatHint')"
          :error="errors.chat"
          :maxlength="64"
          required
        />
        <SelectField
          v-model="form.language"
          :label="t('channels.field.language')"
          :hint="t('channels.field.languageHint')"
          :options="languageOptions"
        />
      </FormDialog>
      <FormDialog
        v-model:open="editOpen"
        :title="t('channels.edit.title')"
        :description="t('channels.edit.text')"
        :submit-label="t('actions.save')"
        :failure="failure"
        :busy="updateChannel.asyncStatus.value === 'loading'"
        @submit="submitEdit"
      >
        <TextField
          v-model="form.name"
          :label="t('form.name')"
          :error="errors.name"
          :maxlength="80"
          required
        />
        <TextField
          v-model="form.token"
          type="password"
          :label="t('channels.field.token')"
          :hint="t('channels.field.tokenKeep')"
          :maxlength="128"
        />
        <TextField
          v-model="form.chat"
          :label="t('channels.field.chat')"
          :hint="t('channels.field.chatHint')"
          :error="errors.chat"
          :maxlength="64"
          required
        />
      </FormDialog>
      <ConfirmDialog
        v-model:open="deleteOpen"
        :title="t('channels.delete.title', { name: deleting?.name ?? '' })"
        :description="t('channels.delete.text')"
        :confirm-label="t('channels.delete.action')"
        @confirm="remove"
      /></div
  ></CustomSettingsCard>
</template>

<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { Plus } from '@lucide/vue'
import type { Token, TokenSecret } from '@alert-board/api-client'

const { t } = useI18n()
const { dateTime } = useFormat()
const notify = useNotify()
const session = useSessionStore()
const { $settings } = useNuxtApp()
const props = defineProps<{ active: boolean }>()

const query = useTokensQuery()
const items = computed(() => query.data.value ?? [])
const status = useViewState(query, () => items.value.length)
const { createToken, revokeToken } = useMutations()

const creating = ref(false)
const name = ref('')
const scope = ref<Token['scope']>('read')
const scopes = computed(() =>
  (['read', 'judge', 'manage'] as const).map((value) => ({ value, label: t(`tokens.scope.${value}`) })),
)
const nameError = ref<string>()
const failure = ref<unknown>(null)
const secret = ref<TokenSecret | null>(null)
const exampleLabel = computed(() =>
  secret.value?.token.scope === 'manage' ? t('tokens.secret.manageExample') : t('tokens.secret.example'),
)

function create() {
  name.value = ''
  scope.value = 'read'
  nameError.value = undefined
  failure.value = null
  creating.value = true
}

async function submit() {
  nameError.value = name.value.trim() ? undefined : messageKey('form.required')
  if (nameError.value) return
  failure.value = null
  try {
    const created = await createToken.mutateAsync({ name: name.value.trim(), scope: scope.value })
    creating.value = false
    secret.value = created
  } catch (error) {
    failure.value = error
  }
}

const revoking = ref<Token | null>(null)
async function revoke() {
  const token = revoking.value
  if (!token) return
  try {
    await revokeToken.mutateAsync(token.id)
    notify.success(t('tokens.revoke.done'))
  } catch (error) {
    notify.failure(error)
  }
}

const revokeOpen = computed({
  get: () => revoking.value !== null,
  set: (open) => {
    if (!open) revoking.value = null
  },
})
const secretOpen = computed({
  get: () => props.active && secret.value !== null,
  set: (open) => {
    if (!open) secret.value = null
  },
})
watch(
  () => props.active,
  (active) => {
    if (!active) {
      creating.value = false
      secretOpen.value = false
      revokeOpen.value = false
    }
  },
)
</script>

<template>
  <CustomSettingsCard :title="t('tokens.title')" :description="t('tokens.text')">
    <div class="flex justify-end">
      <UiButton class="max-md:h-11" @click="create">
        <Plus aria-hidden="true" />
        {{ t('tokens.create.action') }}
      </UiButton>
    </div>
    <div class="grid min-w-0 gap-4">
      <ViewStates
        :status="status"
        :error="query.error.value"
        :empty-title="t('tokens.empty.title')"
        :empty-text="t('tokens.empty.text')"
        @retry="query.refetch()"
      >
        <template #empty-action>
          <UiButton @click="create">{{ t('tokens.create.action') }}</UiButton>
        </template>

        <ul class="divide-y">
          <li v-for="token in items" :key="token.id" class="py-2">
            <CustomSettingsRow>
              <div class="min-w-0">
                <h3 class="font-semibold break-words">{{ token.name }}</h3>
                <p class="text-sm">{{ t(`tokens.scope.${token.scope}`) }}</p>
                <p class="text-sm text-muted-foreground">
                  {{ t('tokens.created', { time: dateTime(token.created_at) }) }}
                </p>
                <p class="text-sm text-muted-foreground">
                  {{
                    token.last_used_at
                      ? t('tokens.lastUsed', { time: dateTime(token.last_used_at) })
                      : t('tokens.neverUsed')
                  }}
                </p>
              </div>
              <template #control
                ><UiBadge v-if="token.revoked_at" variant="secondary">
                  {{ t('tokens.revoked', { time: dateTime(token.revoked_at) }) }}
                </UiBadge>
                <UiButton v-else variant="outline" size="sm" class="max-md:h-11" @click="revoking = token">
                  {{ t('tokens.revoke.action') }} <span class="sr-only">{{ token.name }}</span>
                </UiButton></template
              ></CustomSettingsRow
            >
          </li>
        </ul>
      </ViewStates>
      <FormDialog
        v-model:open="creating"
        :title="t('tokens.create.title')"
        :description="t('tokens.create.text')"
        :submit-label="t('tokens.create.action')"
        :failure="failure"
        :busy="createToken.asyncStatus.value === 'loading'"
        @submit="submit"
      >
        <TextField
          v-model="name"
          :label="t('form.name')"
          :hint="t('tokens.create.nameHint')"
          :error="nameError"
          :maxlength="80"
          required
        />
        <SelectField
          v-model="scope"
          :label="t('tokens.scope.label')"
          :options="scopes"
          :hint="t('tokens.scope.hint')"
        />
      </FormDialog>
      <SecretDialog
        v-model:open="secretOpen"
        :title="t('tokens.secret.title', { name: secret?.token.name ?? '' })"
        :description="t('tokens.secret.once')"
      >
        <template v-if="secret">
          <CopyBlock :label="t('tokens.secret.value')" :value="secret.value" />
          <CopyBlock
            :label="exampleLabel"
            :value="
              curlExample($settings.api_url, session.organization?.id ?? '', secret.value, secret.token.scope)
            "
          />
        </template>
      </SecretDialog>
      <ConfirmDialog
        v-model:open="revokeOpen"
        :title="t('tokens.revoke.title', { name: revoking?.name ?? '' })"
        :description="t('tokens.revoke.text')"
        :confirm-label="t('tokens.revoke.action')"
        @confirm="revoke"
      /></div
  ></CustomSettingsCard>
</template>

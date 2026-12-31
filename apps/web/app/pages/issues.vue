<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { CircleAlert, CircleCheck, ExternalLink, Plus } from '@lucide/vue'
import type { Target } from '@alert-board/api-client'

const { t, locale } = useI18n()
const route = useRoute()
const notify = useNotify()
useHead({ title: () => t('issues.title') })

const query = useTargetsQuery()
const items = computed(() => query.data.value?.repositories ?? [])
const projects = computed(() => query.data.value?.projects ?? [])
const addingProject = ref(false)
const installUrl = computed(() => query.data.value?.installUrl ?? null)
const setUp = computed(() => installUrl.value !== null)

const status = useViewState(query, () => items.value.length)
const { addGitHubTarget, deleteTarget } = useMutations()

// What GitHub came back with is in the address.
const added = computed(() => route.query.added === '1')
const failures: Record<string, string> = {
  denied: messageKey('issues.failure.denied'),
  not_available: messageKey('issues.failure.notAvailable'),
  failed: messageKey('issues.failure.failed'),
}
const failed = computed(() => failures[String(route.query.error ?? '')])

const guide = computed(
  () => `https://docs.alert-board.dev${locale.value === 'de-DE' ? '/de-DE' : ''}/guides/create-github-issues`,
)

const adding = ref(false)
const repository = ref('')
const error = ref<string>()
const failure = ref<unknown>(null)
function add() {
  repository.value = ''
  error.value = undefined
  failure.value = null
  adding.value = true
}

async function submit() {
  const value = repository.value.trim()
  error.value = /^[\w-]+\/[\w.-]+$/.test(value) ? undefined : messageKey('issues.add.invalid')
  if (error.value) return
  failure.value = null
  try {
    const { authorize_url } = await addGitHubTarget.mutateAsync({
      repository: value,
      locale: locale.value === 'de-DE' ? 'de-DE' : 'en-US',
    })
    window.location.assign(authorize_url)
  } catch (cause) {
    failure.value = cause
  }
}

const deleting = ref<Target | null>(null)
async function remove() {
  const target = deleting.value
  if (!target) return
  try {
    await deleteTarget.mutateAsync(target.id)
    notify.success(target.kind === 'windkraft' ? t('windkraft.removed') : t('issues.delete.done'))
  } catch (cause) {
    notify.failure(cause)
  }
}
const deleteOpen = computed({
  get: () => deleting.value !== null,
  set: (open) => {
    if (!open) deleting.value = null
  },
})
</script>

<template>
  <div class="flex flex-col gap-4">
    <UiAlert v-if="added" role="status">
      <CircleCheck />
      <UiAlertDescription>{{ t('issues.added') }}</UiAlertDescription>
    </UiAlert>
    <UiAlert v-else-if="failed" variant="destructive" role="alert">
      <CircleAlert />
      <UiAlertDescription>{{ t(failed) }}</UiAlertDescription>
    </UiAlert>

    <ViewFrame
      :title="t('issues.title')"
      :description="t('issues.text')"
      :status="status"
      :error="query.error.value"
      :empty-title="setUp ? t('issues.empty.title') : t('issues.notSetUp.title')"
      :empty-text="setUp ? t('issues.empty.text') : t('issues.notSetUp.text')"
      @retry="query.refetch()"
    >
      <template v-if="setUp" #filters>
        <UiButton class="max-md:h-11" @click="add">
          <Plus aria-hidden="true" />
          {{ t('issues.add.action') }}
        </UiButton>
      </template>
      <template #empty-action>
        <div v-if="setUp" class="flex flex-wrap justify-center gap-2">
          <UiButton @click="add">{{ t('issues.add.action') }}</UiButton>
          <UiButton as-child variant="outline">
            <a :href="installUrl!" target="_blank" rel="noopener noreferrer">
              {{ t('issues.install') }}
              <ExternalLink aria-hidden="true" />
              <span class="sr-only">{{ t('legal.newTab') }}</span>
            </a>
          </UiButton>
        </div>
        <UiButton v-else as-child>
          <a :href="guide" target="_blank" rel="noopener noreferrer">
            {{ t('issues.notSetUp.guide') }}
            <ExternalLink aria-hidden="true" />
            <span class="sr-only">{{ t('legal.newTab') }}</span>
          </a>
        </UiButton>
      </template>

      <p v-if="installUrl" class="text-sm text-muted-foreground">
        {{ t('issues.installHint') }}
        <a
          :href="installUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          >{{ t('issues.install') }}<span class="sr-only"> {{ t('legal.newTab') }}</span></a
        >
      </p>
      <p v-else class="text-sm text-muted-foreground">{{ t('issues.notSetUp.text') }}</p>
      <ul class="divide-y rounded-lg border bg-card">
        <li v-for="target in items" :key="target.id" class="flex flex-wrap items-center gap-6 p-4">
          <h2 class="min-w-0 font-semibold break-all">{{ target.repository }}</h2>
          <UiButton variant="ghost" size="sm" class="max-md:h-11" @click="deleting = target">
            {{ t('actions.delete') }} <span class="sr-only">{{ target.repository }}</span>
          </UiButton>
        </li>
      </ul>

      <template #after>
        <section v-if="status !== 'loading' && status !== 'error'" class="flex flex-col gap-3">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="font-semibold">{{ t('windkraft.projects') }}</h2>
            <UiButton class="max-md:h-11" @click="addingProject = true"
              ><Plus aria-hidden="true" />{{ t('windkraft.add') }}</UiButton
            >
          </div>
          <p v-if="!projects.length" class="text-sm text-muted-foreground">{{ t('windkraft.hint') }}</p>
          <ul v-else class="divide-y rounded-lg border bg-card">
            <li
              v-for="target in projects"
              :key="target.id"
              class="flex flex-wrap items-center justify-between gap-3 p-4"
            >
              <div class="min-w-0 break-all">
                <h3 class="font-semibold">{{ target.project_name }}</h3>
                <p class="text-sm text-muted-foreground">{{ target.server_url }}</p>
              </div>
              <UiButton variant="ghost" size="sm" class="max-md:h-11" @click="deleting = target"
                >{{ t('actions.delete') }} <span class="sr-only">{{ target.project_name }}</span></UiButton
              >
            </li>
          </ul>
        </section>
      </template>
      <template #dialogs>
        <WindkraftTargetDialog v-model:open="addingProject" />
        <FormDialog
          v-model:open="adding"
          :title="t('issues.add.title')"
          :description="t('issues.add.text')"
          :submit-label="t('issues.add.submit')"
          :failure="failure"
          :busy="addGitHubTarget.asyncStatus.value === 'loading'"
          @submit="submit"
        >
          <TextField
            v-model="repository"
            :label="t('issues.add.field')"
            :hint="t('issues.add.hint')"
            :error="error"
            :maxlength="140"
            required
          />
        </FormDialog>
        <ConfirmDialog
          v-model:open="deleteOpen"
          :title="
            deleting?.kind === 'windkraft'
              ? t('windkraft.removeTitle', { name: deleting.project_name ?? '' })
              : t('issues.delete.title', { name: deleting?.repository ?? '' })
          "
          :description="deleting?.kind === 'windkraft' ? t('windkraft.removeText') : t('issues.delete.text')"
          :confirm-label="deleting?.kind === 'windkraft' ? t('windkraft.remove') : t('issues.delete.action')"
          @confirm="remove"
        />
      </template>
    </ViewFrame>
  </div>
</template>

<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { Target } from '@alert-board/api-client'
import { CircleAlert, ExternalLink } from '@lucide/vue'

// What the panel of GitHub shows: the repositories and the form that adds one. Without a GitHub App
// on the server, repositories that are there can still be removed.
defineProps<{ repositories: Target[]; installUrl: string | null; guide: string }>()
const { t, locale } = useI18n()
const notify = useNotify()
const { addGitHubTarget, deleteTarget } = useMutations()

const form = useTemplateRef('form')
const repository = ref('')
const error = ref<string>()
const failure = ref<unknown>(null)
const busy = computed(() => addGitHubTarget.asyncStatus.value === 'loading')

async function submit() {
  const value = repository.value.trim()
  error.value = /^[\w-]+\/[\w.-]+$/.test(value) ? undefined : messageKey('integrations.github.add.invalid')
  if (error.value) {
    await nextTick()
    form.value?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
    return
  }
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

const removing = ref<Target | null>(null)
const removeOpen = computed({
  get: () => removing.value !== null,
  set: (open) => {
    if (!open) removing.value = null
  },
})
async function remove() {
  const target = removing.value
  if (!target) return
  try {
    await deleteTarget.mutateAsync(target.id)
    notify.success(t('integrations.github.remove.done'))
  } catch (cause) {
    notify.failure(cause)
  }
}
</script>

<template>
  <div class="mt-6 flex flex-col gap-6">
    <section v-if="repositories.length">
      <h3 class="mb-1 text-base font-semibold">{{ t('integrations.github.list') }}</h3>
      <ul class="divide-y border-t">
        <li
          v-for="target in repositories"
          :key="target.id"
          class="flex items-center justify-between gap-3 py-2"
        >
          <span class="min-w-0 text-sm font-semibold break-all">{{ target.repository }}</span>
          <UiButton variant="ghost" size="sm" class="max-md:h-11" @click="removing = target">
            {{ t('integrations.remove') }} <span class="sr-only">{{ target.repository }}</span>
          </UiButton>
        </li>
      </ul>
    </section>

    <section v-if="installUrl" class="flex flex-col gap-4">
      <h3 class="text-base font-semibold">{{ t('integrations.github.add.action') }}</h3>
      <form ref="form" novalidate class="flex flex-col gap-4" @submit.prevent="submit">
        <p class="text-sm text-muted-foreground">{{ t('integrations.github.add.text') }}</p>
        <UiAlert v-if="failure" variant="destructive" role="alert">
          <CircleAlert />
          <UiAlertDescription>{{ t(errorMessageKey(failure)) }}</UiAlertDescription>
        </UiAlert>
        <TextField
          v-model="repository"
          :label="t('integrations.github.add.field')"
          :hint="t('integrations.github.add.hint')"
          :error="error"
          :maxlength="140"
          required
        />
        <UiButton type="submit" class="self-start max-md:h-11" :disabled="busy">
          {{ t('integrations.github.add.submit') }}
        </UiButton>
      </form>
      <p class="text-sm text-muted-foreground">
        {{ t('integrations.github.installHint') }}
        <a
          :href="installUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          >{{ t('integrations.github.install') }}<span class="sr-only"> {{ t('legal.newTab') }}</span></a
        >
      </p>
    </section>
    <section v-else class="flex flex-col items-start gap-4">
      <p class="text-sm text-muted-foreground">{{ t('integrations.github.notSetUp') }}</p>
      <UiButton as-child variant="outline" class="max-md:h-11">
        <a :href="guide" target="_blank" rel="noopener noreferrer">
          {{ t('integrations.github.guide') }}
          <ExternalLink aria-hidden="true" />
          <span class="sr-only">{{ t('legal.newTab') }}</span>
        </a>
      </UiButton>
    </section>

    <ConfirmDialog
      v-model:open="removeOpen"
      :title="t('integrations.github.remove.title', { name: removing?.repository ?? '' })"
      :description="t('integrations.github.remove.text')"
      :confirm-label="t('integrations.github.remove.action')"
      @confirm="remove"
    />
  </div>
</template>

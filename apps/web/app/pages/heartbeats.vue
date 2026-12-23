<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { Plus } from '@lucide/vue'
import type { Heartbeat, HeartbeatSecret } from '@alert-board/api-client'

const { t } = useI18n()
const { dateTime, relative, duration } = useFormat()
const now = useNow()
const notify = useNotify()
useHead({ title: () => t('heartbeats.title') })

const query = useHeartbeatsQuery()
const items = computed(() => query.data.value ?? [])
const status = useViewState(query, () => items.value.length)
const { createHeartbeat, updateHeartbeat, deleteHeartbeat, replaceHeartbeatToken } = useMutations()

const creating = ref(false)
const editing = ref<Heartbeat | null>(null)
const form = reactive({
  name: '',
  interval: '5',
  intervalUnit: 'minutes' as string,
  grace: '5',
  graceUnit: 'minutes' as string,
})
const errors = reactive<{ name?: string; interval?: string; grace?: string }>({})
const failure = ref<unknown>(null)
const secret = ref<HeartbeatSecret | null>(null)

function reset(heartbeat: Heartbeat | null) {
  const interval = splitDuration(heartbeat?.interval_seconds ?? 300)
  const grace = splitDuration(heartbeat?.grace_seconds ?? 300)
  Object.assign(form, {
    name: heartbeat?.name ?? '',
    interval: String(interval.value),
    intervalUnit: interval.unit,
    grace: String(grace.value),
    graceUnit: grace.unit,
  })
  Object.assign(errors, { name: undefined, interval: undefined, grace: undefined })
  failure.value = null
}

function create() {
  reset(null)
  creating.value = true
}

function edit(heartbeat: Heartbeat) {
  reset(heartbeat)
  editing.value = heartbeat
}

/** The fields of the form for the API, or null when one of them is wrong. */
function values() {
  const interval = toSeconds(form.interval, form.intervalUnit as DurationUnit)
  const grace = toSeconds(form.grace, form.graceUnit as DurationUnit)
  errors.name = form.name.trim() ? undefined : messageKey('form.required')
  errors.interval =
    interval !== null && interval >= 30 && interval <= 2678400
      ? undefined
      : messageKey('heartbeats.field.intervalRange')
  errors.grace = grace !== null && grace <= 604800 ? undefined : messageKey('heartbeats.field.graceRange')
  if (errors.name || errors.interval || errors.grace) return null
  return { name: form.name.trim(), interval_seconds: interval!, grace_seconds: grace! }
}

async function submitCreate() {
  const input = values()
  if (!input) return
  failure.value = null
  try {
    const created = await createHeartbeat.mutateAsync(input)
    creating.value = false
    secret.value = created
  } catch (error) {
    failure.value = error
  }
}

async function submitEdit() {
  const heartbeat = editing.value
  const changes = values()
  if (!heartbeat || !changes) return
  failure.value = null
  try {
    await updateHeartbeat.mutateAsync({ id: heartbeat.id, changes })
    editing.value = null
    notify.success(t('heartbeats.edit.done'))
  } catch (error) {
    failure.value = error
  }
}

async function setPaused(heartbeat: Heartbeat, paused: boolean) {
  try {
    await updateHeartbeat.mutateAsync({ id: heartbeat.id, changes: { paused } })
    notify.success(t(paused ? 'heartbeats.pause.done' : 'heartbeats.resume.done', { name: heartbeat.name }))
  } catch (error) {
    notify.failure(error)
  }
}

const confirm = ref<{ type: 'delete' | 'token' | 'pause'; heartbeat: Heartbeat } | null>(null)
async function confirmed() {
  const request = confirm.value
  if (!request) return
  try {
    if (request.type === 'delete') {
      await deleteHeartbeat.mutateAsync(request.heartbeat.id)
      notify.success(t('heartbeats.delete.done'))
    } else if (request.type === 'token') {
      secret.value = await replaceHeartbeatToken.mutateAsync(request.heartbeat.id)
    } else {
      await setPaused(request.heartbeat, true)
    }
  } catch (error) {
    notify.failure(error)
  }
}
const confirmTexts = computed(() => {
  const type = confirm.value?.type ?? 'delete'
  const name = confirm.value?.heartbeat.name ?? ''
  return {
    title: t(`heartbeats.${type}.title`, { name }),
    text: t(`heartbeats.${type}.text`),
    action: t(`heartbeats.${type}.action`),
  }
})

const confirmOpen = computed({
  get: () => confirm.value !== null,
  set: (open) => {
    if (!open) confirm.value = null
  },
})
const editOpen = computed({
  get: () => editing.value !== null,
  set: (open) => {
    if (!open) editing.value = null
  },
})
const secretOpen = computed({
  get: () => secret.value !== null,
  set: (open) => {
    if (!open) secret.value = null
  },
})
const unitOptions = computed(() => durationUnits.map((value) => ({ value, label: t(`unit.${value}`) })))
</script>

<template>
  <ViewFrame
    :title="t('heartbeats.title')"
    :description="t('heartbeats.text')"
    :status="status"
    :error="query.error.value"
    :empty-title="t('heartbeats.empty.title')"
    :empty-text="t('heartbeats.empty.text')"
    @retry="query.refetch()"
  >
    <template #filters>
      <UiButton class="max-md:h-11" @click="create">
        <Plus aria-hidden="true" />
        {{ t('heartbeats.create.action') }}
      </UiButton>
    </template>
    <template #empty-action>
      <UiButton @click="create">{{ t('heartbeats.create.action') }}</UiButton>
    </template>

    <ul class="divide-y rounded-lg border bg-card">
      <li v-for="heartbeat in items" :key="heartbeat.id" class="flex flex-col gap-3 p-4">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <h2 class="font-semibold break-words">{{ heartbeat.name }}</h2>
            <HeartbeatStateLabel :state="heartbeat.state" />
          </div>
          <div class="flex flex-wrap gap-2">
            <UiButton variant="outline" size="sm" class="max-md:h-11" @click="edit(heartbeat)">
              {{ t('actions.edit') }} <span class="sr-only">{{ heartbeat.name }}</span>
            </UiButton>
            <UiButton
              variant="outline"
              size="sm"
              class="max-md:h-11"
              @click="
                heartbeat.state === 'paused'
                  ? setPaused(heartbeat, false)
                  : (confirm = { type: 'pause', heartbeat })
              "
            >
              {{
                heartbeat.state === 'paused' ? t('heartbeats.resume.action') : t('heartbeats.pause.action')
              }}
              <span class="sr-only">{{ heartbeat.name }}</span>
            </UiButton>
            <UiButton
              variant="outline"
              size="sm"
              class="max-md:h-11"
              @click="confirm = { type: 'token', heartbeat }"
            >
              {{ t('heartbeats.token.action') }} <span class="sr-only">{{ heartbeat.name }}</span>
            </UiButton>
            <UiButton
              variant="ghost"
              size="sm"
              class="max-md:h-11"
              @click="confirm = { type: 'delete', heartbeat }"
            >
              {{ t('actions.delete') }} <span class="sr-only">{{ heartbeat.name }}</span>
            </UiButton>
          </div>
        </div>
        <dl class="grid grid-cols-2 gap-x-4 gap-y-2 text-sm tabular-nums sm:grid-cols-4">
          <div>
            <dt class="text-muted-foreground">{{ t('heartbeats.field.interval') }}</dt>
            <dd>{{ duration(heartbeat.interval_seconds) }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('heartbeats.field.grace') }}</dt>
            <dd>{{ duration(heartbeat.grace_seconds) }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('heartbeats.lastPing') }}</dt>
            <dd>
              <time
                v-if="heartbeat.last_ping_at"
                :datetime="heartbeat.last_ping_at"
                :title="dateTime(heartbeat.last_ping_at)"
                >{{ relative(heartbeat.last_ping_at, now) }}</time
              >
              <template v-else>{{ t('heartbeats.never') }}</template>
            </dd>
          </div>
          <div v-if="heartbeat.state === 'up' && heartbeat.deadline_at">
            <dt class="text-muted-foreground">{{ t('heartbeats.deadline') }}</dt>
            <dd>
              <time :datetime="heartbeat.deadline_at" :title="dateTime(heartbeat.deadline_at)">{{
                relative(heartbeat.deadline_at, now)
              }}</time>
            </dd>
          </div>
        </dl>
      </li>
    </ul>

    <template #dialogs>
      <FormDialog
        v-model:open="creating"
        :title="t('heartbeats.create.title')"
        :description="t('heartbeats.create.text')"
        :submit-label="t('heartbeats.create.action')"
        :failure="failure"
        :busy="createHeartbeat.asyncStatus.value === 'loading'"
        @submit="submitCreate"
      >
        <HeartbeatFields v-model="form" :errors="errors" :unit-options="unitOptions" />
      </FormDialog>
      <FormDialog
        v-model:open="editOpen"
        :title="t('heartbeats.edit.title')"
        :description="t('heartbeats.edit.text')"
        :submit-label="t('actions.save')"
        :failure="failure"
        :busy="updateHeartbeat.asyncStatus.value === 'loading'"
        @submit="submitEdit"
      >
        <HeartbeatFields v-model="form" :errors="errors" :unit-options="unitOptions" />
      </FormDialog>
      <SecretDialog
        v-model:open="secretOpen"
        :title="t('heartbeats.setup.title', { name: secret?.heartbeat.name ?? '' })"
        :description="t('heartbeats.setup.once')"
      >
        <HeartbeatSetup v-if="secret" :ping-url="secret.ping_url" />
      </SecretDialog>
      <ConfirmDialog
        v-model:open="confirmOpen"
        :title="confirmTexts.title"
        :description="confirmTexts.text"
        :confirm-label="confirmTexts.action"
        :destructive="confirm?.type !== 'pause'"
        @confirm="confirmed"
      />
    </template>
  </ViewFrame>
</template>

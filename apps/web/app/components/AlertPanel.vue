<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { Alert } from '@alert-board/api-client'
import { ExternalLink } from '@lucide/vue'

const props = defineProps<{
  members: Alert[]
  refresh: (remaining?: Alert[]) => Promise<Alert[]>
  judged: boolean
}>()
const { t } = useI18n()
const route = useRoute()
const localePath = useLocalePath()
const boardQuery = computed(() => filterQuery(parseFilters(route.query)))
const { dateTime, relative, ago } = useFormat()
const now = useNow()
const notify = useNotify()

const id = computed(() => String((route.params as { id?: string }).id ?? ''))
const query = useAlertQuery(id)
const alert = computed(() => query.data.value)
useHead({ title: () => alert.value?.title ?? t('alert.title') })

/** When an open alert started, or an ended one ended. */
const since = computed(
  () => (alert.value?.state !== 'open' && alert.value?.ended_at) || (alert.value?.started_at ?? ''),
)
const status = computed(() => pickViewStatus(query.status.value, alert.value ? 1 : 0))
const link = computed(() => safeLink(alert.value?.link))
const labels = computed(() =>
  Object.entries(alert.value?.labels ?? {}).sort(([a], [b]) => a.localeCompare(b)),
)

const { resolveAlert, acknowledgeAlert, removeAcknowledgment, endSilence } = useMutations()
const silencing = ref(false)
/** Sends a change that can be undone and says what happened. */
async function change(mutate: (id: string) => Promise<unknown>, done: string) {
  try {
    await mutate(id.value)
    notify.success(t(done))
  } catch (error) {
    notify.failure(error)
  }
}

const unacknowledge = () => change(removeAcknowledgment.mutateAsync, 'alert.acknowledge.removed')
const unsilence = () => change(endSilence.mutateAsync, 'alert.silence.ended')

const targetsQuery = useTargetsQuery()
const kind = ref<'github' | 'windkraft'>('github')
const offered = computed(() => {
  const targets = targetsQuery.data.value
  return alert.value && targets
    ? offeredTargets(alert.value, targets.installUrl ? targets.items : targets.projects, now.value)
    : []
})
const reporting = ref(false)
const preferred = ref<string>()
function report(targetId?: string, destination: 'github' | 'windkraft' = 'github') {
  kind.value = offered.value.find((target) => target.id === targetId)?.kind ?? destination
  preferred.value = targetId
  reporting.value = true
}

const confirming = ref(false)
const busy = ref(false)
const { silenceAlert } = useMutations()
const session = useSessionStore()
const frozen = shallowRef<Alert[]>([])
const failed = shallowRef<Alert[]>([])
const changed = ref(false)
type Action = 'resolve' | 'acknowledge' | 'silence'
const retry = shallowRef<{ action: Action; until?: string }>()
function choose(action: Action) {
  frozen.value = [...props.members]
  failed.value = []
  changed.value = false
  if (action === 'resolve') confirming.value = true
  else if (action === 'silence') silencing.value = true
  else void submit(action)
}
async function submitSilence(until: string) {
  if (frozen.value.length) return submit('silence', until)
  if (!alert.value || alert.value.state === 'open' || busy.value) return false
  busy.value = true
  try {
    await silenceAlert.mutateAsync({ id: id.value, until })
    return true
  } finally {
    busy.value = false
  }
}
function eligible(list: Alert[], action: Action) {
  return list.filter((a) => action !== 'acknowledge' || !a.acknowledged_at)
}
async function submit(action: Action, until?: string, again = false) {
  if (busy.value) return false
  busy.value = true
  const org = session.organization?.id
  const intended = again ? failed.value : eligible(frozen.value, action)
  try {
    const targets = await props.refresh(again ? intended : undefined)
    if (
      !org ||
      session.organization?.id !== org ||
      !targets.length ||
      snapshot(targets) !== snapshot(again ? intended : frozen.value)
    ) {
      changed.value = true
      failed.value = []
      return false
    }
    failed.value = await applyMembers(intended, (item) =>
      action === 'silence'
        ? silenceAlert.mutateAsync({ id: item, until: until! })
        : action === 'resolve'
          ? resolveAlert.mutateAsync(item)
          : acknowledgeAlert.mutateAsync(item),
    )
    retry.value = { action, until }
    await props.refresh()
    if (failed.value.length) return false
    if (action !== 'silence')
      notify.success(action === 'resolve' ? t('alert.resolve.done') : t('alert.acknowledge.done'))
    return true
  } catch (error) {
    notify.failure(error)
    return false
  } finally {
    busy.value = false
  }
}
const unmarked = computed(() => eligible(props.members, 'acknowledge').length)
function count(n: number) {
  return props.members.length > 1 ? ' (' + n + ')' : ''
}
</script>
<template>
  <UiSheetHeader class="flex-row items-center gap-3 p-0 pr-7">
    <SeverityBadge v-if="alert" :severity="alert.severity" compact />
    <div class="min-w-0">
      <UiSheetTitle as="h1" tabindex="-1" class="text-lg leading-snug wrap-anywhere outline-none">{{
        alert?.title ?? t('alert.title')
      }}</UiSheetTitle>
      <UiSheetDescription>{{
        alert
          ? t(`severity.${alert.severity}`) + ' · ' + t(`alertState.${alert.state}`) + ' · ' + ago(since, now)
          : t('states.loading')
      }}</UiSheetDescription>
    </div>
  </UiSheetHeader>
  <ViewStates
    :status="status"
    :error="query.error.value"
    :empty-title="t('alert.title')"
    :empty-text="t('errors.code.notFound')"
    @retry="query.refetch()"
  >
    <template v-if="alert">
      <JudgmentList v-if="alert.judgments.length" :alert="alert" />
      <p v-else-if="judged && alert.state === 'open'">{{ t('board.absent') }}</p>
      <div class="flex flex-wrap gap-2">
        <template v-if="alert.state === 'open'">
          <UiButton
            v-if="members.length && alert.acknowledged_at"
            variant="outline"
            class="max-md:h-11"
            @click="unacknowledge"
          >
            {{ t('alert.acknowledge.remove') }}
          </UiButton>
          <UiButton v-if="unmarked" :disabled="busy" class="max-md:h-11" @click="choose('acknowledge')">
            {{ t('alert.acknowledge.action') + count(unmarked) }}
          </UiButton>
        </template>
        <UiButton
          v-if="members.length || alert.state !== 'open'"
          variant="outline"
          class="max-md:h-11"
          :disabled="busy"
          @click="choose('silence')"
        >
          {{
            alert.silenced_until
              ? t('alert.silence.change') + count(members.length)
              : t('alert.silence.action') + count(members.length)
          }}
        </UiButton>
        <UiButton
          v-if="(members.length || alert.state !== 'open') && alert.silenced_until"
          variant="outline"
          class="max-md:h-11"
          @click="unsilence"
        >
          {{ t('alert.silence.end') }}
        </UiButton>
        <UiButton
          v-if="members.length"
          :disabled="busy"
          variant="outline"
          class="max-md:h-11"
          @click="choose('resolve')"
        >
          {{ t('alert.resolve.action') + count(members.length) }}
        </UiButton>
      </div>
      <p v-if="changed" role="alert">{{ t('board.changed') }}</p>
      <div v-if="failed.length && retry" role="alert" class="wrap-anywhere">
        {{ t('board.failed', { names: failed.map((a) => a.title).join(', ') }) }}
        <UiButton :disabled="busy" @click="submit(retry.action, retry.until, true)"
          >{{ t('states.error.retry') }} ({{ failed.length }})</UiButton
        >
      </div>
      <section v-if="members.length > 1" class="border-t pt-4">
        <h2 class="font-semibold">{{ t('board.affected') }}</h2>
        <NuxtLink
          v-for="member in members"
          :key="member.id"
          :to="localePath({ path: '/alerts/' + member.id, query: boardQuery })"
          class="flex justify-between gap-2 border-b py-3 last:border-b-0 last:pb-0 text-sm wrap-anywhere"
          ><span>{{ member.title }}</span
          ><span class="shrink-0 text-muted-foreground"
            >{{ relative(member.started_at, now) }} ›</span
          ></NuxtLink
        >
      </section>
      <section class="flex flex-col gap-3 border-t pt-4 text-sm">
        <h2 class="text-base font-semibold">{{ t('board.message') }}</h2>
        <p v-if="alert.description" class="text-muted-foreground wrap-anywhere whitespace-pre-line">
          {{ alert.description }}
        </p>

        <dl
          class="grid gap-x-3 gap-y-2 tabular-nums grid-cols-[7rem_minmax(0,1fr)] sm:grid-cols-[9.375rem_minmax(0,1fr)]"
        >
          <dt class="text-muted-foreground">{{ t('board.filter.source') }}</dt>
          <dd class="wrap-anywhere">{{ alert.source.name }}</dd>
          <dt class="text-muted-foreground">{{ t('alert.lastSeen') }}</dt>
          <dd>{{ dateTime(alert.last_seen_at) }} ({{ relative(alert.last_seen_at, now) }})</dd>
          <dt class="text-muted-foreground">{{ t('alert.started') }}</dt>
          <dd>{{ dateTime(alert.started_at) }}</dd>
          <template v-if="alert.ended_at">
            <dt class="text-muted-foreground">{{ t('alert.ended') }}</dt>
            <dd>{{ dateTime(alert.ended_at) }}</dd>
          </template>
          <template v-if="alert.acknowledged_at">
            <dt class="text-muted-foreground">{{ t('alert.acknowledged') }}</dt>
            <dd>{{ dateTime(alert.acknowledged_at) }}</dd>
          </template>
          <template v-if="alert.silenced_until">
            <dt class="text-muted-foreground">{{ t('alert.silencedUntil') }}</dt>
            <dd>{{ dateTime(alert.silenced_until) }}</dd>
          </template>
        </dl>
        <p v-if="alert.link">
          <a
            v-if="link"
            :href="link"
            target="_blank"
            rel="noopener noreferrer nofollow"
            class="inline-flex items-center gap-1.5 rounded-sm break-all text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          >
            {{ t('alert.link') }}
            <ExternalLink class="size-4 shrink-0" aria-hidden="true" />
            <span class="sr-only">{{ t('legal.newTab') }}</span>
          </a>
          <span v-else class="break-all text-muted-foreground">{{ alert.link }}</span>
        </p>
      </section>

      <details v-if="labels.length > 0" class="border-t pt-4" aria-labelledby="alert-labels">
        <summary id="alert-labels" class="mb-2 text-sm font-semibold text-muted-foreground">
          {{ t('alert.labels') }} ({{ labels.length }})
        </summary>
        <dl class="divide-y rounded-lg border font-mono text-xs">
          <div v-for="[name, value] in labels" :key="name" class="flex flex-col gap-1 p-3">
            <dt class="break-all text-muted-foreground">{{ name }}</dt>
            <dd class="min-w-0 break-all">{{ value }}</dd>
          </div>
        </dl>
      </details>
      <!-- The sheet hides direct button children to replace its built-in close button. -->
      <div v-if="offered.length > 0" class="flex flex-wrap gap-2">
        <UiButton
          v-if="offered.some((target) => target.kind === 'github')"
          variant="outline"
          class="max-md:h-11"
          @click="report()"
        >
          {{ t('alert.issue.action') }}
        </UiButton>
        <UiButton
          v-if="offered.some((target) => target.kind === 'windkraft')"
          variant="outline"
          class="max-md:h-11"
          @click="report(undefined, 'windkraft')"
        >
          {{ t('windkraft.create') }}
        </UiButton>
      </div>
      <TicketList v-if="alert.tickets.length > 0" :alert="alert" :offered="offered" @again="report" />

      <details>
        <summary id="alert-history" class="mb-2 text-sm font-semibold text-muted-foreground">
          {{ t('alert.history.title') }}
        </summary>
        <ol class="divide-y rounded-lg border text-sm tabular-nums">
          <li
            v-for="episode in alert.episodes"
            :key="episode.id"
            class="flex flex-wrap justify-between gap-2 p-3"
          >
            <span>
              {{ dateTime(episode.started_at) }}
              <template v-if="episode.ended_at">
                {{ t('alert.history.until', { time: dateTime(episode.ended_at) }) }}
              </template>
            </span>
            <span class="text-muted-foreground">
              {{ episode.ending ? t(`ending.${episode.ending}`) : t('alert.history.running') }}
            </span>
          </li>
        </ol>
      </details>
      <IssueDialog
        v-if="alert"
        v-model:open="reporting"
        :alert="alert"
        :kind="kind"
        :targets="offered.filter((target) => target.kind === kind)"
        :preferred="preferred"
      />
      <SilenceDialog
        v-model:open="silencing"
        :busy="busy"
        :submit-group="submitSilence"
        :title="(alert?.title ?? '') + count(frozen.length)"
      />
      <ConfirmDialog
        v-model:open="confirming"
        :title="t('alert.resolve.title', { title: (alert?.title ?? '') + count(frozen.length) })"
        :description="t('alert.resolve.text')"
        :confirm-label="t('alert.resolve.action')"
        :destructive="false"
        @confirm="submit('resolve')"
      />
    </template>
  </ViewStates>
</template>

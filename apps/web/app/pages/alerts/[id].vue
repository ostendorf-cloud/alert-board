<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { ArrowLeft, ExternalLink } from '@lucide/vue'

const { t } = useI18n()
const route = useRoute()
const localePath = useLocalePath()
const boardQuery = computed(() => filterQuery(parseFilters(route.query)))
const { dateTime, relative } = useFormat()
const now = useNow()
const notify = useNotify()

const id = computed(() => String((route.params as { id?: string }).id ?? ''))
const query = useAlertQuery(id)
const alert = computed(() => query.data.value)
useHead({ title: () => alert.value?.title ?? t('alert.title') })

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
const acknowledge = () => change(acknowledgeAlert.mutateAsync, 'alert.acknowledge.done')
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
async function resolve() {
  try {
    await resolveAlert.mutateAsync(id.value)
    notify.success(t('alert.resolve.done'))
  } catch (error) {
    notify.failure(error)
  }
}
</script>

<template>
  <ViewFrame
    kind="split"
    :title="alert?.title ?? t('alert.title')"
    :status="status"
    :error="query.error.value"
    :empty-title="t('alert.title')"
    :empty-text="t('errors.code.notFound')"
    @retry="query.refetch()"
  >
    <template #back>
      <div>
        <UiButton as-child variant="ghost" size="sm" class="-ml-2 max-md:h-11">
          <NuxtLink :to="localePath({ path: '/', query: boardQuery })">
            <ArrowLeft aria-hidden="true" />
            {{ t('alert.back') }}
          </NuxtLink>
        </UiButton>
      </div>
    </template>
    <template v-if="alert" #filters>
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
        >{{ t('windkraft.create') }}</UiButton
      >
      <template v-if="alert.state === 'open'">
        <UiButton v-if="alert.acknowledged_at" variant="outline" class="max-md:h-11" @click="unacknowledge">
          {{ t('alert.acknowledge.remove') }}
        </UiButton>
        <UiButton v-else variant="outline" class="max-md:h-11" @click="acknowledge">
          {{ t('alert.acknowledge.action') }}
        </UiButton>
      </template>
      <UiButton variant="outline" class="max-md:h-11" @click="silencing = true">
        {{ alert.silenced_until ? t('alert.silence.change') : t('alert.silence.action') }}
      </UiButton>
      <UiButton v-if="alert.silenced_until" variant="outline" class="max-md:h-11" @click="unsilence">
        {{ t('alert.silence.end') }}
      </UiButton>
      <UiButton
        v-if="alert.state === 'open'"
        variant="outline"
        class="max-md:h-11"
        @click="confirming = true"
      >
        {{ t('alert.resolve.action') }}
      </UiButton>
    </template>

    <template v-if="alert">
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
        <SeverityBadge :severity="alert.severity" />
        <UiBadge variant="outline">{{ t(`alertState.${alert.state}`) }}</UiBadge>
        <span class="text-sm text-muted-foreground">
          {{ alert.source.name }}, {{ t(`sourceKind.${alert.source.kind}`) }}
        </span>
      </div>
      <p v-if="alert.description" class="wrap-anywhere whitespace-pre-line">
        {{ alert.description }}
      </p>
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

      <JudgmentList v-if="alert.judgments.length > 0" :alert="alert" />

      <TicketList v-if="alert.tickets.length > 0" :alert="alert" :offered="offered" @again="report" />

      <section aria-labelledby="alert-history">
        <h2 id="alert-history" class="mb-2 font-semibold">{{ t('alert.history.title') }}</h2>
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
      </section>
    </template>

    <template v-if="alert" #aside
      ><aside class="grid gap-6">
        <dl class="grid gap-x-6 gap-y-2 text-sm tabular-nums grid-cols-[auto_minmax(0,1fr)]">
          <dt class="text-muted-foreground">{{ t('alert.started') }}</dt>
          <dd>{{ dateTime(alert.started_at) }}</dd>
          <template v-if="alert.ended_at">
            <dt class="text-muted-foreground">{{ t('alert.ended') }}</dt>
            <dd>{{ dateTime(alert.ended_at) }}</dd>
          </template>
          <dt class="text-muted-foreground">{{ t('alert.lastSeen') }}</dt>
          <dd>{{ dateTime(alert.last_seen_at) }} ({{ relative(alert.last_seen_at, now) }})</dd>
          <template v-if="alert.acknowledged_at">
            <dt class="text-muted-foreground">{{ t('alert.acknowledged') }}</dt>
            <dd>{{ dateTime(alert.acknowledged_at) }}</dd>
          </template>
          <template v-if="alert.silenced_until">
            <dt class="text-muted-foreground">{{ t('alert.silencedUntil') }}</dt>
            <dd>{{ dateTime(alert.silenced_until) }}</dd>
          </template>
        </dl>

        <section v-if="labels.length > 0" aria-labelledby="alert-labels">
          <h2 id="alert-labels" class="mb-2 font-semibold">{{ t('alert.labels') }}</h2>
          <dl class="divide-y rounded-lg border font-mono text-xs">
            <div v-for="[name, value] in labels" :key="name" class="flex flex-col gap-1 p-3">
              <dt class="break-all text-muted-foreground">{{ name }}</dt>
              <dd class="min-w-0 break-all">{{ value }}</dd>
            </div>
          </dl>
        </section>
      </aside></template
    >
    <template #dialogs>
      <IssueDialog
        v-if="alert"
        v-model:open="reporting"
        :alert="alert"
        :kind="kind"
        :targets="offered.filter((target) => target.kind === kind)"
        :preferred="preferred"
      />
      <SilenceDialog v-model:open="silencing" :alert-id="id" :title="alert?.title ?? ''" />
      <ConfirmDialog
        v-model:open="confirming"
        :title="t('alert.resolve.title', { title: alert?.title ?? '' })"
        :description="t('alert.resolve.text')"
        :confirm-label="t('alert.resolve.action')"
        :destructive="false"
        @confirm="resolve"
      />
    </template>
  </ViewFrame>
</template>

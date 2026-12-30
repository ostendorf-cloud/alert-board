<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { alertStates, severities, type AlertState, type Severity } from '@alert-board/api-client'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const localePath = useLocalePath()
const { dateTime, relative } = useFormat()
const now = useNow()
useHead({ title: () => t('board.title') })

// The filters live in the address, so a reload and a shared link show the same board.
const filters = computed(() => parseFilters(route.query))
const boardQuery = computed(() => filterQuery(filters.value))
function change(part: Partial<BoardFilters>) {
  void router.replace({ query: filterQuery({ ...filters.value, ...part }) })
}
const state = computed({
  get: () => filters.value.state as string,
  set: (value: string) => change({ state: value as AlertState }),
})
const severity = computed({
  get: () => filters.value.severity ?? '',
  set: (value: string) => change({ severity: (value || null) as Severity | null }),
})
const source = computed({
  get: () => filters.value.source ?? '',
  set: (value: string) => change({ source: value || null }),
})

const alerts = useAlertsQuery(filters)
const sources = useSourcesQuery()
const heartbeats = useHeartbeatsQuery()

const groups = computed(() => groupBySource(alerts.data.value?.items ?? []))
const count = computed(() => alerts.data.value?.items.length ?? 0)
const hasSenders = computed(
  () => (sources.data.value?.length ?? 0) + (heartbeats.data.value?.length ?? 0) > 0,
)

// An empty board needs the sources and Heartbeats too: it says whether anything could report.
const status = computed<ViewStatus>(() => {
  const main = pickViewStatus(alerts.status.value, count.value)
  if (main !== 'empty') return main
  const others = [sources.status.value, heartbeats.status.value]
  if (others.includes('pending')) return 'loading'
  if (others.includes('error')) return 'error'
  return 'empty'
})
const error = computed(() => alerts.error.value ?? sources.error.value ?? heartbeats.error.value)

function retry() {
  void alerts.refetch()
  void sources.refetch()
  void heartbeats.refetch()
}

const emptyTitle = computed(() => {
  if (isFiltered(filters.value)) return t('board.empty.filtered.title')
  return hasSenders.value ? t('board.empty.quiet.title') : t('board.empty.none.title')
})
const emptyText = computed(() => {
  if (isFiltered(filters.value)) return t('board.empty.filtered.text')
  return hasSenders.value ? t('board.empty.quiet.text') : t('board.empty.none.text')
})

const stateOptions = computed(() => alertStates.map((value) => ({ value, label: t(`alertState.${value}`) })))
const severityOptions = computed(() => [
  { value: '', label: t('board.filter.allSeverities') },
  ...severities.map((value) => ({ value, label: t(`severity.${value}`) })),
])
const sourceOptions = computed(() => [
  { value: '', label: t('board.filter.allSources') },
  ...[...(sources.data.value ?? []), ...(heartbeats.data.value ?? [])].map((item) => ({
    value: item.id,
    label: item.name,
  })),
])
</script>

<template>
  <ViewFrame
    :title="t('board.title')"
    :status="status"
    :error="error"
    :empty-title="emptyTitle"
    :empty-text="emptyText"
    @retry="retry"
  >
    <template #filters>
      <div class="grid w-full grid-cols-2 gap-3 sm:flex sm:w-auto">
        <SelectField v-model="state" :label="t('board.filter.state')" :options="stateOptions" />
        <SelectField v-model="severity" :label="t('board.filter.severity')" :options="severityOptions" />
        <SelectField
          v-model="source"
          class="col-span-2"
          :label="t('board.filter.source')"
          :options="sourceOptions"
        />
      </div>
    </template>

    <template #empty-action>
      <div class="flex w-full flex-col items-center gap-4">
        <ul v-if="hasSenders && !isFiltered(filters)" class="w-full divide-y rounded-md border text-left">
          <li
            v-for="item in sources.data.value"
            :key="item.id"
            class="flex flex-wrap justify-between gap-2 p-3"
          >
            <span class="min-w-0 font-medium wrap-anywhere">{{ item.name }}</span>
            <span class="text-muted-foreground">
              <template v-if="item.last_delivery_at">
                {{ t('board.empty.lastDelivery') }}
                <time :datetime="item.last_delivery_at" :title="dateTime(item.last_delivery_at)">{{
                  relative(item.last_delivery_at, now)
                }}</time>
              </template>
              <template v-else>{{ t('board.empty.neverDelivered') }}</template>
            </span>
          </li>
          <li
            v-for="item in heartbeats.data.value"
            :key="item.id"
            class="flex flex-wrap justify-between gap-2 p-3"
          >
            <span class="font-medium break-words">{{ item.name }}</span>
            <span class="text-muted-foreground">
              <template v-if="item.state === 'paused'">{{ t('heartbeatState.paused') }}</template>
              <template v-else-if="item.last_ping_at">
                {{ t('board.empty.lastPing') }}
                <time :datetime="item.last_ping_at" :title="dateTime(item.last_ping_at)">{{
                  relative(item.last_ping_at, now)
                }}</time>
              </template>
              <template v-else>{{ t('board.empty.neverPinged') }}</template>
            </span>
          </li>
        </ul>
        <UiButton v-if="isFiltered(filters)" variant="outline" @click="router.replace({ query: {} })">
          {{ t('board.empty.filtered.action') }}
        </UiButton>
        <UiButton v-else-if="!hasSenders" as-child>
          <NuxtLink :to="localePath({ path: '/sources', query: { new: '1' } })">
            {{ t('sources.create.action') }}
          </NuxtLink>
        </UiButton>
      </div>
    </template>

    <div class="flex flex-col gap-6">
      <p v-if="alerts.data.value?.more" class="text-sm text-muted-foreground">
        {{ t('board.truncated', { count }) }}
      </p>
      <section v-for="group in groups" :key="group.source.id" :aria-labelledby="`group-${group.source.id}`">
        <h2 :id="`group-${group.source.id}`" class="mb-2 flex flex-wrap items-baseline gap-x-2 font-semibold">
          <span class="min-w-0 wrap-anywhere">{{ group.source.name }}</span>
          <span class="text-sm font-normal text-muted-foreground">
            {{ t(`sourceKind.${group.source.kind}`) }}
          </span>
        </h2>
        <ul class="divide-y overflow-hidden rounded-lg border bg-card">
          <AlertRow
            v-for="alert in group.alerts"
            :key="alert.id"
            :alert="alert"
            :now="now"
            :board-query="boardQuery"
          />
        </ul>
      </section>
    </div>
  </ViewFrame>
</template>

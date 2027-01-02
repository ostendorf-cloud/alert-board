<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { alertStates, severities, type Alert, type AlertState, type Severity } from '@alert-board/api-client'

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
// The button goes away with the empty view, so the focus moves to the heading.
async function clearFilters() {
  await router.replace({ query: {} })
  focusHeading()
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

const pages = ref(useBoardPosition().value.pages)
const alerts = useAlertsQuery(filters, pages)
const sorting = useSortingQuery()
const sources = useSourcesQuery()
const heartbeats = useHeartbeatsQuery()

const groups = computed(() =>
  projectAlerts(alerts.data.value?.items ?? [], filters.value, !!sorting.data.value),
)
// Without judgments, neither the count of causes nor an empty judgment means anything.
const judged = computed(() => usesJudgments(alerts.data.value?.items ?? [], !!sorting.data.value))
const count = computed(() =>
  groups.value.reduce((n, g) => n + g.rows.reduce((sum, row) => sum + row.length, 0), 0),
)
const attention = computed(() => groups.value.find((g) => g.key === 'attention')?.rows.length ?? 0)
const openId = computed(() => (route.params as { id?: string }).id)
const members = computed(() =>
  alerts.status.value === 'success' && sorting.status.value === 'success'
    ? (groups.value
        .flatMap((g) => g.rows)
        .find((row) => row.some((a) => a.id === openId.value && a.state === 'open')) ?? [])
    : [],
)
async function refresh(remaining?: Alert[]) {
  await Promise.all([alerts.refetch(), sorting.refetch()])
  if (remaining && sorting.status.value === 'success' && alerts.status.value === 'success') {
    const visible = groups.value.flatMap((g) => g.rows.flat())
    return remaining.flatMap((item) => visible.filter((a) => a.id === item.id))
  }
  return members.value
}
const search = computed({ get: () => filters.value.q ?? '', set: (q: string) => change({ q }) })
const hasSenders = computed(
  () => (sources.data.value?.length ?? 0) + (heartbeats.data.value?.length ?? 0) > 0,
)

// An empty board needs the sources and Heartbeats too: it says whether anything could report.
const status = computed<ViewStatus>(() => {
  if (sorting.status.value === 'error') return 'error'
  if (sorting.status.value === 'pending') return 'loading'
  const main = pickViewStatus(alerts.status.value, count.value)
  if (main !== 'empty') return main
  const others = [sources.status.value, heartbeats.status.value]
  if (others.includes('pending')) return 'loading'
  if (others.includes('error')) return 'error'
  return 'empty'
})
if (!('id' in route.params)) useRestoreBoard(status)
const error = computed(
  () => sorting.error.value ?? alerts.error.value ?? sources.error.value ?? heartbeats.error.value,
)

function retry() {
  void sorting.refetch()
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
    filter-row
    :title="t('board.title')"
    :description="
      filters.state === 'open' && alerts.status.value === 'success' && sorting.status.value === 'success'
        ? judged
          ? t('board.total', { count, attention })
          : t('board.open', { count })
        : undefined
    "
    :status="status"
    :error="error"
    :empty-title="emptyTitle"
    :empty-text="emptyText"
    @retry="retry"
  >
    <template #filters>
      <div
        class="grid w-full min-w-0 [&_[data-slot=native-select-wrapper]]:max-w-full grid-cols-2 gap-3 lg:grid-cols-[minmax(12rem,2fr)_auto_auto_minmax(8rem,1fr)] lg:items-end"
      >
        <UiInput
          v-model="search"
          type="search"
          class="col-span-2 lg:col-span-1"
          :aria-label="t('board.search')"
          :placeholder="t('board.search')"
        />
        <SelectField v-model="state" compact :label="t('board.filter.state')" :options="stateOptions" />
        <SelectField
          v-model="severity"
          compact
          :label="t('board.filter.severity')"
          :options="severityOptions"
        />
        <SelectField
          v-model="source"
          compact
          class="col-span-2 lg:col-span-1"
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
        <UiButton v-if="isFiltered(filters)" variant="outline" @click="clearFilters">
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
      <section v-for="group in groups" :key="group.key" :aria-labelledby="'group-' + group.key">
        <component
          :is="group.key === 'irrelevant' ? 'details' : 'div'"
          :open="(group.key === 'irrelevant' && group.rows.flat().some((a) => a.id === openId)) || undefined"
        >
          <component
            :is="group.key === 'irrelevant' ? 'summary' : 'h2'"
            :id="'group-' + group.key"
            class="mb-2 font-semibold"
            :class="{ 'text-muted-foreground': group.key === 'irrelevant' }"
            >{{ t(`board.groups.${group.key}`) }}
            <span class="ml-2 font-normal text-muted-foreground">{{ group.rows.length }}</span></component
          >
          <ul class="divide-y overflow-hidden rounded-xl border bg-card">
            <AlertRow
              v-for="row in group.rows"
              :key="row[0]!.id"
              :members="row"
              :alert="row[0]!"
              :now="now"
              :judged="judged"
              :board-query="boardQuery"
              :pages="pages"
            />
          </ul>
        </component>
      </section>
    </div>
    <template #dialogs>
      <UiButton v-if="alerts.data.value?.more" variant="outline" @click="pages += 5">{{
        t('board.more')
      }}</UiButton>
      <slot :members="members" :refresh="refresh" :judged="judged" />
    </template>
  </ViewFrame>
</template>

<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
defineProps<{
  filterRow?: boolean
  kind?: 'full' | 'split'
  title: string
  description?: string
  status: ViewStatus
  error?: unknown
  emptyTitle?: string
  emptyText?: string
}>()

const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <CustomPageFrame :kind="kind ?? 'full'" :aria-busy="status === 'loading'">
    <template #header>
      <slot name="back" />
      <header class="flex flex-wrap items-end justify-between gap-4">
        <div class="flex min-w-0 max-w-2xl flex-col gap-1">
          <h1 tabindex="-1" class="text-xl font-semibold outline-none">{{ title }}</h1>
          <p v-if="description" class="text-sm text-muted-foreground">{{ description }}</p>
        </div>
        <div
          v-if="$slots.filters"
          class="flex min-w-0 flex-wrap items-end gap-3"
          :class="{ 'w-full': filterRow }"
        >
          <slot name="filters" />
        </div>
      </header>
    </template>
    <template v-if="$slots.aside" #aside><slot name="aside" /></template>
    <div class="flex min-w-0 flex-col gap-6">
      <ViewStates
        :status="status"
        :error="error"
        :empty-title="emptyTitle"
        :empty-text="emptyText"
        @retry="emit('retry')"
      >
        <template v-if="$slots['empty-action']" #empty-action><slot name="empty-action" /></template>
        <slot />
      </ViewStates>
      <!-- Dialogs of the view. They are always there: a button in the empty state opens one too. -->
      <slot name="dialogs" />
    </div>
  </CustomPageFrame>
</template>

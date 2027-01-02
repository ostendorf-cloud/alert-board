<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { CircleAlert, RefreshCw } from '@lucide/vue'

const props = defineProps<{
  status: ViewStatus
  error?: unknown
  /** A view that is never empty needs no texts for it. */
  emptyTitle?: string
  emptyText?: string
}>()

const emit = defineEmits<{ retry: [] }>()
const { t } = useI18n()

const errorText = computed(() => t(errorMessageKey(props.error)))
</script>

<template>
  <div v-if="status === 'loading'" role="status" class="flex flex-col gap-3">
    <span class="sr-only">{{ t('states.loading') }}</span>
    <UiSkeleton v-for="n in 3" :key="n" class="h-16" />
  </div>

  <UiAlert v-else-if="status === 'error'" variant="destructive" role="alert">
    <CircleAlert />
    <UiAlertTitle>{{ t('states.error.title') }}</UiAlertTitle>
    <UiAlertDescription>
      <p>{{ errorText }}</p>
      <UiButton variant="outline" size="sm" class="mt-3" @click="emit('retry')">
        <RefreshCw />
        {{ t('states.error.retry') }}
      </UiButton>
    </UiAlertDescription>
  </UiAlert>

  <UiEmpty v-else-if="status === 'empty'" class="border border-dashed">
    <UiEmptyHeader>
      <UiEmptyTitle>{{ emptyTitle }}</UiEmptyTitle>
      <UiEmptyDescription>{{ emptyText }}</UiEmptyDescription>
    </UiEmptyHeader>
    <UiEmptyContent v-if="$slots['empty-action']">
      <slot name="empty-action" />
    </UiEmptyContent>
  </UiEmpty>

  <template v-else>
    <UiAlert v-if="error" variant="destructive" role="alert">
      <CircleAlert />
      <UiAlertDescription>
        <p>{{ errorText }}</p>
        <UiButton variant="outline" size="sm" class="mt-3" @click="emit('retry')">
          {{ t('states.error.retry') }}
        </UiButton>
      </UiAlertDescription>
    </UiAlert>
    <slot />
  </template>
</template>

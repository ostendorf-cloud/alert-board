<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
// The mark of a connected system. Its name stands beside it, so the mark is decoration.
defineProps<{ system: 'windkraft' | 'github' }>()
</script>

<template>
  <CustomMark soft :color-key="system" :tone="system === 'windkraft' ? 'teal' : 'slate'" class="size-11!">
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
      stroke-linecap="round"
      stroke-linejoin="round"
      class="size-5"
    >
      <path v-if="system === 'windkraft'" d="M12 12 4 7M12 12l8-5M12 12v9M12 12a2 2 0 1 0 0 .1" />
      <template v-else>
        <circle cx="6" cy="6" r="2.5" />
        <circle cx="6" cy="18" r="2.5" />
        <circle cx="18" cy="9" r="2.5" />
        <path d="M6 8.5v7M18 11.5c0 4-6 3-10 5" />
      </template>
    </svg>
  </CustomMark>
</template>

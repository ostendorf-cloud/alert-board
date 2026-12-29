<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
definePageMeta({
  middleware(to) {
    return navigateTo(
      { path: useLocalePath()('/settings'), query: { ...to.query, tab: 'channels' } },
      { replace: true },
    )
  },
})
</script>
<template><div /></template>

<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
definePageMeta({
  middleware(to) {
    return navigateTo({ path: useLocalePath()('/integrations'), query: to.query }, { replace: true })
  },
})
</script>
<template><div /></template>

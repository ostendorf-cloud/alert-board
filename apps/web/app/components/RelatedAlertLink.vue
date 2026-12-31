<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
// A link to another alert, named by its title.
const props = defineProps<{ id: string }>()
const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const boardQuery = computed(() => filterQuery(parseFilters(route.query)))
const query = useAlertQuery(() => props.id)
</script>

<template>
  <NuxtLink
    :to="localePath({ path: `/alerts/${id}`, query: boardQuery })"
    class="rounded-sm break-words text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
    >{{ query.data.value?.title ?? t('alert.title') }}</NuxtLink
  >
</template>

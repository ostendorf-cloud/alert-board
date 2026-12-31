<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
useHead({ title: () => t('accounts.page.title') })
</script>

<template>
  <AccountPanel mode="settings" />
</template>

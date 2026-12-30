<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
definePageMeta({ layout: 'blank', i18n: false })
const { link, ready } = useMailLink('confirmEmail')
const { t } = useI18n()
const labels = useAccountLabels()
useHead({ title: () => labels.value.confirmEmail })
</script>
<template>
  <CustomPageFrame kind="reading">
    <section class="grid gap-4">
      <h1 tabindex="-1" class="text-xl font-semibold">{{ labels.confirmEmail }}</h1>
      <ConfirmAddress v-if="link" :link="link" />
      <p v-else-if="ready">{{ t('accounts.delete.invalid') }}</p>
    </section>
  </CustomPageFrame>
</template>

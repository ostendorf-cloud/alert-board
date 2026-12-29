<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { useAccounts, type Command, type MailLink } from '#ui/accounts'
const props = defineProps<{ link: MailLink }>()
const labels = useAccountLabels()
const { $accounts } = useNuxtApp()
const state = useAccounts(
  $accounts,
  () => labels.value,
  () => ({ deletion: false, apiKeys: false }),
  props.link,
)
function confirm(command: Command) {
  state.choose(command)
  void state.submit({})
}
</script>
<template>
  <p role="status">{{ state.message }}</p>
  <CustomAccountActions
    :commands="state.choices.filter((c) => c.action === 'confirmEmail')"
    :labels="labels"
    :pending="state.pending"
    @choose="confirm"
  />
  <UiButton v-if="!state.snapshot && !state.pending" @click="state.reload">{{ labels.retry }}</UiButton>
</template>

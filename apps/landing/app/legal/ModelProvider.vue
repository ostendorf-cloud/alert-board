<!-- Content, all rights reserved. See NOTICE. -->
<script setup lang="ts">
// The provider of the language model, named as the recipient when the deployment sets it. The
// German text is the binding one.
const props = defineProps<{
  locale: string
  /** The setting model_provider_name of the deployment. Empty leaves the paragraph out. */
  name: string
  /** The setting model_provider_country of the deployment. */
  country: string
}>()

const words = computed(() =>
  props.locale.startsWith('de')
    ? { provider: 'Anbieter des Modells und damit Empfänger dieser Daten:', country: 'Land:' }
    : {
        provider: 'The provider of the model, and with that the recipient of this data:',
        country: 'Country:',
      },
)

// One item or none, and not v-if: static-server removes the element when the variable is empty, and
// the page it sends then agrees with the page the browser renders.
const names = computed(() => (props.name ? [props.name] : []))
const countries = computed(() => (props.country ? [props.country] : []))
</script>

<template>
  <p v-for="value in names" :key="value" :data-ss-any="value" data-model-provider>
    {{ words.provider }} {{ value }}.
    <span v-for="item in countries" :key="item" :data-ss-any="item">{{ words.country }} {{ item }}.</span>
  </p>
</template>

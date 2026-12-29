<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { encode } from 'uqr'

// What an authenticator app needs: a QR code, the key to type, and a link for the app on this device.
// `uri` is the otpauth address of the server.
const props = defineProps<{ uri: string }>()
const { t } = useI18n()
const border = 2
const matrix = computed(() => encode(props.uri, { ecc: 'M', border: 0 }).data)
const size = computed(() => matrix.value.length + border * 2)
// One path with a square for each dark module.
const squares = computed(() =>
  matrix.value.flatMap((row, y) => row.flatMap((dark, x) => (dark ? [`M${x} ${y}h1v1h-1z`] : []))).join(''),
)
// In blocks of four, so that it is easy to type.
const key = computed(
  () =>
    new URL(props.uri).searchParams
      .get('secret')
      ?.match(/.{1,4}/g)
      ?.join(' ') ?? '',
)
</script>

<template>
  <div class="grid min-w-0 gap-3">
    <p class="pe-8">{{ t('accounts.totp.scan') }}</p>
    <svg
      role="img"
      :aria-label="t('accounts.totp.code')"
      :viewBox="`${-border} ${-border} ${size} ${size}`"
      class="size-48 max-w-full rounded-md border"
      shape-rendering="crispEdges"
    >
      <rect :x="-border" :y="-border" :width="size" :height="size" class="fill-(--qr-light)" />
      <path :d="squares" class="fill-(--qr-dark)" />
    </svg>
    <CopyBlock :label="t('accounts.totp.key')" :value="key" />
    <a :href="uri" class="underline">{{ t('accounts.totp.open') }}</a>
  </div>
</template>

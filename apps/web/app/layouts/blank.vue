<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { productName } from '../../shared/product'

// A page without a sidebar: no bar at the top. Language and color mode float small at the top right.
useFocusMainHeading()
</script>

<template>
  <div class="min-h-dvh">
    <SkipLink />
    <HeaderControls />
    <main id="main" tabindex="-1" class="mx-auto w-full max-w-md p-4 pt-20 outline-none md:pt-28">
      <p class="mb-8 flex items-center gap-2 font-semibold">
        <BrandMark />
        {{ productName }}
      </p>
      <slot />
    </main>
  </div>
</template>

<!-- SPDX-License-Identifier: Elastic-2.0 -->
<!-- Based on the Duxt 0.25 layout. See Duxt-LICENSE.txt. -->

<template>
  <div class="flex min-h-[100dvh] flex-col bg-background text-foreground">
    <DuxtSkipLink />

    <DuxtProgress />
    <DuxtShortcuts />

    <DuxtAnnouncements placement="above-header" />

    <DuxtHeader />

    <DuxtAnnouncements placement="below-header" />

    <main id="duxt-main" tabindex="-1" class="flex-1 outline-none">
      <slot />
    </main>
    <SiteFooter />

    <UiToaster position="bottom-right" />
  </div>
</template>

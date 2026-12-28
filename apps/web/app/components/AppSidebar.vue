<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { productName } from '../../shared/product'

import { CircleDot, HeartPulse, KeyRound, LayoutList, Plug, Send } from '@lucide/vue'

const { t } = useI18n()
const route = useRoute()
const localePath = useLocalePath()

const items = [
  { to: '/', icon: LayoutList, labelKey: 'nav.board' },
  { to: '/heartbeats', icon: HeartPulse, labelKey: 'nav.heartbeats' },
  { to: '/sources', icon: Plug, labelKey: 'nav.sources' },
  { to: '/notifications', icon: Send, labelKey: 'nav.notifications' },
  { to: '/issues', icon: CircleDot, labelKey: 'nav.issues' },
  { to: '/tokens', icon: KeyRound, labelKey: 'nav.tokens' },
]

// The page of one alert belongs to the board.
function active(path: string): boolean {
  if (path !== '/') return route.path.startsWith(localePath(path))
  const board = localePath('/').replace(/\/$/, '')
  const here = route.path.replace(/\/$/, '')
  return here === board || here.startsWith(`${board}/alerts/`)
}
</script>

<template>
  <UiSidebar collapsible="offcanvas" role="complementary" :aria-label="t('nav.sidebar')">
    <UiSidebarHeader>
      <div class="flex items-center gap-2 px-2 py-1.5">
        <BrandMark />
        <span class="text-base font-semibold">{{ productName }}</span>
      </div>
    </UiSidebarHeader>
    <UiSidebarContent>
      <UiSidebarGroup>
        <UiSidebarGroupContent>
          <nav :aria-label="t('nav.label')">
            <UiSidebarMenu>
              <UiSidebarMenuItem v-for="item in items" :key="item.to">
                <UiSidebarMenuButton as-child :is-active="active(item.to)">
                  <NuxtLink :to="localePath(item.to)">
                    <component :is="item.icon" />
                    <span>{{ t(item.labelKey) }}</span>
                  </NuxtLink>
                </UiSidebarMenuButton>
              </UiSidebarMenuItem>
            </UiSidebarMenu>
          </nav>
        </UiSidebarGroupContent>
      </UiSidebarGroup>
    </UiSidebarContent>
    <UiSidebarFooter>
      <div class="px-2">
        <LegalLinks />
      </div>
      <UserMenu />
    </UiSidebarFooter>
    <CustomSidebarRail :label="t('nav.toggle')" />
  </UiSidebar>
</template>

<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { Hand, Settings } from '@lucide/vue'

const { t } = useI18n()
const route = useRoute()
const localePath = useLocalePath()

const items = [
  { to: '/', icon: Hand, labelKey: 'nav.hello' },
  { to: '/settings', icon: Settings, labelKey: 'nav.settings' },
]

function active(path: string): boolean {
  return path === '/' ? route.path === localePath('/') : route.path.startsWith(localePath(path))
}
</script>

<template>
  <UiSidebar collapsible="offcanvas" role="complementary" :aria-label="t('nav.sidebar')">
    <UiSidebarHeader>
      <div class="flex items-center gap-2 px-2 py-1.5">
        <BrandMark />
        <span class="text-base font-semibold">{{ t('app.name') }}</span>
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
      <PreferencesMenu />
    </UiSidebarFooter>
    <CustomSidebarRail :label="t('nav.toggle')" />
  </UiSidebar>
</template>

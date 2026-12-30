<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { CircleDot, HeartPulse, LayoutList, Plug } from '@lucide/vue'
import { useSidebar } from '#ui/components/ui/sidebar'

import { productName } from '../../shared/product'

const { t } = useI18n()
const route = useRoute()
const localePath = useLocalePath()
const { setOpenMobile } = useSidebar()

watch(
  () => route.fullPath,
  () => setOpenMobile(false),
)

const { languages, language } = useAppearance()
const session = useSessionStore()
const notify = useNotify()
const picture = usePictureQuery()
const name = computed(() => session.me?.name || session.me?.email || '')

async function signOut() {
  try {
    await session.signOut()
    await navigateTo(localePath('/sign-in'))
  } catch (error) {
    notify.failure(error)
  }
}

const items = [
  { to: '/', icon: LayoutList, labelKey: 'nav.board' },
  { to: '/heartbeats', icon: HeartPulse, labelKey: 'nav.heartbeats' },
  { to: '/sources', icon: Plug, labelKey: 'nav.sources' },
  { to: '/issues', icon: CircleDot, labelKey: 'nav.issues' },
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
      <CustomUserMenu
        v-model="language"
        :locales="languages"
        :account-id="session.me?.id ?? ''"
        :name="name"
        :picture-url="picture.data.value ?? undefined"
        :settings-to="localePath('/settings')"
        :labels="{
          menu: t('userMenu.label'),
          language: t('preferences.language'),
          theme: t('preferences.theme'),
          light: t('theme.light'),
          dark: t('theme.dark'),
          system: t('theme.system'),
          settings: t('nav.settings'),
          signOut: t('userMenu.signOut'),
        }"
        @sign-out="signOut"
      />
    </UiSidebarFooter>
    <CustomSidebarRail :label="t('nav.toggle')" />
  </UiSidebar>
</template>

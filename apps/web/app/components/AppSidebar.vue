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

const open = useAlertsQuery(openFilters)
const sorting = useSortingQuery()
const attention = computed(() =>
  open.status.value === 'success' && sorting.status.value === 'success'
    ? projectAlerts(open.data.value?.items ?? [], openFilters, !!sorting.data.value).find(
        (g) => g.key === 'attention',
      )?.rows.length
    : 0,
)
const items = [
  { to: '/', icon: LayoutList, labelKey: 'nav.board' },
  { to: '/heartbeats', icon: HeartPulse, labelKey: 'nav.heartbeats' },
  { to: '/sources', icon: Plug, labelKey: 'nav.sources' },
  { to: '/integrations', icon: CircleDot, labelKey: 'nav.integrations' },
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
      <CustomSidebarNavigation
        :label="t('nav.label')"
        :groups="[
          {
            id: 'main',
            entries: items.map((item) => ({
              id: item.to,
              to: localePath(item.to),
              icon: item.icon,
              label: t(item.labelKey),
              active: active(item.to),
            })),
          },
        ]"
      >
        <template #trailing="{ entry }"
          ><UiBadge
            v-if="entry.id === '/' && attention"
            class="ml-auto"
            variant="destructive"
            :aria-label="t('board.attentionCount', { count: attention })"
            >{{ attention }}</UiBadge
          ></template
        >
      </CustomSidebarNavigation>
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
        :account-navigation="{
          accountTo: localePath('/account'),
          settingsTo: localePath('/settings'),
          label: t('accounts.page.title'),
          accountDescription: t('userMenu.accountHint'),
          settingsDescription: t('userMenu.settingsHint'),
        }"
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

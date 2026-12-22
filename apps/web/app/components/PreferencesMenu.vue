<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { ChevronsUpDown, Monitor, Moon, SlidersHorizontal, Sun } from '@lucide/vue'

// The menu at the bottom of the sidebar. The app has no sign-in, so it holds the quick access to
// language and color mode. The settings page has both in full.
const { t } = useI18n()
const { languages, language, mode } = useAppearance()
const modeIcons = { light: Sun, dark: Moon, system: Monitor }
</script>

<template>
  <UiSidebarMenu>
    <UiSidebarMenuItem>
      <UiDropdownMenu>
        <UiDropdownMenuTrigger as-child>
          <UiSidebarMenuButton size="lg">
            <SlidersHorizontal />
            <span class="truncate">{{ t('preferences.menu') }}</span>
            <ChevronsUpDown class="ml-auto" />
          </UiSidebarMenuButton>
        </UiDropdownMenuTrigger>
        <UiDropdownMenuContent
          side="top"
          align="start"
          class="w-(--reka-dropdown-menu-trigger-width) min-w-56"
        >
          <UiDropdownMenuSub>
            <UiDropdownMenuSubTrigger>{{ t('preferences.language') }}</UiDropdownMenuSubTrigger>
            <UiDropdownMenuSubContent>
              <UiDropdownMenuRadioGroup v-model="language">
                <UiDropdownMenuRadioItem v-for="item in languages" :key="item.code" :value="item.code">
                  <LocaleFlag :code="item.code" />
                  {{ item.name }}
                </UiDropdownMenuRadioItem>
              </UiDropdownMenuRadioGroup>
            </UiDropdownMenuSubContent>
          </UiDropdownMenuSub>
          <UiDropdownMenuSub>
            <UiDropdownMenuSubTrigger>{{ t('preferences.theme') }}</UiDropdownMenuSubTrigger>
            <UiDropdownMenuSubContent>
              <UiDropdownMenuRadioGroup v-model="mode">
                <UiDropdownMenuRadioItem v-for="value in colorModes" :key="value" :value="value">
                  <component :is="modeIcons[value]" aria-hidden="true" />
                  {{ t(`theme.${value}`) }}
                </UiDropdownMenuRadioItem>
              </UiDropdownMenuRadioGroup>
            </UiDropdownMenuSubContent>
          </UiDropdownMenuSub>
        </UiDropdownMenuContent>
      </UiDropdownMenu>
    </UiSidebarMenuItem>
  </UiSidebarMenu>
</template>

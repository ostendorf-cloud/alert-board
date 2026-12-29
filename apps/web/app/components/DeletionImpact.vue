<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { AffectedOrganization } from '@alert-board/api-client'

// What a deletion of the account takes with it. The person confirms exactly this list.
const props = defineProps<{ organizations: AffectedOrganization[] }>()
const confirmed = defineModel<boolean>({ required: true })
const { t } = useI18n()
const id = useId()
const gone = computed(() => props.organizations.filter((o) => o.deleted))
const left = computed(() => props.organizations.filter((o) => !o.deleted))
</script>

<template>
  <div class="grid min-w-0 gap-3 text-sm">
    <template v-if="gone.length">
      <p>{{ t('accounts.delete.gone') }}</p>
      <ul class="list-disc space-y-1 ps-5" :aria-label="t('accounts.delete.goneLabel')">
        <li v-for="o in gone" :key="o.id" class="break-words">
          <span class="font-medium">{{ o.name }}</span>
          <span v-if="o.other_members" class="block">{{
            t('accounts.delete.members', { count: o.other_members }, o.other_members)
          }}</span>
        </li>
      </ul>
    </template>
    <template v-if="left.length">
      <p>{{ t('accounts.delete.left') }}</p>
      <ul class="list-disc space-y-1 ps-5" :aria-label="t('accounts.delete.leftLabel')">
        <li v-for="o in left" :key="o.id" class="break-words">{{ o.name }}</li>
      </ul>
    </template>
    <div class="flex items-start gap-2">
      <input :id="id" v-model="confirmed" type="checkbox" class="mt-0.5 size-5 shrink-0 accent-primary" />
      <label :for="id">{{ t('accounts.delete.confirm') }}</label>
    </div>
  </div>
</template>

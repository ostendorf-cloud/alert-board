<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import type { Alert } from '@alert-board/api-client'

// What the models say about an alert, one entry for each judge. Reasons are text of a model and
// are shown as plain text. Two tokens can have the same name, so the judge is no key of an entry.
defineProps<{ alert: Alert }>()
const { t } = useI18n()
const { dateTime } = useFormat()
</script>

<template>
  <section aria-labelledby="alert-judgments">
    <p id="alert-judgments" class="sr-only">{{ t('alert.judgments.title') }}</p>
    <template v-for="part in [0, 1]" :key="part">
      <component :is="part ? 'details' : 'div'" v-if="!part || alert.judgments.length > 1">
        <summary v-if="part" class="my-2">
          {{ t('board.others', { count: alert.judgments.length - 1 }) }}
        </summary>
        <ul class="divide-y rounded-xl border text-sm">
          <li
            v-for="(judgment, index) in alert.judgments.slice(part, part ? undefined : 1)"
            :key="index"
            class="flex flex-col gap-2 p-4 wrap-anywhere"
            :class="judgment.needs_person ? 'bg-destructive/5' : 'bg-success/10'"
          >
            <p
              class="text-lg font-semibold"
              :class="judgment.needs_person ? 'text-destructive' : 'text-success'"
            >
              {{ t(`alert.judgments.needsPerson.${judgment.needs_person ? 'yes' : 'no'}`) }}
            </p>
            <p v-if="judgment.revision < alert.revision" class="text-muted-foreground">
              {{ t('alert.judgments.older') }}
            </p>
            <p class="whitespace-pre-line">{{ judgment.reason }}</p>
            <div class="flex flex-wrap gap-2">
              <UiBadge v-if="!judgment.relevant" variant="outline">{{
                t('alert.judgments.relevant.no')
              }}</UiBadge>
              <UiBadge v-if="judgment.auto_resolvable" variant="outline">{{ t('board.auto') }}</UiBadge>
              <UiBadge v-if="judgment.flapping" variant="outline">{{ t('board.flapping') }}</UiBadge>
            </div>
            <div class="flex flex-wrap gap-2 text-muted-foreground">
              <h3>{{ t(`alert.judgments.judge.${judgment.judge.kind}`, { name: judgment.judge.name }) }}</h3>
              <time :datetime="judgment.judged_at">{{ dateTime(judgment.judged_at) }}</time>
            </div>
            <div v-if="judgment.related_alert_ids.length > 0">
              <p class="text-muted-foreground">{{ t('alert.judgments.related') }}</p>
              <ul>
                <li v-for="related in judgment.related_alert_ids" :key="related">
                  <RelatedAlertLink :id="related" />
                </li>
              </ul>
            </div>
          </li>
        </ul> </component
    ></template>
  </section>
</template>

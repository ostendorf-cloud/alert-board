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
    <h2 id="alert-judgments" class="mb-2 font-semibold">{{ t('alert.judgments.title') }}</h2>
    <ul class="divide-y rounded-lg border text-sm">
      <li
        v-for="(judgment, index) in alert.judgments"
        :key="`${judgment.judged_at} ${index}`"
        class="flex flex-col gap-2 p-3"
      >
        <div class="flex flex-wrap justify-between gap-2">
          <h3 class="font-medium break-words">
            {{ t(`alert.judgments.judge.${judgment.judge.kind}`, { name: judgment.judge.name }) }}
          </h3>
          <time :datetime="judgment.judged_at" class="text-muted-foreground tabular-nums">{{
            dateTime(judgment.judged_at)
          }}</time>
        </div>
        <p v-if="judgment.revision < alert.revision" class="text-muted-foreground">
          {{ t('alert.judgments.older') }}
        </p>
        <ul class="flex flex-wrap gap-x-4 gap-y-1">
          <li>{{ t(`alert.judgments.needsPerson.${judgment.needs_person ? 'yes' : 'no'}`) }}</li>
          <li>{{ t(`alert.judgments.relevant.${judgment.relevant ? 'yes' : 'no'}`) }}</li>
          <li>{{ t(`alert.judgments.autoResolvable.${judgment.auto_resolvable ? 'yes' : 'no'}`) }}</li>
          <li>{{ t(`alert.judgments.flapping.${judgment.flapping ? 'yes' : 'no'}`) }}</li>
        </ul>
        <p class="max-w-2xl break-words whitespace-pre-line">{{ judgment.reason }}</p>
        <div v-if="judgment.related_alert_ids.length > 0">
          <p class="text-muted-foreground">{{ t('alert.judgments.related') }}</p>
          <ul>
            <li v-for="related in judgment.related_alert_ids" :key="related">
              <RelatedAlertLink :id="related" />
            </li>
          </ul>
        </div>
      </li>
    </ul>
  </section>
</template>

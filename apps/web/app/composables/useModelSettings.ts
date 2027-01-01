// SPDX-License-Identifier: Elastic-2.0

import { useQueryCache } from '@pinia/colada'
import { canActivate } from '../utils/model-entry'
import { ApiError, type Schemas } from '@alert-board/api-client'
import type { AiEntry, AiDiagnostic } from '#ui/ai-settings'

const path = '/v1/organizations/{organization_id}/model-settings'
export type ModelDiagnostic = Exclude<AiDiagnostic, 'invalidAddress' | 'tools'> | 'testLimited'

const results: Record<Schemas['ModelDiagnostic']['result'], ModelDiagnostic> = {
  supported: 'success',
  key_refused: 'refused',
  model_unknown: 'unknown',
  unreachable: 'unreachable',
  feature_unsupported: 'schema',
  truncated: 'truncated',
  provider_limit: 'limited',
  budget_denied: 'budget',
  unclear: 'inconclusive',
}

export function useModelSettings(subject: string) {
  const cache = useQueryCache()
  const { $api } = useNuxtApp()
  const params = { path: { organization_id: subject } }
  const view = shallowRef<Schemas['ModelSettings']>()
  const status = shallowRef<{ id: string; result: ModelDiagnostic | 'pending' | 'updated' | 'failed' }>()
  const failed = ref(false)
  const controller = new AbortController()
  const signal = controller.signal
  onScopeDispose(() => controller.abort())
  async function load() {
    failed.value = false
    try {
      const data = body(await $api.GET(path, { params, signal }))
      if (data === null) throw new Error('The API answered without model settings')
      if (signal.aborted) return
      view.value = data
    } catch {
      if (!signal.aborted) failed.value = true
    }
  }
  onMounted(load)

  async function run(action: () => Promise<ModelDiagnostic | undefined>) {
    if (signal.aborted || status.value?.result === 'pending') return
    const id = crypto.randomUUID()
    status.value = { id, result: 'pending' }
    try {
      const result = await action()
      if (signal.aborted || status.value?.id !== id) return
      if (!result) {
        await load()
        void cache.invalidateQueries({ key: ['sorting', subject] })
      }
      if (!signal.aborted && status.value?.id === id) status.value = { id, result: result ?? 'updated' }
    } catch (error) {
      if (!signal.aborted && status.value?.id === id)
        status.value = {
          id,
          result: error instanceof ApiError && error.status === 429 ? 'testLimited' : 'failed',
        }
    }
  }
  function setLanguage(value: string) {
    if (!view.value?.edit || (value !== 'de-DE' && value !== 'en-US')) return
    return run(async () => {
      await $api.PUT('/v1/organizations/{organization_id}/model-settings/language', {
        params,
        signal,
        body: { judgment_language: value },
      })
      return undefined
    })
  }
  function save(entry: AiEntry, country: string) {
    return run(async () => {
      await $api.PUT(path, { params, signal, body: modelEntry(entry, country) })
      return undefined
    })
  }
  function remove() {
    return run(async () => {
      await $api.DELETE(path, { params, signal })
      return undefined
    })
  }
  function activate(selection?: string) {
    if (
      !view.value?.edit ||
      (selection !== undefined && (!canActivate(view.value) || selection !== view.value.selection))
    )
      return
    return run(async () => {
      await $api.PUT('/v1/organizations/{organization_id}/model-settings/activation', {
        params,
        signal,
        body: selection ? { enabled: true, selection } : { enabled: false },
      })
      return undefined
    })
  }
  function test(input: Schemas['ModelTest']) {
    return run(async () => {
      const data = body(
        await $api.POST('/v1/organizations/{organization_id}/model-settings/test', {
          params,
          signal,
          body: input,
        }),
      )
      return results[data.result]
    })
  }
  function clearStatus() {
    if (status.value?.result !== 'pending') status.value = undefined
  }
  return { setLanguage, view, failed, status, load, save, remove, activate, test, clearStatus }
}

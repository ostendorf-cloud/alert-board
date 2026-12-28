// SPDX-License-Identifier: Elastic-2.0

import type { Schemas } from '@alert-board/api-client'
import type { AiRequest, AiSave, AiTarget, AiTest, AiStatus, AiDiagnostic } from '#ui/ai-settings'

const path = '/v1/organizations/{organization_id}/model-settings'
const results: Record<Schemas['ModelDiagnostic']['result'], AiDiagnostic> = {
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
  const { $api } = useNuxtApp()
  const params = { path: { organization_id: subject } }
  const view = shallowRef<Schemas['ModelSettings']>()
  const status = shallowRef<AiStatus>()
  const failed = ref(false)
  const country = ref('')
  const controller = new AbortController()
  const signal = controller.signal
  onScopeDispose(() => controller.abort())
  async function load() {
    failed.value = false
    try {
      const data = body(await $api.GET(path, { params, signal }))
      if (signal.aborted) return
      view.value = data
      country.value = data.source === 'own' ? (data.country ?? '') : ''
    } catch {
      if (!signal.aborted) failed.value = true
    }
  }
  onMounted(load)

  async function run(req: AiRequest, action: () => Promise<AiDiagnostic | undefined>) {
    if (req.subject !== subject || signal.aborted) return
    const id = req.id
    status.value = { id, subject, result: 'pending' }
    try {
      const result = await action()
      if (signal.aborted || status.value?.id !== id) return
      if (!result) await load()
      if (!signal.aborted && status.value?.id === id)
        status.value = { id, subject, result: result ?? 'updated' }
    } catch {
      if (!signal.aborted && status.value?.id === id) status.value = { id, subject, result: 'failed' }
    }
  }
  const entry = (req: AiSave) => modelEntry(req.entry, country.value)
  function save(req: AiSave) {
    return run(req, async () => {
      await $api.PUT(path, { params, signal, body: entry(req) })
      return undefined
    })
  }
  function remove(req: AiRequest) {
    return run(req, async () => {
      await $api.DELETE(path, { params, signal })
      return undefined
    })
  }
  function activate(req: AiRequest | AiTarget) {
    return run(req, async () => {
      await $api.PUT('/v1/organizations/{organization_id}/model-settings/activation', {
        params,
        signal,
        body: 'selection' in req ? { enabled: true, selection: req.selection } : { enabled: false },
      })
      return undefined
    })
  }
  function test(req: AiTest) {
    return run(req, async () => {
      const data = body(
        await $api.POST('/v1/organizations/{organization_id}/model-settings/test', {
          params,
          signal,
          body: 'entry' in req ? { draft: entry(req) } : { selection: req.selection },
        }),
      )
      return results[data.result]
    })
  }
  return { view, failed, status, country, load, save, remove, activate, test }
}

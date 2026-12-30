// SPDX-License-Identifier: Elastic-2.0
import { takeMailLink, type MailLink } from '#ui/accounts'

export function useMailLink(action: 'confirmEmail' | 'deletion') {
  const router = useRouter()
  const { $landingLocale } = useNuxtApp()
  const { setLocale, locales } = useI18n()
  const link = shallowRef<MailLink>()
  const ready = ref(false)
  async function readLink() {
    ready.value = false
    link.value = undefined
    const proof = await takeMailLink(router, action)
    const saved = $landingLocale
    const language = locales.value.find((l) => l.code === saved)?.code ?? browserLanguage(navigator.languages)
    await setLocale(language)
    link.value = proof
    ready.value = true
  }
  onMounted(readLink)
  watch(
    () => router.currentRoute.value.hash,
    (hash) => {
      if (hash && ready.value) void readLink()
    },
  )
  return { link, ready }
}

function browserLanguage(languages: readonly string[]) {
  for (const language of languages) {
    const base = language.split('-')[0]
    if (base === 'de') return 'de-DE'
    if (base === 'en') return 'en-US'
  }
  return 'en-US'
}

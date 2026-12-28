// SPDX-License-Identifier: Elastic-2.0
import { productName } from '../../shared/product'

import { buildHead } from '../../shared/seo'

/** The head of the imprint and of the privacy page. The preview picture is the one of the start page. */
export function useLegalHead(path: string, title: () => string, description: () => string) {
  const { t, locale } = useI18n()
  const settings = useSiteSettings()
  useHead(() =>
    buildHead({
      settings,
      locale: locale.value,
      path,
      title: `${title()} | ${productName}`,
      description: description(),
      image: {
        url: `${settings.siteUrl}/og-${locale.value}.png`,
        width: 1200,
        height: 630,
        alt: t('hero.screenshot', { productName }),
      },
    }),
  )
}

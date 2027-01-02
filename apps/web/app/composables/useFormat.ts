// SPDX-License-Identifier: Elastic-2.0

/** Dates, times and lengths of time through `Intl` with the active locale. */
export function useFormat() {
  const { locale } = useI18n()

  function dateTime(value: string): string {
    return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(
      new Date(value),
    )
  }

  function relative(value: string, now: number): string {
    const seconds = Math.round((Date.parse(value) - now) / 1000)
    const formatter = new Intl.RelativeTimeFormat(locale.value, { numeric: 'auto' })
    for (const [unit, size] of [
      ['day', 86400],
      ['hour', 3600],
      ['minute', 60],
    ] as const) {
      if (Math.abs(seconds) >= size) return formatter.format(Math.trunc(seconds / size), unit)
    }
    return formatter.format(seconds, 'second')
  }

  /** Like `relative` for something that happened. The clock of `useNow` can be a little behind it. */
  function ago(value: string, now: number): string {
    return relative(value, Math.max(now, Date.parse(value)))
  }

  /** A length of time in its largest whole unit, for example "5 minutes". */
  function duration(seconds: number): string {
    const { value, unit } = splitDuration(seconds)
    return new Intl.NumberFormat(locale.value, {
      style: 'unit',
      unit: unit.slice(0, -1),
      unitDisplay: 'long',
    }).format(value)
  }

  return { dateTime, relative, ago, duration }
}

/** The current time, renewed every 15 seconds, so that "3 minutes ago" stays true. */
export function useNow() {
  const now = ref(Date.now())
  let timer: ReturnType<typeof setInterval> | undefined
  onMounted(() => {
    timer = setInterval(() => (now.value = Date.now()), 15_000)
  })
  onUnmounted(() => clearInterval(timer))
  return now
}

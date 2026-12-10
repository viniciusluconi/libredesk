import { format, differenceInMinutes, differenceInHours, differenceInDays, differenceInMonths, differenceInYears } from 'date-fns'

// Compact relative-time labels. English by default; the apps replace them with the
// active language through setRelativeTimeLabels.
let relativeLabels = {
  now: 'now',
  minutes: (n) => `${n}m`,
  hours: (n) => `${n}h`,
  days: (n) => `${n}d`,
  months: (n) => `${n}mo`,
  years: (n) => `${n}y`
}

/**
 * Sets the labels getRelativeTime uses, from vue-i18n's t function.
 * @param {Function} t - vue-i18n translate function.
 */
export function setRelativeTimeLabels (t) {
  relativeLabels = {
    now: t('globals.relativeTime.now'),
    minutes: (n) => t('globals.relativeTime.minutes', { n }),
    hours: (n) => t('globals.relativeTime.hours', { n }),
    days: (n) => t('globals.relativeTime.days', { n }),
    months: (n) => t('globals.relativeTime.months', { n }, n),
    years: (n) => t('globals.relativeTime.years', { n }, n)
  }
}

export function getRelativeTime (timestamp, now = new Date()) {
  try {
    const mins = differenceInMinutes(now, timestamp)
    const hours = differenceInHours(now, timestamp)
    const days = differenceInDays(now, timestamp)
    const months = differenceInMonths(now, timestamp)
    const years = differenceInYears(now, timestamp)

    if (mins === 0) return relativeLabels.now
    if (mins < 60) return relativeLabels.minutes(mins)
    if (hours < 24) return relativeLabels.hours(hours)
    if (days < 31) return relativeLabels.days(days)
    if (months < 12) return relativeLabels.months(months)
    return relativeLabels.years(years)
  } catch (error) {
    console.error('Error parsing time', error, 'timestamp', timestamp)
    return ''
  }
}

export const formatDuration = (seconds, showSeconds = true) => {
  const totalSeconds = Math.floor(seconds)
  if (totalSeconds < 60) return `${totalSeconds}s`
  if (totalSeconds < 3600) return `${Math.floor(totalSeconds / 60)}m ${totalSeconds % 60}s`
  const hours = Math.floor(totalSeconds / 3600)
  const mins = Math.floor((totalSeconds % 3600) / 60)
  const secs = totalSeconds % 60
  return `${hours}h ${mins}m ${showSeconds ? `${secs}s` : ''}`
}

export const formatMessageTimestamp = (time) => {
  return format(time, 'd MMM, p')
}

export const formatFullTimestamp = (time) => {
  return format(time, 'd MMM yyyy, p')
}

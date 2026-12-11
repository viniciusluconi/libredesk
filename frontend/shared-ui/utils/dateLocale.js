import { setDefaultOptions } from 'date-fns'

// date-fns locales for the languages shipped in i18n/. Loaded lazily so only the
// active language ends up in the page.
const loaders = {
  da: () => import('date-fns/locale/da'),
  de: () => import('date-fns/locale/de'),
  es: () => import('date-fns/locale/es'),
  'fa-IR': () => import('date-fns/locale/fa-IR'),
  fr: () => import('date-fns/locale/fr'),
  it: () => import('date-fns/locale/it'),
  ja: () => import('date-fns/locale/ja'),
  nl: () => import('date-fns/locale/nl'),
  'pt-BR': () => import('date-fns/locale/pt-BR'),
  pt: () => import('date-fns/locale/pt'),
  sv: () => import('date-fns/locale/sv'),
  'zh-CN': () => import('date-fns/locale/zh-CN')
}

/**
 * Makes date-fns format month and weekday names in the app language.
 * Tries the full code first (pt-BR), then the base language (pt).
 * Unknown languages keep the date-fns default (en-US).
 * @param {string} lang - App language code, e.g. "pt-BR".
 */
export async function applyDateLocale(lang) {
  if (!lang) return
  const base = lang.split('-')[0]
  const load = loaders[lang] || loaders[base]
  if (!load) return
  try {
    const mod = await load()
    const locale = mod.default || mod[Object.keys(mod)[0]]
    if (locale) setDefaultOptions({ locale })
  } catch (error) {
    console.error('Error loading date locale', lang, error)
  }
}

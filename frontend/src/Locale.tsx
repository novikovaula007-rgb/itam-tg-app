import { createContext, useContext, useEffect, useState } from 'react'
import type { ReactNode } from 'react'
import { english } from './english'

type Language = 'ru' | 'en'
const Locale = createContext<{
  language: Language
  setLanguage: (language: Language) => void
  t: (text: string) => string
}>({ language: 'ru', setLanguage: () => undefined, t: (text) => text })

export function LocaleProvider({ children }: { children: ReactNode }) {
  const [language, setLanguage] = useState<Language>(() => {
    try { return localStorage.getItem('itam-ui-language') === 'en' ? 'en' : 'ru' }
    catch { return 'ru' }
  })

  useEffect(() => {
    document.documentElement.lang = language
    try { localStorage.setItem('itam-ui-language', language) } catch { /* use the choice for this session */ }
  }, [language])

  return <Locale.Provider value={{ language, setLanguage, t: (text) => language === 'en' ? english[text] ?? text : text }}>
    {children}
  </Locale.Provider>
}

export function useLocale() {
  return useContext(Locale)
}

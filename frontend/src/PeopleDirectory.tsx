import { useEffect, useState } from 'react'
import { request } from './api'
import type { SuggestedPerson } from './api'
import { useLocale } from './Locale'
import { PeopleCards } from './PeopleCards'
import { popularTopics, TopicFilters } from './TopicFilters'

type Result = { path: string } & ({ items: SuggestedPerson[] } | { error: string })

export function PeopleDirectory({ kind, headers }: { kind: 'people' | 'mentors'; headers: Headers }) {
  const { t } = useLocale()
  const [results, setResults] = useState<Result | null>(null)
  const [query, setQuery] = useState('')
  const [selectedSkills, setSelectedSkills] = useState<string[]>([])
  const [skillOptions, setSkillOptions] = useState<string[]>([])
  const [directory, setDirectory] = useState<Result | null>(null)
  const [retry, setRetry] = useState(0)
  const mentors = kind === 'mentors'
  const signedIn = headers.has('Authorization') || headers.has('X-Demo-User')
  const term = query.trim()
  const incomplete = Array.from(term).length === 1
  const directoryPath = mentors ? '/recommendations/mentors' : '/search/profiles?kind=people'
  const params = new URLSearchParams({ kind })
  if (term) params.set('q', term)
  for (const skill of selectedSkills) params.append('skill', skill)
  const searchPath = term || selectedSkills.length ? '/search/profiles?' + params : ''
  const base = directory?.path === directoryPath ? directory : null
  const result = searchPath ? (results?.path === searchPath ? results : null) : base
  const skills = skillOptions.length ? skillOptions
    : base && 'items' in base ? popularTopics(base.items.map((person) => person.skills)) : []

  useEffect(() => {
    if (!signedIn) return
    const controller = new AbortController()
    request<SuggestedPerson[]>(directoryPath, { headers, signal: controller.signal }).then((items) => {
      if (!controller.signal.aborted) setDirectory({ path: directoryPath, items })
    }, (issue: Error) => {
      if (!controller.signal.aborted) setDirectory({ path: directoryPath, error: issue.message })
    })
    return () => controller.abort()
  }, [directoryPath, headers, retry, signedIn])

  useEffect(() => {
    if (!signedIn) return
    const controller = new AbortController()
    request<string[]>('/search/profiles/skills?kind=' + kind, { headers, signal: controller.signal }).then((options) => {
      if (!controller.signal.aborted) setSkillOptions(options)
    }, () => {
      // The visible profiles also supply usable filters if the full list is unavailable.
    })
    return () => controller.abort()
  }, [headers, kind, retry, signedIn])

  useEffect(() => {
    if (!signedIn || !searchPath || incomplete) return
    const controller = new AbortController()
    const timer = window.setTimeout(() => {
      request<SuggestedPerson[]>(searchPath, { headers, signal: controller.signal }).then((items) => {
        if (!controller.signal.aborted) setResults({ path: searchPath, items })
      }, (issue: Error) => {
        if (!controller.signal.aborted) setResults({ path: searchPath, error: issue.message })
      })
    }, term ? 220 : 0)
    return () => {
      window.clearTimeout(timer)
      controller.abort()
    }
  }, [headers, incomplete, retry, searchPath, signedIn, term])

  if (!signedIn) return <p className="card p-5 text-muted">
    {t(mentors ? "Откройте мини-приложение через Telegram, чтобы увидеть менторов и заявки."
      : "Откройте мини-приложение через Telegram, чтобы увидеть участников.")}
  </p>

  return <>
    <input className="field w-full" type="search" aria-label={t(mentors ? "Поиск менторов" : "Поиск участников")}
      maxLength={100} placeholder={t(mentors ? "Имя, интерес или навык" : "Имя, группа, интерес или навык")} value={query} onChange={(event) => setQuery(event.target.value)} />
    <TopicFilters options={skills} selected={selectedSkills} onSelect={setSelectedSkills} label="Фильтр по навыкам" pickerLabel="Выбрать навык" />
    {incomplete ? <p className="text-muted">{t("Введите хотя бы два символа имени, интереса или навыка.")}</p>
      : !result ? <p role="status" className="text-muted">
        {t(searchPath ? "Ищем профили…" : mentors ? "Загружаем менторов…" : "Загружаем профили…")}
      </p>
      : 'error' in result ? <div className="card space-y-3 p-5">
        <p className="error" role="alert">{t(result.error)}</p>
        <button type="button" className="button secondary" onClick={() => {
          if (searchPath) setResults(null)
          else setDirectory(null)
          setRetry((value) => value + 1)
        }}>{t("Повторить")}</button>
      </div>
      : result.items.length ? <PeopleCards items={result.items} origin={kind} compact />
      : <p className="card p-5 text-muted">{t(searchPath ? "Подходящих профилей нет."
        : mentors ? "Пока нет менторов, открытых к заявкам." : "Пока нет открытых профилей.")}</p>}
  </>
}

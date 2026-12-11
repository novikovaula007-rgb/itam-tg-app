import { useEffect, useState } from 'react'
import { request } from './api'
import type { Listing, SuggestedPerson } from './api'
import { Cards } from './components'
import { PeopleCards } from './PeopleCards'

const filters = [
  { id: 'all', label: 'Все' },
  { id: 'event', label: 'Мероприятия' },
  { id: 'course', label: 'Курсы' },
  { id: 'people', label: 'Люди' },
  { id: 'mentors', label: 'Менторы' },
] as const

export type CatalogFilter = typeof filters[number]['id']

interface CatalogSearchProps {
  items: Listing[] | null
  headers: Headers | null
  loadError: string
  query: string
  kind: CatalogFilter
  onQueryChange: (value: string) => void
  onKindChange: (value: CatalogFilter) => void
}

type ProfileLookup = { path: string; items: SuggestedPerson[] } | { path: string; error: string }

export function CatalogSearch({ items, headers, loadError, query, kind, onQueryChange, onKindChange }: CatalogSearchProps) {
  const [lookup, setLookup] = useState<ProfileLookup | null>(null)
  const [retry, setRetry] = useState(0)
  const term = query.trim()
  const normalized = term.toLocaleLowerCase('ru').replaceAll('ё', 'е')
  const showActivities = kind !== 'people' && kind !== 'mentors'
  const showProfiles = !showActivities || kind === 'all' && term.length > 0
  const signedIn = headers?.has('Authorization') || headers?.has('X-Demo-User')
  const path = showProfiles && signedIn && Array.from(term).length >= 2
    ? '/search/profiles?' + new URLSearchParams({ q: term, kind: kind === 'mentors' ? 'mentors' : 'people' }).toString()
    : ''
  const filtered = showActivities ? items?.filter(({ activity }) => (kind === 'all' || activity.kind === kind) &&
    [activity.title, activity.description, activity.location, ...(activity.topics ?? [])].some((value) =>
      value.toLocaleLowerCase('ru').replaceAll('ё', 'е').includes(normalized))) : undefined

  useEffect(() => {
    if (!path || !headers) return
    const controller = new AbortController()
    const timer = window.setTimeout(() => {
      request<SuggestedPerson[]>(path, { headers, signal: controller.signal }).then((results) => {
        if (!controller.signal.aborted) setLookup({ path, items: results })
      }, (issue: Error) => {
        if (!controller.signal.aborted) setLookup({ path, error: issue.message })
      })
    }, 250)
    return () => {
      window.clearTimeout(timer)
      controller.abort()
    }
  }, [path, headers, retry])

  const result = path && lookup?.path === path ? lookup : null
  let profileResults
  if (!headers) {
    profileResults = !loadError && <p className="text-muted" role="status">Загружаем поиск…</p>
  } else if (!signedIn) {
    profileResults = <p className="card p-5 text-muted">Откройте Mini App через Telegram, чтобы искать профили.</p>
  } else if (!path) {
    profileResults = <p className="card p-5 text-muted">Введите хотя бы два символа имени, интереса или навыка.</p>
  } else if (!result) {
    profileResults = <p className="text-muted" role="status">Ищем профили…</p>
  } else if ('error' in result) {
    profileResults = <div className="card space-y-3 p-5">
      <p className="error" role="alert">{result.error}</p>
      <button type="button" className="button secondary" onClick={() => {
        setLookup(null)
        setRetry((value) => value + 1)
      }}>Повторить</button>
    </div>
  } else if (result.items.length) {
    profileResults = <PeopleCards items={result.items} origin="search" />
  } else {
    profileResults = <p className="card p-5 text-muted">Подходящих профилей нет.</p>
  }

  return <section aria-labelledby="catalog-title" className="space-y-4">
    <h2 id="catalog-title" className="section-title">Каталог</h2>
    <div className="search-wrap">
      <span aria-hidden="true">⌕</span>
      <input className="field search w-full" type="search" aria-label="Поиск в каталоге" maxLength={100}
        placeholder="Название, имя или навык" value={query} onChange={(event) => onQueryChange(event.target.value)} />
    </div>
    <div className="filters w-fit" role="group" aria-label="Категория поиска">
      {filters.map((filter) => <button key={filter.id} type="button" aria-pressed={kind === filter.id}
        onClick={() => onKindChange(filter.id)}>{filter.label}</button>)}
    </div>
    {showActivities && <div className="space-y-3">
      {showProfiles && <h3 className="text-lg font-bold">Мероприятия и курсы</h3>}
      {filtered ? (filtered.length ? <Cards items={filtered} />
        : <p className="card p-5 text-muted">{showProfiles ? 'Подходящих мероприятий и курсов нет.' : 'По вашему запросу ничего не найдено.'}</p>)
        : !loadError && <p role="status" className="text-muted">Загружаем каталог…</p>}
    </div>}
    {showProfiles && <div className="space-y-3">
      {showActivities && <h3 className="text-lg font-bold">Люди и менторы</h3>}
      {profileResults}
    </div>}
  </section>
}

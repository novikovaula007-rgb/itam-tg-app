import { useState } from 'react'
import type { Kind, Listing } from './api'
import { Cards, NextRegistration } from './components'
import { useLocale } from './Locale'
import { normalizeTopic, popularTopics, TopicFilters } from './TopicFilters'

export function ActivitySection({ kind, items, loadError, signedIn, onScan }: {
  kind: Kind
  items: Listing[] | null
  loadError: string
  signedIn: boolean
  onScan: () => void
}) {
  const { t } = useLocale()
  const [query, setQuery] = useState('')
  const [mine, setMine] = useState(false)
  const [selected, setSelected] = useState<string[]>([])
  const term = normalizeTopic(query)
  const selectedTopics = new Set(selected.map(normalizeTopic))
  const scoped = items?.filter(({ activity }) => activity.kind === kind)
  const topics = popularTopics(scoped?.map(({ activity }) => activity.topics ?? []) ?? [])
  const results = scoped?.filter(({ activity, progress }) =>
    (!mine || Boolean(progress.registeredAt)) &&
    (!selectedTopics.size || activity.topics?.some((value) => selectedTopics.has(normalizeTopic(value)))) &&
    (!term || [activity.title, activity.location, activity.description, ...(activity.topics ?? [])]
      .some((value) => normalizeTopic(value).includes(term)))
  )
  const now = Date.now()
  const next = scoped?.filter(({ activity, progress, checkInOpen }) => progress.registeredAt && !progress.checkedInAt &&
    !activity.provisional && (checkInOpen || Date.parse(activity.startsAt) > now))
    .sort((a, b) => Date.parse(a.activity.startsAt) - Date.parse(b.activity.startsAt))[0]

  return <section className={'space-y-5' + (mine ? ' my-registrations' : '')}>
    <h1 className="section-title">{t(kind === 'event' ? 'События' : 'Курсы')}</h1>
    {next && <NextRegistration item={next} onScan={onScan} />}
    <div className="search-tabs">
      <div className="filters w-fit" role="group" aria-label={t("Мои записи")}>
        <button type="button" aria-pressed={!mine} onClick={() => setMine(false)}>{t("Все")}</button>
        <button type="button" aria-pressed={mine} onClick={() => setMine(true)}>{t("Мои записи")}</button>
      </div>
    </div>
    <input className="field w-full" type="search" aria-label={t("Поиск по названию или теме")}
      placeholder={t("Поиск по названию или теме")} maxLength={100} value={query} onChange={(event) => setQuery(event.target.value)} />
    <TopicFilters options={topics} selected={selected} onSelect={setSelected} label="Фильтр по темам" pickerLabel="Выбрать тему" allLabel="Все темы" />
    {mine && !signedIn
      ? <p className="card p-5 text-muted">{t("Откройте мини-приложение через Telegram, чтобы увидеть свои записи.")}</p>
      : results?.length ? <Cards items={results} />
      : results ? <p className="card p-5 text-muted">{t(term || selected.length ? 'По вашему запросу ничего не найдено.' : mine ? 'У вас пока нет записей.' : kind === 'event' ? 'Пока нет подходящих событий.' : 'Пока нет подходящих курсов.')}</p>
      : !loadError && <p role="status" className="text-muted">{t("Загружаем активности…")}</p>}
  </section>
}

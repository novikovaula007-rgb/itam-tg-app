import { useId, useRef, useState } from 'react'
import { useLocale } from './Locale'

export function normalizeTopic(value: string) {
  return value.trim().toLocaleLowerCase().replaceAll('ё', 'е').replace(/\s+/g, ' ')
}

export function popularTopics(groups: (readonly string[])[]) {
  const topics = new Map<string, { label: string; count: number }>()
  for (const group of groups) {
    for (const label of group) {
      const key = normalizeTopic(label)
      if (!key) continue
      const topic = topics.get(key)
      if (topic) topic.count += 1
      else topics.set(key, { label: label.trim(), count: 1 })
    }
  }
  return [...topics.values()].sort((a, b) => b.count - a.count || a.label.localeCompare(b.label))
    .map(({ label }) => label)
}

function toggleOption(values: string[], option: string) {
  const key = normalizeTopic(option)
  return values.some((value) => normalizeTopic(value) === key)
    ? values.filter((value) => normalizeTopic(value) !== key)
    : [...values, option]
}

export function TopicFilters({ options, selected, onSelect, label, pickerLabel, allLabel = 'Все' }: {
  options: string[]
  selected: string[]
  onSelect: (values: string[]) => void
  label: string
  pickerLabel: string
  allLabel?: string
}) {
  const { t, language } = useLocale()
  const dialog = useRef<HTMLDialogElement>(null)
  const titleId = useId()
  const [query, setQuery] = useState('')
  const [draft, setDraft] = useState<string[]>([])
  if (!options.length) return null

  const suggestions = options.slice(0, 3)
  const keys = new Set(selected.map(normalizeTopic))
  const draftKeys = new Set(draft.map(normalizeTopic))
  const customCount = selected.filter((value) => !suggestions.some((option) => normalizeTopic(option) === normalizeTopic(value))).length
  const term = normalizeTopic(query)
  const sorted = options.filter((option) => normalizeTopic(option).includes(term)).sort((a, b) => a.localeCompare(b, language))

  function openPicker() {
    setDraft(selected)
    setQuery('')
    dialog.current?.showModal()
  }

  return <>
    <div className="filters topic-filters" role="group" aria-label={t(label)}>
      <button type="button" aria-pressed={!selected.length} onClick={() => onSelect([])}>{t(allLabel)}</button>
      {suggestions.map((option) => (
        <button key={option} type="button" aria-pressed={keys.has(normalizeTopic(option))} onClick={() => onSelect(toggleOption(selected, option))}>
          {option}
        </button>
      ))}
      <button className="topic-picker-trigger" type="button" aria-haspopup="dialog" data-active={customCount > 0}
        onClick={openPicker}>
        {t(pickerLabel)}{customCount > 0 && ` · ${customCount}`}
      </button>
    </div>

    <dialog ref={dialog} className="topic-picker" aria-labelledby={titleId}
      onClick={(event) => {
        if (event.target === event.currentTarget) event.currentTarget.close()
      }}>
      <div className="topic-picker-content">
        <header className="flex items-center justify-between gap-3">
          <h2 className="text-lg font-bold" id={titleId}>{t(pickerLabel)}</h2>
          <button type="button" className="text-link shrink-0" onClick={() => dialog.current?.close()}>{t("Закрыть")}</button>
        </header>
        <input className="field w-full" type="search" aria-label={t("Поиск по списку")} placeholder={t("Поиск по списку")}
          maxLength={100} value={query} onChange={(event) => setQuery(event.target.value)} />
        <ul className="topic-picker-options">
          {sorted.map((option) => (
            <li key={option}>
              <label>
                <input type="checkbox" checked={draftKeys.has(normalizeTopic(option))}
                  onChange={() => setDraft((values) => toggleOption(values, option))} />
                <span>{option}</span>
              </label>
            </li>
          ))}
          {!sorted.length && <li className="p-3 text-muted" role="status">{t("По вашему запросу ничего не найдено.")}</li>}
        </ul>
        <footer className="topic-picker-actions">
          <button type="button" className="button secondary" disabled={!draft.length} onClick={() => setDraft([])}>{t("Сбросить")}</button>
          <button type="button" className="button primary" onClick={() => {
            onSelect(draft)
            dialog.current?.close()
          }}>{t("Применить")}{draft.length > 0 && ` · ${draft.length}`}</button>
        </footer>
      </div>
    </dialog>
  </>
}

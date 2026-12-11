import { useEffect, useState } from 'react'
import { request } from './api'
import type { SuggestedActivity, SuggestedPerson } from './api'
import { Cards } from './components'
import { PeopleCards } from './PeopleCards'

const feeds = [
  { id: 'events', label: 'Мероприятия', empty: 'Пока нет подходящих мероприятий.', link: '#catalog', action: 'Открыть каталог' },
  { id: 'courses', label: 'Курсы', empty: 'Пока нет подходящих курсов.', link: '#catalog', action: 'Открыть каталог' },
  { id: 'mentors', label: 'Менторы', empty: 'Пока никто не включил показ в рекомендациях и не отметил готовность быть наставником.', link: '#services', action: 'Сервисы ITAM' },
  { id: 'people', label: 'Люди', empty: 'Пока нет открытых профилей с общими активностями или интересами. Добавьте интересы в профиль или запишитесь на активность.', link: '#profile', action: 'Открыть профиль' },
] as const

type Feed = typeof feeds[number]

function feedPath(feed: Feed) {
  return 'recommendations/' + feed.id
}

export function recommendationFeed(page: string) {
  return page === 'recommendations' ? feeds[0] : feeds.find((feed) => page === feedPath(feed))
}

export function Recommendations({ feed, headers }: { feed: Feed; headers: Headers }) {
  const [items, setItems] = useState<SuggestedActivity[] | SuggestedPerson[] | null>(null)
  const [error, setError] = useState('')
  const [retry, setRetry] = useState(0)
  const signedIn = headers.has('Authorization') || headers.has('X-Demo-User')

  useEffect(() => {
    if (!signedIn) return
    const controller = new AbortController()
    request<SuggestedActivity[] | SuggestedPerson[]>('/recommendations/' + feed.id, { headers, signal: controller.signal }).then((result) => {
      if (!controller.signal.aborted) setItems(result)
    }, (issue: Error) => {
      if (!controller.signal.aborted) setError(issue.message)
    })
    return () => controller.abort()
  }, [feed.id, headers, retry, signedIn])

  return <section className="space-y-4" aria-labelledby="recommendations-title">
    <h1 className="section-title" id="recommendations-title">Рекомендации</h1>
    <nav className="filters w-fit" aria-label="Ленты рекомендаций">
      {feeds.map((option) => <a key={option.id} href={'#' + feedPath(option)}
        aria-current={option.id === feed.id ? 'page' : undefined}>{option.label}</a>)}
    </nav>
    {!signedIn ? <p className="card p-5 text-muted">Откройте мини-приложение через Telegram, чтобы увидеть свои рекомендации.</p>
      : error ? <div className="card space-y-3 p-5">
        <p className="error" role="alert">{error}</p>
        <button type="button" className="button secondary" onClick={() => {
          setError('')
          setRetry((value) => value + 1)
        }}>Повторить</button>
      </div> : items === null ? <p className="text-muted" role="status">Загружаем рекомендации…</p>
        : items.length === 0 ? <div className="card space-y-3 p-5">
          <p className="text-muted">{feed.empty}</p>
          <a className="text-link" href={feed.link}>{feed.action}</a>
        </div> : feed.id === 'events' || feed.id === 'courses'
          ? <Cards items={items as SuggestedActivity[]} />
          : <PeopleCards items={items as SuggestedPerson[]} origin={feed.id} />}
  </section>
}

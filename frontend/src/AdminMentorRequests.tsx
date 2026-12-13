import { useEffect, useState } from 'react'
import { request } from './api'
import type { MentorRequestStatus } from './api'
import { ExternalLink } from './components'
import { MentorRequestBadge } from './MentorRequestBadge'

interface Application {
  id: string
  applicantName: string
  telegramId: string
  telegramName?: string
  telegramUsername?: string
  profileName?: string
  fullName?: string
  studyGroup?: string
  about?: string
  skills?: string[]
  interests?: string[]
  mentorName: string
  topic: string
  status: MentorRequestStatus
  createdAt: string
}

const moscowDate = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'Europe/Moscow', dateStyle: 'medium', timeStyle: 'short',
})

export function AdminMentorRequests({ headers }: { headers: Headers }) {
  const [items, setItems] = useState<Application[] | null>(null)
  const [error, setError] = useState('')
  const [revision, setRevision] = useState(0)
  const [reviewing, setReviewing] = useState('')
  const [reviewError, setReviewError] = useState('')

  useEffect(() => {
    const controller = new AbortController()
    request<Application[]>('/admin/mentor-requests', { headers, signal: controller.signal }).then((result) => {
      if (!controller.signal.aborted) setItems(result)
    }, (issue: Error) => {
      if (!controller.signal.aborted) setError(issue.message)
    })
    return () => controller.abort()
  }, [headers, revision])

  function refresh() {
    setItems(null)
    setError('')
    setReviewError('')
    setRevision((value) => value + 1)
  }

  async function review(item: Application, action: 'accepted' | 'rejected') {
    if (reviewing) return
    setReviewing(item.id)
    setReviewError('')
    const requestHeaders = new Headers(headers)
    requestHeaders.set('Content-Type', 'application/json')
    try {
      const path = item.id.split('/').map(encodeURIComponent).join('/')
      const { status } = await request<{ status: MentorRequestStatus }>('/admin/mentor-requests/' + path, {
        method: 'PATCH', headers: requestHeaders, body: JSON.stringify({ status: action }),
      })
      setItems((current) => current?.map((row) => row.id === item.id ? { ...row, status } : row) ?? null)
    } catch (issue) {
      setReviewError((issue as Error).message)
    } finally {
      setReviewing('')
    }
  }

  return <section className="mx-auto max-w-3xl space-y-4">
    <a className="text-link inline-flex" href="#admin/mentor">← Менторы в админке</a>
    <div className="flex flex-wrap items-center justify-between gap-3">
      <h1 className="section-title">Заявки менторам</h1>
      <button className="button secondary" type="button" disabled={Boolean(reviewing) || (!items && !error)} onClick={refresh}>Обновить</button>
    </div>
    {reviewError && <p className="error" role="alert">{reviewError}</p>}
    {error ? <p className="error" role="alert">{error}</p>
      : !items ? <p className="text-muted" role="status">Загружаем заявки…</p>
        : items.length ? <ul className="grid gap-3">
          {items.map((item) => <li className="card space-y-3 p-4 sm:p-5" key={item.id}>
            <div className="flex flex-wrap items-baseline justify-between gap-2">
              <h2 className="font-bold wrap-break-word">{item.fullName || item.profileName || item.applicantName} → {item.mentorName}</h2>
              <time className="text-sm text-muted" dateTime={item.createdAt}>{moscowDate.format(new Date(item.createdAt))} МСК</time>
            </div>
            <p className="whitespace-pre-wrap wrap-break-word">{item.topic}</p>
            <MentorRequestBadge status={item.status} />
            <details>
              <summary className="text-link cursor-pointer">Данные заявителя</summary>
              <dl className="mt-2 grid gap-2 text-sm sm:grid-cols-2">
                <Detail title="Имя в заявке" value={item.applicantName} />
                <Detail title="Имя в профиле" value={item.profileName} />
                <Detail title="ФИО" value={item.fullName} />
                <Detail title="Учебная группа" value={item.studyGroup} />
                <Detail title="Имя в Telegram" value={item.telegramName} />
                <Detail title="Telegram ID" value={item.telegramId} />
                {item.telegramUsername && <div>
                  <dt className="font-semibold">Telegram</dt>
                  <dd><ExternalLink className="text-link" url={'https://t.me/' + item.telegramUsername}>@{item.telegramUsername}</ExternalLink></dd>
                </div>}
                <Detail title="Интересы" value={item.interests?.join(', ')} />
                <Detail title="Навыки" value={item.skills?.join(', ')} />
                <Detail title="Коротко о себе" value={item.about} />
              </dl>
            </details>
            {item.status === 'pending' && <div className="flex flex-wrap gap-2">
              <button className="button primary" type="button" disabled={Boolean(reviewing)}
                onClick={() => void review(item, 'accepted')}>Принять</button>
              <button className="button secondary" type="button" disabled={Boolean(reviewing)}
                onClick={() => void review(item, 'rejected')}>Отклонить</button>
            </div>}
          </li>)}
        </ul> : <p className="card p-4 text-muted">Заявок пока нет.</p>}
  </section>
}

function Detail({ title, value }: { title: string; value?: string }) {
  return value ? <div>
    <dt className="font-semibold">{title}</dt>
    <dd className="whitespace-pre-wrap wrap-break-word text-muted">{value}</dd>
  </div> : null
}

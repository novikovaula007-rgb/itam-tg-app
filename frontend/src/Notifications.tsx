import { useEffect, useRef, useState } from 'react'
import { request } from './api'
import type { NotificationInbox } from './api'

const date = new Intl.DateTimeFormat('ru-RU', {
  dateStyle: 'medium', timeStyle: 'short', timeZone: 'Europe/Moscow',
})

export function Notifications({ headers, onUnread }: { headers: Headers; onUnread: (count: number) => void }) {
  const [inbox, setInbox] = useState<NotificationInbox | null>(null)
  const [error, setError] = useState('')
  const [pending, setPending] = useState<string | null>(null)
  const [retry, setRetry] = useState(0)
  const requestVersion = useRef(0)
  const signedIn = headers.has('Authorization') || headers.has('X-Demo-User')

  useEffect(() => {
    if (!signedIn) return
    const controller = new AbortController()
    async function refresh() {
      const version = ++requestVersion.current
      try {
        const updated = await request<NotificationInbox>('/notifications', { headers, signal: controller.signal })
        if (controller.signal.aborted || version !== requestVersion.current) return
        setInbox(updated)
        onUnread(updated.unread)
        setError('')
      } catch (issue) {
        if (!controller.signal.aborted && version === requestVersion.current) setError((issue as Error).message)
      }
    }
    void refresh()
    const timer = window.setInterval(() => void refresh(), 15000)
    window.addEventListener('focus', refresh)
    return () => {
      controller.abort()
      window.clearInterval(timer)
      window.removeEventListener('focus', refresh)
    }
  }, [headers, onUnread, retry, signedIn])

  async function markRead(id: string) {
    if (pending) return
    setPending(id)
    setError('')
    try {
      const updated = await request<NotificationInbox>('/notifications/' + encodeURIComponent(id) + '/read', { method: 'PUT', headers })
      // Discard any polling request that may have read the previous state.
      requestVersion.current++
      setInbox(updated)
      onUnread(updated.unread)
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setPending(null)
    }
  }

  return <section className="mx-auto max-w-2xl space-y-4" aria-labelledby="notifications-title">
    <h1 className="section-title" id="notifications-title">Уведомления</h1>
    {!signedIn && <p className="card p-5 text-muted">Откройте Mini App через Telegram, чтобы увидеть сообщения.</p>}
    {error && <div className="card space-y-3 p-5">
      <p className="error" role="alert">{error}</p>
      <button type="button" className="button secondary" onClick={() => {
        setError('')
        setRetry((value) => value + 1)
      }}>Обновить</button>
    </div>}
    {signedIn && !inbox && !error && <p className="text-muted" role="status">Загружаем уведомления…</p>}
    {inbox && (inbox.items.length ? <ul className="list-none space-y-3">
      {inbox.items.map((item) => <li className="card space-y-3 p-5" key={item.id}>
        <div className="flex flex-wrap items-center gap-2">
          <h2 className="wrap-break-word text-lg font-bold">{item.senderName}</h2>
          {!item.readAt && <span className="status">Новое</span>}
        </div>
        <time className="text-sm text-muted" dateTime={item.createdAt}>{date.format(new Date(item.createdAt))} МСК</time>
        {item.activityId && item.activityTitle && <a className="text-link block wrap-break-word" href={'#activity/' + item.activityId}>
          По активности «{item.activityTitle}» ↗
        </a>}
        <p className="whitespace-pre-line wrap-break-word">{item.text}</p>
        {(!item.readAt || item.replyRef) && <div className="flex flex-wrap items-center gap-3">
          {item.replyRef && <a className="text-link" href={`#person/${item.replyRef}/notifications`}>Ответить ↗</a>}
          {!item.readAt && <button className="button secondary" type="button" disabled={pending !== null}
            onClick={() => void markRead(item.id)}>{pending === item.id ? 'Отмечаем…' : 'Отметить прочитанным'}</button>}
        </div>}
      </li>)}
    </ul> : <p className="card p-5 text-muted">Здесь будут входящие сообщения.</p>)}
  </section>
}

import { useEffect, useState } from 'react'
import { request } from './api'
import type { MentorRequests, MentorRequestStatus } from './api'
import { useLocale } from './Locale'
import { PeopleDirectory } from './PeopleDirectory'
import { MentorRequestBadge } from './MentorRequestBadge'

type View = 'directory' | 'outgoing' | 'incoming'
const views = [
  { id: 'directory', href: '#mentors', label: 'Найти ментора' },
  { id: 'outgoing', href: '#mentors/requests', label: 'Мои заявки' },
  { id: 'incoming', href: '#mentors/incoming', label: 'Входящие' },
] as const

export function Mentors({ view, headers }: { view: View; headers: Headers }) {
  const { t } = useLocale()
  return <section className="space-y-5">
    <h1 className="section-title">{t("Менторы")}</h1>
    <div className={view === 'directory' ? 'search-tabs' : undefined}>
      <nav className="filters w-fit" aria-label={t("Разделы менторства")}>
        {views.map((option) => <a key={option.id} href={option.href}
          aria-current={option.id === view ? 'page' : undefined}>{t(option.label)}</a>)}
      </nav>
    </div>
    {view === 'directory' ? <PeopleDirectory kind="mentors" headers={headers} /> :
      <MentorRequestList view={view} headers={headers} />}
  </section>
}

function MentorRequestList({ view, headers }: { view: 'outgoing' | 'incoming'; headers: Headers }) {
  const { language, t } = useLocale()
  const [result, setResult] = useState<MentorRequests | { error: string } | null>(null)
  const [retry, setRetry] = useState(0)
  const [confirmRef, setConfirmRef] = useState('')
  const [withdrawing, setWithdrawing] = useState(false)
  const [withdrawError, setWithdrawError] = useState('')
  const signedIn = headers.has('Authorization') || headers.has('X-Demo-User')

  useEffect(() => {
    if (!signedIn) return
    const controller = new AbortController()
    request<MentorRequests>('/mentor-requests', { headers, signal: controller.signal }).then((requests) => {
      if (!controller.signal.aborted) setResult(requests)
    }, (issue: Error) => {
      if (!controller.signal.aborted) setResult({ error: issue.message })
    })
    return () => controller.abort()
  }, [headers, retry, signedIn, view])

  function refresh() {
    setResult(null)
    setConfirmRef('')
    setWithdrawError('')
    setRetry((value) => value + 1)
  }

  async function withdraw(ref: string) {
    if (withdrawing) return
    setWithdrawing(true)
    setWithdrawError('')
    try {
      const { status } = await request<{ status: MentorRequestStatus }>('/mentor-requests/' + encodeURIComponent(ref), {
        method: 'DELETE', headers,
      })
      setResult((current) => current && !('error' in current)
        ? { ...current, outgoing: current.outgoing.map((item) => item.profileRef === ref ? { ...item, status } : item) }
        : current)
      setConfirmRef('')
    } catch (issue) {
      setWithdrawError((issue as Error).message)
    } finally {
      setWithdrawing(false)
    }
  }

  if (!signedIn) return <p className="card p-5 text-muted">{t("Откройте мини-приложение через Telegram, чтобы увидеть менторов и заявки.")}</p>
  if (!result) return <p role="status" className="text-muted">{t("Загружаем заявки…")}</p>
  if ('error' in result) return <div className="card space-y-3 p-5">
    <p className="error" role="alert">{t(result.error)}</p>
    <button type="button" className="button secondary" onClick={refresh}>{t("Повторить")}</button>
  </div>
  const items = result[view]
  const incoming = view === 'incoming'
  const date = new Intl.DateTimeFormat(language, { dateStyle: 'medium' })
  return <div className="space-y-3">
    <button type="button" className="button secondary" onClick={refresh} disabled={withdrawing}>{t("Обновить")}</button>
    {withdrawError && <p className="error" role="alert">{t(withdrawError)}</p>}
    {items.length ? <ul className="grid list-none gap-3 md:grid-cols-2">
      {items.map((item) => <li key={item.profileRef ?? `${item.createdAt}-${item.name}-${item.topic}`} className="card space-y-3 p-5">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2 className="font-bold wrap-break-word">{item.name}</h2>
          <time className="text-sm text-muted" dateTime={item.createdAt}>{date.format(new Date(item.createdAt))}</time>
        </div>
        <p className="whitespace-pre-line wrap-break-word">{item.topic}</p>
        <MentorRequestBadge status={item.status} />
        {item.profileRef && <div className="flex flex-wrap items-center gap-3">
          <a className="text-link inline-flex" href={`#person/${item.profileRef}/mentors`}>{t("Открыть профиль ↗")}</a>
          {!incoming && (item.status === 'pending' || item.status === 'accepted') && confirmRef !== item.profileRef &&
            <button type="button" className="button secondary" disabled={withdrawing} onClick={() => {
              setWithdrawError('')
              setConfirmRef(item.profileRef ?? '')
            }}>{t("Отозвать заявку")}</button>}
        </div>}
        {!incoming && item.profileRef && confirmRef === item.profileRef &&
          <div className="space-y-2">
            <p className="text-sm font-bold">{t("Отозвать эту заявку?")}</p>
            <div className="flex flex-wrap gap-2">
              <button type="button" className="button secondary" disabled={withdrawing}
                onClick={() => setConfirmRef('')}>{t("Отмена")}</button>
              <button type="button" className="button primary" disabled={withdrawing}
                onClick={() => void withdraw(confirmRef)}>{t(withdrawing ? "Отзываем…" : "Отозвать")}</button>
            </div>
          </div>}
      </li>)}
    </ul> : <p className="card p-5 text-muted">
      {t(incoming ? "У вас пока нет входящих заявок." : "Вы ещё не отправляли заявки менторам.")}
    </p>}
  </div>
}

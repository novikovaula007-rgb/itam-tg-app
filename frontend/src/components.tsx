import type { FormEvent, MouseEvent, ReactNode } from 'react'
import { useState } from 'react'
import { recordProgress } from './api'
import type { Activity, Listing, Progress } from './api'
import { ActivityOrganizer } from './ActivityOrganizer'
import { readQR, telegram } from './telegram'

const date = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'Europe/Moscow',
  day: 'numeric',
  month: 'long',
  year: 'numeric',
})
const time = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'Europe/Moscow',
  hour: '2-digit',
  minute: '2-digit',
})

function schedule(activity: Activity) {
  const start = new Date(activity.startsAt)
  const end = new Date(activity.endsAt)
  const endDate = date.format(start) !== date.format(end) ? date.format(end) + ', ' : ''
  return date.format(start) + ', ' + time.format(start) + ' — ' + endDate + time.format(end) + ' МСК'
}

export function KindLabel({ activity }: { activity: Activity }) {
  return (
    <span className={activity.kind === 'event' ? 'kind kind-event' : 'kind kind-course'}>
      {activity.kind === 'event' ? 'Мероприятие' : 'Курс'}
    </span>
  )
}

function Status({ progress }: { progress: Progress }) {
  if (progress.checkedInAt) return <span className="status">✓ Посещение отмечено</span>
  if (progress.registeredAt) return <span className="status">✓ Вы записаны</span>
  return null
}

export function Cards({ items }: { items: (Listing & { reason?: string })[] }) {
  return (
    <div className="grid gap-3.5 md:grid-cols-2">
      {items.map(({ activity, progress, reason }) => (
        <a key={activity.id} href={'#activity/' + activity.id} className="card group flex flex-col gap-3.5 p-5 sm:p-6">
          <div className="flex flex-wrap items-center gap-2">
            <KindLabel activity={activity} />
            {activity.example && <span className="kind kind-example">Тестовый пример</span>}
            <Status progress={progress} />
          </div>
          <h3 className="pr-3 text-xl font-bold tracking-tight sm:text-2xl">{activity.title}</h3>
          {reason && <p className="text-sm font-medium text-muted">{reason}</p>}
          <div className="mt-auto flex items-end justify-between gap-2 pt-1">
            <div className="space-y-1 text-sm text-muted">
              <p>{schedule(activity)}</p>
              <p>{activity.location}</p>
            </div>
            <span className="card-arrow" aria-hidden="true">
              ↗
            </span>
          </div>
        </a>
      ))}
    </div>
  )
}

function handleExternal(event: MouseEvent<HTMLAnchorElement>, url: string) {
  if (!telegram?.initData || !telegram.openLink || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey)
    return
  telegram.openLink(url)
  event.preventDefault()
}

export const itamURL = 'https://itatmisis.ru/'

export function ExternalLink({
  url,
  children,
  className,
}: {
  url: string
  children: ReactNode
  className?: string
}) {
  return (
    <a className={className} href={url} target="_blank" rel="noreferrer" onClick={(event) => handleExternal(event, url)}>
      {children}
    </a>
  )
}

export function Services({ mentorshipURL }: { mentorshipURL: string }) {
  return (
    <div className="grid gap-3.5 sm:grid-cols-2">
      <article className="card flex flex-col items-start gap-3 p-5 sm:p-6">
        <h3 className="text-xl font-bold">Менторская программа</h3>
        <p className="grow text-sm text-muted">Найдите наставника и обсудите свой учебный или карьерный план.</p>
        <ExternalLink className="text-link" url={mentorshipURL}>
          {mentorshipURL === itamURL ? 'Узнать на сайте ITAM' : 'Открыть программу'} ↗
        </ExternalLink>
      </article>
      <article className="card flex flex-col items-start gap-3 p-5 sm:p-6">
        <h3 className="text-xl font-bold">Клубы и сообщества</h3>
        <p className="grow text-sm text-muted">Посмотрите, какие клубы и другие инициативы есть в ITAM.</p>
        <ExternalLink className="text-link" url={itamURL}>
          Открыть сайт ITAM ↗
        </ExternalLink>
      </article>
    </div>
  )
}

interface DetailProps {
  item: Listing
  headers: Headers
  code?: string
  onScan: () => void
  onProgress: (id: string, progress: Progress) => void
}

export function ActivityDetail({ item, headers, code, onScan, onProgress }: DetailProps) {
  const { activity, progress, registrationOpen, checkInOpen } = item
  const canRegister = headers.has('Authorization') || headers.has('X-Demo-User')
  const [input, setInput] = useState<string | null>(null)
  const [pending, setPending] = useState(false)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')

  async function save(action: 'registration' | 'checkin', value?: string) {
    if (pending) return
    setError('')
    setNotice('')
    let checkInCode: string | undefined
    if (action === 'checkin') {
      const target = readQR(value || '')
      if (!target?.code || target.id !== activity.id) {
        setError('Введите актуальный код этой активности или отсканируйте её QR-код.')
        return
      }
      checkInCode = target.code
    }
    setPending(true)
    try {
      const updated = await recordProgress(activity.id, action, headers, checkInCode)
      setNotice(action === 'registration' ? 'Запись подтверждена.' : 'Посещение подтверждено.')
      onProgress(activity.id, updated)
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setPending(false)
    }
  }

  function submitCode(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    void save('checkin', input?.trim() ?? code)
  }

  return (
    <section className="mx-auto max-w-2xl">
      <a className="text-link mb-4 inline-flex" href="#catalog">
        ← Все активности
      </a>
      <article className="card space-y-5 p-5 sm:p-8">
        <div className="flex flex-wrap gap-2">
          <KindLabel activity={activity} />
          {activity.example && <span className="kind kind-example">Тестовый пример</span>}
          <Status progress={progress} />
        </div>
        <h1 className="text-3xl font-bold tracking-tight sm:text-4xl">{activity.title}</h1>
        <dl className="detail-meta grid gap-3 p-4 sm:grid-cols-2">
          <div>
            <dt>Когда</dt>
            <dd>{schedule(activity)}</dd>
          </div>
          <div>
            <dt>Где</dt>
            <dd>{activity.location}</dd>
          </div>
        </dl>
        <p className="whitespace-pre-line leading-relaxed text-muted">{activity.description}</p>
        <div className="action-area space-y-3">
          {progress.registeredAt && (
            <p className="text-sm text-muted">
              Запись подтверждена · {date.format(new Date(progress.registeredAt))},{' '}
              {time.format(new Date(progress.registeredAt))} МСК
            </p>
          )}
          {progress.checkedInAt && (
            <p className="text-sm text-muted">
              Посещение подтверждено · {date.format(new Date(progress.checkedInAt))},{' '}
              {time.format(new Date(progress.checkedInAt))} МСК
            </p>
          )}

          {!progress.registeredAt &&
            (registrationOpen ? (
              canRegister ? (
                <button
                  type="button"
                  className="button primary"
                  disabled={pending}
                  onClick={() => void save('registration')}
                >
                  {pending ? 'Записываем…' : 'Записаться'}
                </button>
              ) : (
                <p className="text-muted">Откройте мини-приложение через Telegram, чтобы записаться.</p>
              )
            ) : (
              <p className="text-muted">Регистрация завершена.</p>
            ))}

          {progress.registeredAt &&
            !progress.checkedInAt &&
            (checkInOpen ? (
              <form onSubmit={submitCode} className="space-y-3">
                <h2 className="text-lg font-bold">Отметить посещение</h2>
                <div className="flex flex-wrap items-end gap-2">
                  <div className="min-w-[13rem] flex-1">
                    <label className="field-label" htmlFor="checkin-code">
                      Код организатора
                    </label>
                    <input
                      className="field w-full"
                      id="checkin-code"
                      autoComplete="off"
                      autoCapitalize="none"
                      value={input ?? code ?? ''}
                      onChange={(event) => setInput(event.target.value)}
                      maxLength={512}
                      placeholder="Вставьте код или ссылку"
                    />
                  </div>
                  <button type="button" className="button secondary" onClick={onScan}>
                    Сканировать QR
                  </button>
                </div>
                <button type="submit" className="button primary" disabled={pending || !(input?.trim() ?? code)}>
                  {pending ? 'Подтверждаем…' : 'Подтвердить посещение'}
                </button>
              </form>
            ) : (
              <p className="text-muted">Чекин открыт с 30 минут до начала и до окончания активности.</p>
            ))}

          <div aria-live="polite" className="sr-only">
            {notice}
          </div>
          {error && (
            <p role="alert" className="error">
              {error}
            </p>
          )}
        </div>
      </article>
      <ActivityOrganizer activityId={activity.id} headers={headers} />
    </section>
  )
}
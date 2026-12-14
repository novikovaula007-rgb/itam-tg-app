import { useLocale } from './Locale'
import type { FormEvent, MouseEvent, ReactNode } from 'react'
import { useState } from 'react'
import { recordProgress } from './api'
import type { Activity, Listing, Progress } from './api'
import { ActivityOrganizer } from './ActivityOrganizer'
import { readQR, telegram } from './telegram'

const timeZone = 'Europe/Moscow'
const time = new Intl.DateTimeFormat('ru-RU', { timeZone, hour: '2-digit', minute: '2-digit' })
const dates = {
  ru: new Intl.DateTimeFormat('ru-RU', { timeZone, day: 'numeric', month: 'long', year: 'numeric' }),
  en: new Intl.DateTimeFormat('en-GB', { timeZone, day: 'numeric', month: 'long', year: 'numeric' }),
}

function schedule(activity: Activity, language: keyof typeof dates) {
  const date = dates[language]
  const start = new Date(activity.startsAt)
  return date.format(start) + ', ' + time.format(start) + (language === 'en' ? ' MSK' : ' МСК')
}

export function NextRegistration({ item, onScan }: { item: Listing; onScan: () => void }) {
  const { language, t } = useLocale()
  const { activity, checkInOpen } = item
  const href = '#activity/' + activity.id

  return (
    <section className="card next-registration p-4 sm:p-5" aria-labelledby="next-registration-title">
      <div className="min-w-0 space-y-1">
        <h2 className="next-registration-label" id="next-registration-title">{t("Ближайшее у меня")}</h2>
        <a className="next-registration-name" href={href}>{activity.title}</a>
        <p className="text-sm text-muted">{schedule(activity, language)}{activity.location && ' · ' + activity.location}</p>
      </div>
      {checkInOpen ? <button className="button primary" type="button" onClick={onScan}>{t("Отметить посещение")}</button>
        : <a className="button secondary" href={href}>{t("Открыть карточку")}</a>}
    </section>
  )
}

export function KindLabel({ activity }: { activity: Activity }) {
  const { t } = useLocale()
  return (
    <span className={activity.kind === 'event' ? 'kind kind-event' : 'kind kind-course'}>
      {activity.kind === 'event' ? t("Событие") : t("Курс")}
    </span>
  )
}

function Status({ progress }: { progress: Progress }) {
  const { t } = useLocale()
  if (progress.checkedInAt) return <span className="status">{t("✓ Посещение отмечено")}</span>
  if (progress.registeredAt) return <span className="status">{t("✓ Вы записаны")}</span>
  return null
}

function ActivityArt({ kind }: { kind: Activity['kind'] }) {
  const file = kind === 'course' ? 'courses.png' : 'events.png'
  return <img className="activity-art" src={'/home/' + file} width="64" height="48" alt="" />
}

function courseColor(activity: Activity) {
  if (activity.kind !== 'course') return undefined

  let hash = 2166136261
  for (const character of activity.id) hash = Math.imul(hash ^ character.charCodeAt(0), 16777619)
  return (hash >>> 0) % 7
}

function EventCover({ url }: { url: string }) {
  return <img className="activity-cover" src={url} alt="" decoding="async" />
}

function EventDay({ startsAt, language }: { startsAt: string; language: keyof typeof dates }) {
  const date = new Date(startsAt)
  const locale = language === 'en' ? 'en-GB' : 'ru-RU'
  return <time className="activity-card-day" dateTime={startsAt} aria-label={dates[language].format(date)}>
    <strong>{date.toLocaleString(locale, { day: 'numeric', timeZone })}</strong>
    <span>{date.toLocaleString(locale, { month: 'short', timeZone }).replace(/\.$/, '')}</span>
  </time>
}

export function Cards({ items }: { items: (Listing & { reason?: string })[] }) {
  const { language } = useLocale()
  return (
    <div className="grid gap-3.5 md:grid-cols-2">
      {items.map(({ activity, progress, reason }) => (
        <a key={activity.id} href={'#activity/' + activity.id}
          data-activity={activity.id} data-course-color={courseColor(activity)}
          className={'card activity-visual activity-card activity-' + activity.kind +
            (activity.coverUrl ? ' activity-card-covered' : '')}>
          {activity.coverUrl && <EventCover url={activity.coverUrl} />}
          {activity.coverUrl && <EventDay startsAt={activity.startsAt} language={language} />}
          <div className="activity-card-copy">
            <div className="flex flex-wrap items-center gap-1.5">
              <KindLabel activity={activity} />
              <Status progress={progress} />
            </div>
            <h3 className="activity-title">{activity.title}</h3>
            {reason && <p className="text-sm font-medium text-muted">{reason}</p>}
            <div className="space-y-1 text-sm text-muted">
              {activity.coverUrl ? <p>{time.format(new Date(activity.startsAt))}{language === 'en' ? ' MSK' : ' МСК'}
                {activity.location && ' · ' + activity.location}</p> : <>
                <p>{schedule(activity, language)}</p>
                {activity.location && <p>{activity.location}</p>}
              </>}
            </div>
            {activity.coverUrl && activity.description && <p className="activity-card-summary">{activity.description}</p>}
          </div>
          {!activity.coverUrl && <ActivityArt kind={activity.kind} />}
          <span className="poster-arrow" aria-hidden="true">↗</span>
        </a>
      ))}
    </div>
  )
}

function handleExternal(event: MouseEvent<HTMLAnchorElement>, url: string) {
  if (!telegram?.initData || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
  const open = url.startsWith('https://t.me/') && telegram.openTelegramLink ? telegram.openTelegramLink : telegram.openLink
  if (!open) return
  open.call(telegram, url)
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

interface DetailProps {
  item: Listing
  headers: Headers
  code?: string
  onScan: () => void
  onProgress: (id: string, progress: Progress) => void
}

export function ActivityDetail({ item, headers, code, onScan, onProgress }: DetailProps) {
  const { language, t } = useLocale()
  const { activity, progress, registrationOpen, checkInOpen } = item
  const canRegister = headers.has('Authorization') || headers.has('X-Demo-User')
  const [input, setInput] = useState<string | null>(null)
  const [pending, setPending] = useState<Parameters<typeof recordProgress>[1] | null>(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  async function save(action: NonNullable<typeof pending>, value?: string) {
    if (pending) return
    setError('')
    setNotice('')
    let checkInCode: string | undefined
    if (action === 'checkin') {
      const target = readQR(value || '')
      if (!target?.code || target.id !== activity.id) {
        setError(t("Введите актуальный код этой активности или отсканируйте её QR-код."))
        return
      }
      checkInCode = target.code
    }
    setPending(action)
    try {
      const updated = await recordProgress(activity.id, action, headers, checkInCode)
      onProgress(activity.id, updated)
      if (action === 'cancel') setNotice('Запись отменена.')
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setPending(null)
    }
  }

  function submitCode(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    void save('checkin', input?.trim() ?? code)
  }

  return (
    <section className="mx-auto max-w-2xl">
      <a className="text-link mb-4 inline-flex" href={activity.kind === 'course' ? '#courses' : '#events'}>← {t(activity.kind === 'course' ? "Курсы" : "События")}</a>
      <article className={'card activity-detail space-y-5 p-5 sm:p-8 activity-' + activity.kind}
        data-activity={activity.id} data-course-color={courseColor(activity)}>
        <div className={'activity-visual activity-hero' +
            (activity.coverUrl ? ' activity-hero-covered' : '')}>
          {activity.coverUrl && <EventCover url={activity.coverUrl} />}
          <div className="min-w-0 space-y-2.5">
            <KindLabel activity={activity} />
            <h1 className="activity-title">{activity.title}</h1>
          </div>
          {!activity.coverUrl && <ActivityArt kind={activity.kind} />}
        </div>
        <div className={progress.registeredAt ? "activity-confirmation" : undefined}>
          {progress.registeredAt && (
            <p className="activity-confirmation-title" role="status">
              {t(progress.checkedInAt ? '✓ Посещение отмечено' : '✓ Вы записаны')}
            </p>
          )}
          <dl className="detail-meta grid gap-3 p-4 sm:grid-cols-2">
            <div>
              <dt>{t("Начало")}</dt>
              <dd>{schedule(activity, language)}</dd>
            </div>
            {activity.location && <div>
              <dt>{t("Где")}</dt>
              <dd>{activity.location}</dd>
            </div>}
          </dl>
          {progress.checkedInAt && (
            <div className="activity-confirmation-history">
              <p className="text-sm text-muted">{t("Посещение подтверждено ·")}{" "}{dates[language].format(new Date(progress.checkedInAt))},{' '}
                {time.format(new Date(progress.checkedInAt))} {language === "en" ? "MSK" : "МСК"}
              </p>
              <a className="text-link" href="#profile/visits">{t("Посмотреть историю")}</a>
            </div>
          )}
        </div>
        {activity.description && <p className="whitespace-pre-line leading-relaxed text-muted">{activity.description}</p>}
        {!progress.checkedInAt && <div className="action-area space-y-3">
          {!progress.registeredAt &&
            (registrationOpen ? (
              canRegister ? <>
                <button
                  type="button"
                  className="button primary"
                  disabled={pending !== null}
                  onClick={() => void save('registration')}
                >
                  {pending === 'registration' ? t("Записываемся…") : t("Записаться")}
                </button>
                <p className="text-sm text-muted">{t("Администратор увидит ваше имя и Telegram-ник в списке записавшихся.")}</p>
              </> : (
                <p className="text-muted">{t("Откройте мини-приложение через Telegram, чтобы записаться.")}</p>
              )
            ) : (
              <p className="text-muted">{t("Регистрация завершена.")}</p>
            ))}

          {progress.registeredAt && canRegister && (
            <button type="button" className="button secondary" disabled={pending !== null}
              onClick={() => void save('cancel')}>
              {t(pending === 'cancel' ? "Отменяем запись…" : "Отменить запись")}
            </button>
          )}

          {progress.registeredAt && !activity.provisional &&
            (checkInOpen ? (
              <form onSubmit={submitCode} className="space-y-3">
                <h2 className="text-lg font-bold">{t("Отметить посещение")}</h2>
                <div className="flex flex-wrap items-end gap-2">
                  <div className="min-w-[13rem] flex-1">
                    <label className="field-label" htmlFor="checkin-code">{t("Код организатора")}</label>
                    <input
                      className="field w-full"
                      id="checkin-code"
                      autoComplete="off"
                      autoCapitalize="none"
                      value={input ?? code ?? ''}
                      onChange={(event) => setInput(event.target.value)}
                      maxLength={512}
                      placeholder={t("Вставьте код или ссылку")}
                    />
                  </div>
                  <button type="button" className="button secondary" onClick={onScan}>
                    {t("Сканировать QR")}
                  </button>
                </div>
                <button type="submit" className="button primary" disabled={pending !== null || !(input?.trim() ?? code)}>
                  {pending === 'checkin' ? t("Подтверждаем…") : t("Подтвердить посещение")}
                </button>
              </form>
            ) : (
              <p className="text-muted">{t("Чекин открыт за 30 минут до начала и в течение 90 минут после него.")}</p>
            ))}

          {notice && <p className="text-sm text-muted" role="status">{t(notice)}</p>}
          {error && (
            <p role="alert" className="error">
              {t(error)}
            </p>
          )}
        </div>}
      </article>
      <ActivityOrganizer activityId={activity.id} headers={headers} />
    </section>
  )
}

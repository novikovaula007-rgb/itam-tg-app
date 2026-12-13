import { Avatar } from './Avatar'
import { ExternalLink } from './components'
import { useLocale } from './Locale'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { request } from './api'
import type { PublicProfileData } from './api'

const profilePath = /^person\/([A-Za-z0-9_-]{1,60})(?:\/(people|mentors|search))?$/

export function openedProfile(page: string) {
  const match = profilePath.exec(page)
  return match ? { ref: match[1], origin: match[2] ?? 'people' } : null
}

export function PublicProfile({ reference, origin, headers }: { reference: string; origin: 'people' | 'mentors'; headers: Headers }) {
  const { t } = useLocale()
  const [profile, setProfile] = useState<PublicProfileData | null>(null)
  const [loadError, setLoadError] = useState('')
  const [retry, setRetry] = useState(0)
  const path = '/profiles/' + encodeURIComponent(reference)
  useEffect(() => {
    const controller = new AbortController()
    request<PublicProfileData>(path, { headers, signal: controller.signal }).then((result) => {
      if (!controller.signal.aborted) setProfile(result)
    }, (issue: Error) => {
      if (!controller.signal.aborted) setLoadError(issue.message)
    })
    return () => controller.abort()
  }, [headers, path, retry])

  return <section className="mx-auto max-w-2xl space-y-4" aria-label={t("Профиль участника")}>
    <a className="text-link inline-flex" href={'#' + origin}>← {t(origin === "mentors" ? "Менторы" : "Люди")}</a>
    {loadError ? <div className="card space-y-3 p-5">
      <p className="error" role="alert">{t(loadError)}</p>
      <button type="button" className="button secondary" onClick={() => {
        setLoadError('')
        setRetry((value) => value + 1)
      }}>{t("Повторить")}</button>
    </div> : !profile ? <p className="text-muted" role="status">{t("Загружаем профиль…")}</p> : <>
      <article className="card space-y-4 p-5 sm:p-6">
        <div className="flex items-center gap-3">
          <Avatar className="person-monogram shrink-0" name={profile.displayName} photoUrl={profile.photoUrl} />
          <h1 className="section-title min-w-0 wrap-break-word">{profile.displayName}</h1>
        </div>
        {profile.studyGroup && <div className="space-y-1">
          <h2 className="font-bold">{t("Учебная группа")}</h2>
          <p className="wrap-break-word text-muted">{profile.studyGroup}</p>
        </div>}
        {profile.availableToMentor && <span className="status">{t("Может быть наставником")}</span>}
        {profile.about && <div className="space-y-1">
          <h2 className="font-bold">{t("Коротко о себе")}</h2>
          <p className="whitespace-pre-line wrap-break-word text-muted">{profile.about}</p>
        </div>}
        {profile.mentorBio && <div className="space-y-1">
          <h2 className="font-bold">{t("О менторе")}</h2>
          <p className="whitespace-pre-line wrap-break-word text-muted">{profile.mentorBio}</p>
        </div>}
        {!profile.availableToMentor && profile.telegramUsername && <div className="flex flex-wrap items-center gap-3">
          <span className="wrap-break-word text-muted">@{profile.telegramUsername}</span>
          <ExternalLink className="button secondary" url={'https://t.me/' + profile.telegramUsername}>
            {t("Написать в Telegram")}
          </ExternalLink>
        </div>}
        {(profile.interests.length > 0 || profile.skills.length > 0) && <dl className="space-y-3">
          {profile.interests.length > 0 && <div><dt className="font-bold">{t("Интересы")}</dt>
            <dd className="wrap-break-word text-muted">{profile.interests.join(', ')}</dd></div>}
          {profile.skills.length > 0 && <div><dt className="font-bold">{t("Навыки")}</dt>
            <dd className="wrap-break-word text-muted">{profile.skills.join(', ')}</dd></div>}
        </dl>}
      </article>
      {profile.canApply && <MentorRequestForm reference={reference} profile={profile} headers={headers} />}
    </>}
  </section>
}


function MentorRequestForm({ reference, profile, headers }: {
  reference: string
  profile: PublicProfileData
  headers: Headers
}) {
  const { t } = useLocale()
  const [sent, setSent] = useState(Boolean(profile.mentorRequestSent))
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending) return
    const data = new FormData(event.currentTarget)
    const requestHeaders = new Headers(headers)
    requestHeaders.set('Content-Type', 'application/json')
    setError('')
    setPending(true)
    try {
      await request('/mentor-requests/' + encodeURIComponent(reference), {
        method: 'PUT',
        headers: requestHeaders,
        body: JSON.stringify({ name: data.get('name'), topic: data.get('topic') }),
      })
      setSent(true)
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setPending(false)
    }
  }

  return <section className="card space-y-4 p-5 sm:p-6" aria-labelledby="mentor-form-title">
    <h2 className="font-bold text-lg" id="mentor-form-title">{t(sent ? "Заявка отправлена" : "Заявка ментору")}</h2>
    {sent ? <a className="text-link inline-flex" href="#mentors/requests">{t("Мои заявки")} ›</a>
      : <form onSubmit={submit} className="space-y-4">
        <p className="text-sm text-muted">{t("Администраторы увидят заявку и данные твоей анкеты. Ментор увидит имя и тему, если принимает заявки в боте.")}</p>
        <label className="block">
          <span className="field-label">{t("Как к вам обращаться")}</span>
          <input className="field w-full" name="name" autoComplete="name" maxLength={60} required />
        </label>
        <label className="block">
          <span className="field-label">{t("С чем нужна помощь")}</span>
          <textarea className="field w-full" name="topic" rows={3} maxLength={500} required />
        </label>
        {error && <p className="error" role="alert">{t(error)}</p>}
        <button className="button primary" type="submit" disabled={pending}>{t(pending ? "Отправляем…" : "Отправить заявку")}</button>
      </form>}
  </section>
}

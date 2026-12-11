import { useEffect, useState } from 'react'
import { request } from './api'
import type { PublicProfileData } from './api'
import { MessageForm } from './MessageForm'

const profilePath = /^person\/([A-Za-z0-9_-]{1,60})(?:\/(people|mentors|search|notifications))?$/

export function openedProfile(page: string) {
  const match = profilePath.exec(page)
  return match ? { ref: match[1], origin: match[2] ?? 'people' } : null
}

export function PublicProfile({ reference, origin, headers }: { reference: string; origin: string; headers: Headers }) {
  const [profile, setProfile] = useState<PublicProfileData | null>(null)
  const [loadError, setLoadError] = useState('')
  const [retry, setRetry] = useState(0)
  const path = '/profiles/' + encodeURIComponent(reference)
  const back = origin === 'search' ? { href: '#catalog', label: 'К поиску' }
    : origin === 'notifications' ? { href: '#notifications', label: 'К уведомлениям' }
      : { href: '#recommendations/' + origin, label: 'К ленте' }

  useEffect(() => {
    const controller = new AbortController()
    request<PublicProfileData>(path, { headers, signal: controller.signal }).then((result) => {
      if (!controller.signal.aborted) setProfile(result)
    }, (issue: Error) => {
      if (!controller.signal.aborted) setLoadError(issue.message)
    })
    return () => controller.abort()
  }, [headers, path, retry])

  return <section className="mx-auto max-w-2xl space-y-4" aria-label="Профиль участника">
    <a className="text-link inline-flex" href={back.href}>← {back.label}</a>
    {loadError ? <div className="card space-y-3 p-5">
      <p className="error" role="alert">{loadError}</p>
      <button type="button" className="button secondary" onClick={() => {
        setLoadError('')
        setRetry((value) => value + 1)
      }}>Повторить</button>
    </div> : !profile ? <p className="text-muted" role="status">Загружаем профиль…</p> : <>
      <article className="card space-y-4 p-5 sm:p-6">
        <h1 className="section-title wrap-break-word">{profile.displayName}</h1>
        <div className="flex flex-wrap gap-2">
          {profile.example && <span className="kind border text-muted">Тестовый пример</span>}
          {profile.availableToMentor && <span className="status">Может быть наставником</span>}
        </div>
        {profile.bio && <p className="whitespace-pre-line wrap-break-word">{profile.bio}</p>}
        {profile.contacts && <div className="space-y-1">
          <h2 className="font-bold">Контакты</h2>
          <p className="wrap-break-word text-muted">{profile.contacts}</p>
        </div>}
        {(profile.interests.length > 0 || profile.skills.length > 0) && <dl className="space-y-3">
          {profile.interests.length > 0 && <div><dt className="font-bold">Интересы</dt>
            <dd className="wrap-break-word text-muted">{profile.interests.join(', ')}</dd></div>}
          {profile.skills.length > 0 && <div><dt className="font-bold">Навыки</dt>
            <dd className="wrap-break-word text-muted">{profile.skills.join(', ')}</dd></div>}
        </dl>}
      </article>
      {profile.canMessage ? <div className="card p-5 sm:p-6">
        <MessageForm path={path + '/messages'} headers={headers} />
      </div> : <p className="card p-5 text-sm text-muted">
        {profile.example ? 'Это тестовый профиль. Для отправки выберите участника с открытыми сообщениями.' : 'Сообщения для этого профиля недоступны.'}
      </p>}
    </>}
  </section>
}

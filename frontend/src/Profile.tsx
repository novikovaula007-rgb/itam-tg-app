import { useLocale } from './Locale'
import { TelegramAvatar } from './Avatar'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { request, setProfileVisibility } from './api'
import { ProfileVisibility } from './ProfileWelcome'
import { Cards } from './components'
import type { Listing, ProfileResponse, UserProfile } from './api'
import { telegram } from './telegram'

type ProfileDraft = Pick<UserProfile, 'displayName'> & {
  studyGroup: string
  fullName: string
  about: string
  interests: string
  skills: string
}

function toDraft(profile: UserProfile | null): ProfileDraft {
  return {
    displayName: profile?.displayName ?? '',
    studyGroup: profile?.studyGroup ?? '',
    fullName: profile?.fullName ?? '',
    about: profile?.about ?? '',
    interests: profile?.interests.join(', ') ?? '',
    skills: profile?.skills.join(', ') ?? '',
  }
}

export function Profile({ headers, items, activityError, onRetryActivities, initialView, canAdmin }: {
  headers: Headers
  items: Listing[] | null
  activityError: string
  onRetryActivities: () => void
  initialView: 'courses' | 'visits'
  canAdmin: boolean
}) {
  const { language, setLanguage, t } = useLocale()
  const [editing, setEditing] = useState(false)
  const [view, setView] = useState(initialView)
  const [stored, setStored] = useState<UserProfile | null | undefined>(undefined)
  const [draft, setDraft] = useState(() => toDraft(null))
  const [loadError, setLoadError] = useState('')
  const [retry, setRetry] = useState(0)
  const [pending, setPending] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [visibilityError, setVisibilityError] = useState('')
  const canEdit = headers.has('Authorization') || headers.has('X-Demo-User')
  const telegramUser = headers.has('Authorization') ? telegram?.initDataUnsafe?.user : undefined
  const telegramName = [telegramUser?.first_name, telegramUser?.last_name].filter(Boolean).join(' ').trim()
  const profileName = stored?.displayName || telegramName || t("Мой профиль")
  const username = telegramUser?.username

  useEffect(() => {
    if (!canEdit) return
    const controller = new AbortController()
    request<ProfileResponse>('/profile', { headers, signal: controller.signal }).then(({ profile }) => {
      if (controller.signal.aborted) return
      setStored(profile)
      setDraft(toDraft(profile))
    }, (issue: Error) => {
      if (!controller.signal.aborted) setLoadError(issue.message)
    })
    return () => controller.abort()
  }, [canEdit, headers, retry])

  async function changeVisibility(discoverable: boolean) {
    if (pending) return
    setPending(true)
    setVisibilityError('')
    try {
      const { profile } = await setProfileVisibility(headers, discoverable)
      setStored(profile)
      setDraft((current) => ({
        ...current,
        displayName: current.displayName || profile.displayName,
      }))
    } catch (issue) {
      setVisibilityError((issue as Error).message)
    } finally {
      setPending(false)
    }
  }

  function change<K extends keyof ProfileDraft>(field: K, value: ProfileDraft[K]) {
    setDraft((current) => ({ ...current, [field]: value }))
    setNotice('')
  }

  async function update(method: 'PUT' | 'DELETE') {
    if (pending) return
    setPending(true)
    setError('')
    setNotice('')
    const requestHeaders = new Headers(headers)
    let body: string | undefined
    if (method === 'PUT') {
      requestHeaders.set('Content-Type', 'application/json')
      body = JSON.stringify({
        ...draft,
        interests: draft.interests.split(','),
        skills: draft.skills.split(','),
        seekingMentor: stored?.seekingMentor ?? false,
        availableToMentor: stored?.availableToMentor ?? false,
      })
    }
    try {
      const { profile } = await request<ProfileResponse>('/profile', { method, headers: requestHeaders, body })
      setStored(profile)
      setDraft(toDraft(profile))
      setConfirmDelete(false)
      setNotice(method === 'DELETE' ? t("Профиль удалён.") : t("Профиль сохранён."))
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setPending(false)
    }
  }

  const activityItems = items?.filter(({ activity, progress }) =>
    view === 'courses' ? activity.kind === 'course' && progress.registeredAt : progress.checkedInAt
  )

  function toggleQuestionnaire() {
    setEditing(!editing)
    setDraft(toDraft(stored ?? null))
    setConfirmDelete(false)
    setError('')
    setNotice('')
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!confirmDelete) void update('PUT')
  }

  return <section className="mx-auto max-w-2xl space-y-4" aria-labelledby="profile-title">
    <h1 className="section-title" id="profile-title">{t("Профиль")}</h1>
    {canEdit && (
      <div className="card flex items-center gap-3 p-4 sm:p-6">
        <TelegramAvatar name={profileName} className="grid size-16 shrink-0 place-items-center overflow-hidden rounded-full bg-white/10 text-2xl font-bold" />
        <div className="min-w-0 grow">
          <p className="wrap-break-word text-lg font-bold">{profileName}</p>
          {username && <p className="wrap-break-word text-sm text-muted">@{username}</p>}
          {stored?.studyGroup && <p className="wrap-break-word text-sm text-muted">{stored.studyGroup}</p>}
          {canAdmin && <a className="text-link inline-flex" href="#admin">Админка</a>}
        </div>
        <button type="button" className="button secondary shrink-0" aria-expanded={editing}
          aria-controls="profile-questionnaire" disabled={pending} onClick={toggleQuestionnaire}>
          {editing ? t("Закрыть") : t("Анкета")}
        </button>
      </div>
    )}
    {canEdit && stored !== undefined && <>
      <ProfileVisibility checked={stored?.discoverable ?? false} disabled={pending || confirmDelete} onChange={(value) => void changeVisibility(value)} />
      {visibilityError && <p className="error" role="alert">{t(visibilityError)}</p>}
    </>}
    <div className="profile-languages" role="group" aria-label={t("Язык интерфейса")}>
      <button type="button" lang="ru" aria-pressed={language === 'ru'} onClick={() => setLanguage('ru')}>Русский</button>
      <button type="button" lang="en" aria-pressed={language === 'en'} onClick={() => setLanguage('en')}>English</button>
    </div>
    {canEdit && !editing && <>
      <div className="filters w-fit" role="group" aria-label={t("Активности профиля")}>
        <button type="button" aria-pressed={view === 'courses'} onClick={() => setView('courses')}>{t("Мои курсы")}</button>
        <button type="button" aria-pressed={view === 'visits'} onClick={() => setView('visits')}>{t("Посещения")}</button>
      </div>
      {activityError ? <div className="card space-y-3 p-5" role="alert">
        <p className="error">{t(activityError)}</p>
        <button type="button" className="button secondary" onClick={onRetryActivities}>{t("Повторить")}</button>
      </div> : !activityItems ? <p className="text-muted" role="status">{t("Загружаем активности…")}</p>
        : activityItems.length ? <Cards items={activityItems} />
          : <div className="card space-y-3 p-5">
            <p className="text-muted">{view === 'courses' ? t("Вы пока не записаны на курсы.") : t("Здесь появятся подтверждённые посещения.")}</p>
            {view === 'courses' && <a className="text-link" href="#courses">{t("Открыть курсы")}</a>}
          </div>}
    </>}
    {!canEdit ? <p className="card p-5 text-muted">{t("Откройте мини-приложение через Telegram, чтобы заполнить профиль.")}</p>
      : editing && <div id="profile-questionnaire">{loadError ? <div className="card space-y-3 p-5">
        <p className="error" role="alert">{t(loadError)}</p>
        <button type="button" className="button secondary" onClick={() => {
          setLoadError('')
          setRetry((value) => value + 1)
        }}>{t("Повторить")}</button>
      </div> : stored === undefined ? <p className="text-muted" role="status">{t("Загружаем профиль…")}</p>
        : <form className="card space-y-4 p-5 sm:p-6" onSubmit={submit}>
          <fieldset className="space-y-4" disabled={pending || confirmDelete}>
            <div>
              <label className="field-label" htmlFor="profile-name">{t("Имя в профиле")}</label>
              <input id="profile-name" className="field w-full" value={draft.displayName} maxLength={60}
                aria-describedby="profile-name-note" autoComplete="nickname" onChange={(event) => change('displayName', event.target.value)} required />
              <p className="mt-2 text-sm text-muted" id="profile-name-note">{t("Это имя видно в открытом профиле и поиске. Можно указать псевдоним.")}</p>
            </div>
            <div>
              <label className="field-label" htmlFor="profile-full-name">{t("ФИО")}</label>
              <input id="profile-full-name" className="field w-full" value={draft.fullName} maxLength={120}
                aria-describedby="profile-full-name-note" autoComplete="name" placeholder={t("Фамилия, имя и отчество (если есть)")}
                onChange={(event) => change('fullName', event.target.value)} />
              <p className="mt-2 text-sm text-muted" id="profile-full-name-note">{t("Необязательно. ФИО видно администраторам в списках записавшихся.")}</p>
            </div>
            <div>
              <label className="field-label" htmlFor="profile-study-group">{t("Учебная группа")}</label>
              <input id="profile-study-group" className="field w-full" value={draft.studyGroup} maxLength={40}
                autoComplete="off" placeholder={t("Например, БИВТ-24-1")} onChange={(event) => change('studyGroup', event.target.value)} />
            </div>
            <div>
              <label className="field-label" htmlFor="profile-about">{t("Коротко о себе")}</label>
              <textarea id="profile-about" className="field w-full resize-y" rows={3} value={draft.about} maxLength={400}
                aria-describedby="profile-about-note" placeholder={t("Чем занимаетесь и с какими вопросами к вам можно обратиться")}
                onChange={(event) => change('about', event.target.value)} />
              <p className="mt-2 text-sm text-muted" id="profile-about-note">{t("Описание видно другим участникам в открытом профиле.")}</p>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label className="field-label" htmlFor="profile-interests">{t("Интересы и темы")}</label>
                <input id="profile-interests" className="field w-full" value={draft.interests} maxLength={340}
                  placeholder={t("Python, дизайн, стажировки")} aria-describedby="profile-interests-note profile-tags-note"
                  onChange={(event) => change('interests', event.target.value)} />
                <p className="mt-2 text-sm text-muted" id="profile-interests-note">{t("По этим темам другие участники смогут найти ваш открытый профиль.")}</p>
              </div>
              <div>
                <label className="field-label" htmlFor="profile-skills">{t("Навыки")}</label>
                <input id="profile-skills" className="field w-full" value={draft.skills} maxLength={340}
                  placeholder="Go, Figma" aria-describedby="profile-tags-note"
                  onChange={(event) => change('skills', event.target.value)} />
              </div>
            </div>
            <p className="text-sm text-muted" id="profile-tags-note">{t("До 10 пунктов в каждом поле, через запятую.")}</p>
          </fieldset>
          <div className="flex flex-wrap gap-3">
            <button type="submit" className="button primary" disabled={pending || confirmDelete || !draft.displayName.trim()}>{t("Сохранить")}</button>
            {stored && !confirmDelete && <button type="button" className="button secondary" disabled={pending}
              onClick={() => { setConfirmDelete(true); setNotice(''); setError('') }}>{t("Удалить профиль")}</button>}
          </div>
          {confirmDelete && <div className="detail-meta space-y-3 rounded-xl p-4">
            <p>{t("Удалить анкету вместе с ФИО, учебной группой, описанием, интересами и навыками? Записи на события сохранятся.")}</p>
            <div className="flex flex-wrap gap-2">
              <button type="button" className="button secondary" disabled={pending} onClick={() => void update('DELETE')}>{t("Удалить")}</button>
              <button type="button" className="button secondary" disabled={pending}
                onClick={() => { setConfirmDelete(false); setError('') }}>{t("Отмена")}</button>
            </div>
          </div>}
          <p className="text-sm text-muted" role="status">{pending ? t("Сохраняем изменения…") : notice}</p>
          {error && <p className="error" role="alert">{t(error)}</p>}
        </form>}</div>}
  </section>
}

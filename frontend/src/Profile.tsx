import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { request } from './api'
import type { ProfileResponse, UserProfile } from './api'

type ProfileDraft = Omit<UserProfile, 'interests' | 'skills'> & { interests: string; skills: string }

function toDraft(profile: UserProfile | null): ProfileDraft {
  return {
    displayName: profile?.displayName ?? '',
    bio: profile?.bio ?? '',
    contacts: profile?.contacts ?? '',
    interests: profile?.interests.join(', ') ?? '',
    skills: profile?.skills.join(', ') ?? '',
    seekingMentor: profile?.seekingMentor ?? false,
    availableToMentor: profile?.availableToMentor ?? false,
    discoverable: profile?.discoverable ?? false,
    shareBio: profile?.shareBio ?? false,
    shareContacts: profile?.shareContacts ?? false,
    allowMessages: profile?.allowMessages ?? false,
  }
}

export function Profile({ headers }: { headers: Headers }) {
  const [stored, setStored] = useState<UserProfile | null | undefined>(undefined)
  const [draft, setDraft] = useState(() => toDraft(null))
  const [loadError, setLoadError] = useState('')
  const [retry, setRetry] = useState(0)
  const [pending, setPending] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const canEdit = headers.has('Authorization') || headers.has('X-Demo-User')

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
      body = JSON.stringify({ ...draft, interests: draft.interests.split(','), skills: draft.skills.split(',') })
    }
    try {
      const { profile } = await request<ProfileResponse>('/profile', { method, headers: requestHeaders, body })
      setStored(profile)
      setDraft(toDraft(profile))
      setConfirmDelete(false)
      setNotice(method === 'DELETE' ? 'Профиль удалён.' : 'Профиль сохранён.')
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setPending(false)
    }
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!confirmDelete) void update('PUT')
  }

  return <section className="mx-auto max-w-2xl space-y-4" aria-labelledby="profile-title">
    <h1 className="section-title" id="profile-title">Профиль</h1>
    {!canEdit ? <p className="card p-5 text-muted">Откройте мини-приложение через Telegram, чтобы заполнить профиль.</p>
      : loadError ? <div className="card space-y-3 p-5">
        <p className="error" role="alert">{loadError}</p>
        <button type="button" className="button secondary" onClick={() => {
          setLoadError('')
          setRetry((value) => value + 1)
        }}>Повторить</button>
      </div> : stored === undefined ? <p className="text-muted" role="status">Загружаем профиль…</p>
        : <form className="card space-y-4 p-5 sm:p-6" onSubmit={submit}>
          <p className="text-sm text-muted">Можно указать псевдоним. По умолчанию профиль виден только вам.</p>
          <fieldset className="space-y-4" disabled={pending || confirmDelete}>
            <div>
              <label className="field-label" htmlFor="profile-name">Имя или псевдоним</label>
              <input id="profile-name" className="field w-full" value={draft.displayName} maxLength={60}
                autoComplete="off" onChange={(event) => change('displayName', event.target.value)} required />
            </div>
            <div>
              <label className="field-label" htmlFor="profile-bio">О себе</label>
              <textarea id="profile-bio" className="field w-full resize-y" rows={3} value={draft.bio} maxLength={400}
                onChange={(event) => change('bio', event.target.value)} />
            </div>
            <div>
              <label className="field-label" htmlFor="profile-contacts">Контакты</label>
              <input id="profile-contacts" className="field w-full" value={draft.contacts} maxLength={200}
                aria-describedby="profile-contacts-note" autoComplete="off" placeholder="Например, @username"
                onChange={(event) => change('contacts', event.target.value)} />
              <p className="mt-2 text-sm text-muted" id="profile-contacts-note">Контакты видны только вам, пока вы отдельно не включите их показ.</p>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label className="field-label" htmlFor="profile-interests">Интересы</label>
                <input id="profile-interests" className="field w-full" value={draft.interests} maxLength={340}
                  placeholder="Робототехника, дизайн" aria-describedby="profile-tags-note"
                  onChange={(event) => change('interests', event.target.value)} />
              </div>
              <div>
                <label className="field-label" htmlFor="profile-skills">Навыки</label>
                <input id="profile-skills" className="field w-full" value={draft.skills} maxLength={340}
                  placeholder="Go, Figma" aria-describedby="profile-tags-note"
                  onChange={(event) => change('skills', event.target.value)} />
              </div>
            </div>
            <p className="text-sm text-muted" id="profile-tags-note">До 10 пунктов в каждом поле, через запятую.</p>
            <fieldset className="space-y-2">
              <legend className="field-label">Наставничество</legend>
              <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={draft.seekingMentor} onChange={(event) => change('seekingMentor', event.target.checked)} />
                Ищу наставника
              </label>
              <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={draft.availableToMentor} onChange={(event) => change('availableToMentor', event.target.checked)} />
                Могу быть наставником
              </label>
            </fieldset>
            <div className="space-y-2">
              <label className="flex items-center gap-2 text-sm font-bold">
                <input type="checkbox" checked={draft.discoverable} aria-describedby="profile-discovery-note" onChange={(event) => {
                  const discoverable = event.target.checked
                  setDraft((current) => ({
                    ...current, discoverable, shareBio: discoverable && current.shareBio,
                    shareContacts: discoverable && current.shareContacts,
                    allowMessages: discoverable && current.allowMessages,
                  }))
                  setNotice('')
                }} />
                Показывать мой профиль в поиске и рекомендациях
              </label>
              <p className="text-sm text-muted" id="profile-discovery-note">
                Другие участники смогут открыть ваш профиль и увидеть имя или псевдоним, интересы, навыки и готовность быть наставником. Общие записи на активности учитываются при подборе.
              </p>
              {draft.discoverable && <>
                <label className="flex items-center gap-2 text-sm">
                  <input type="checkbox" checked={draft.shareBio} onChange={(event) => change('shareBio', event.target.checked)} />
                  Показывать поле «О себе» в открытом профиле
                </label>
                <label className="flex items-center gap-2 text-sm">
                  <input type="checkbox" checked={draft.shareContacts} onChange={(event) => change('shareContacts', event.target.checked)} />
                  Показывать контакты в открытом профиле
                </label>
                <label className="flex items-center gap-2 text-sm">
                  <input type="checkbox" checked={draft.allowMessages} aria-describedby="profile-contact-note"
                    onChange={(event) => change('allowMessages', event.target.checked)} />
                  Получать сообщения от участников
                </label>
                <p className="text-sm text-muted" id="profile-contact-note">Сообщения появляются в уведомлениях Mini App. Чтобы получать копии от бота, нажмите «Старт» в чате с ним.</p>
              </>}
            </div>
          </fieldset>
          <div className="flex flex-wrap gap-3">
            <button type="submit" className="button primary" disabled={pending || confirmDelete || !draft.displayName.trim()}>Сохранить</button>
            {stored && !confirmDelete && <button type="button" className="button secondary" disabled={pending}
              onClick={() => { setConfirmDelete(true); setNotice(''); setError('') }}>Удалить профиль</button>}
          </div>
          {confirmDelete && <div className="detail-meta space-y-3 rounded-xl p-4">
            <p>Удалить имя, описание, контакты, интересы, навыки и настройки наставничества? Записи на мероприятия сохранятся.</p>
            <div className="flex flex-wrap gap-2">
              <button type="button" className="button secondary" disabled={pending} onClick={() => void update('DELETE')}>Удалить</button>
              <button type="button" className="button secondary" disabled={pending}
                onClick={() => { setConfirmDelete(false); setError('') }}>Отмена</button>
            </div>
          </div>}
          <p className="text-sm text-muted" role="status">{pending ? 'Сохраняем изменения…' : notice}</p>
          {error && <p className="error" role="alert">{error}</p>}
        </form>}
  </section>
}

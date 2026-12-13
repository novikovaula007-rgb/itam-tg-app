import { useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { request } from './api'
import { ExternalLink } from './components'
import type { Activity, Kind } from './api'

type AdminActivity = Activity & { registrations: number }

interface MentorCard {
  id: string
  displayName: string
  bio: string
  skills: string[]
  interests: string[]
  telegramUsername: string
  linkedProfile?: boolean
}

interface AdminOverview {
  activities: AdminActivity[]
  mentors: MentorCard[]
}

type AdminTab = 'course' | 'event' | 'mentor'
type Editor = { kind: Kind; item?: AdminActivity } | { kind: 'mentor'; item?: MentorCard }
type AdminPage = { tab: AdminTab; form?: { id?: string } }

const tabs: { value: AdminTab; label: string; add: string; edit: string }[] = [
  { value: 'course', label: 'Курсы', add: 'Добавить курс', edit: 'Редактировать курс' },
  { value: 'event', label: 'События', add: 'Добавить событие', edit: 'Редактировать событие' },
  { value: 'mentor', label: 'Менторы', add: 'Добавить ментора', edit: 'Редактировать ментора' },
]

export function adminPage(page: string): AdminPage | { tab: 'requests' } | null {
  if (page === 'admin') return { tab: 'course' }
  if (page === 'admin/requests') return { tab: 'requests' }
  const match = /^admin\/(course|event|mentor)(?:\/(new|edit\/([a-z0-9][a-z0-9-]{0,29})))?$/.exec(page)
  if (!match) return null
  const tab = match[1] as AdminTab
  return match[2] ? { tab, form: { id: match[3] } } : { tab }
}

const moscowDate = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'Europe/Moscow', dateStyle: 'medium', timeStyle: 'short',
})

export function Admin({ page, headers, onActivitiesChanged }: {
  page: AdminPage
  headers: Headers
  onActivitiesChanged: () => void
}) {
  const { tab, form } = page
  const [overview, setOverview] = useState<AdminOverview | null>(null)
  const [roster, setRoster] = useState<AdminActivity | null>(null)
  const [revision, setRevision] = useState(0)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [mentorToRemove, setMentorToRemove] = useState<MentorCard | null>(null)
  const [removing, setRemoving] = useState(false)
  const removeConfirmation = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (mentorToRemove) removeConfirmation.current?.focus()
  }, [mentorToRemove])

  useEffect(() => {
    const controller = new AbortController()
    request<AdminOverview>('/admin', { headers, signal: controller.signal }).then((result) => {
      if (!controller.signal.aborted) {
        setOverview(result)
        setLoading(false)
      }
    }, (issue: Error) => {
      if (!controller.signal.aborted) {
        setError(issue.message)
        setLoading(false)
      }
    })
    return () => controller.abort()
  }, [headers, revision])

  function refresh() {
    setLoading(true)
    setError('')
    setRevision((value) => value + 1)
  }

  function saved() {
    if (tab !== 'mentor') onActivitiesChanged()
    setNotice('Изменения сохранены')
    refresh()
    const formPath = '#admin/' + tab + (form?.id ? '/edit/' + form.id : '/new')
    if (location.hash === formPath) closeEditor()
  }

  function closeEditor() {
    location.replace('#admin/' + tab)
  }

  async function removeMentor(item: MentorCard) {
    if (removing) return
    setRemoving(true)
    setError('')
    try {
      await request('/admin/mentors/' + encodeURIComponent(item.id), { method: 'DELETE', headers })
      setOverview((current) => current && { ...current, mentors: current.mentors.filter((mentor) => mentor.id !== item.id) })
      setMentorToRemove(null)
      setNotice('Ментор удалён из списка')
      refresh()
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setRemoving(false)
    }
  }

  const settings = tabs.find((entry) => entry.value === tab)!
  const activities = overview?.activities.filter((item) => item.kind === tab) ?? []
  const mentors = overview?.mentors ?? []

  if (form) {
    const id = form.id
    const editor: Editor = tab === 'mentor'
      ? { kind: tab, item: mentors.find((item) => item.id === id && !item.linkedProfile) }
      : { kind: tab, item: activities.find((item) => item.id === id) }
    if (!id || editor.item) {
      return <AdminEditor key={tab + '/' + (id ?? 'new')} editor={editor} title={id ? settings.edit : settings.add}
        backLabel={settings.label} headers={headers} onSaved={saved} onCancel={closeEditor} />
    }

    return <section className="mx-auto max-w-3xl space-y-4">
      <a className="text-link inline-flex" href={'#admin/' + tab}>← {settings.label}</a>
      <h1 className="section-title">{settings.edit}</h1>
      {loading ? <p className="text-muted" role="status">Загрузка…</p>
        : error ? <div className="card space-y-3 p-4">
          <p className="error" role="alert">{error}</p>
          <button type="button" className="button secondary" onClick={refresh}>Повторить</button>
        </div> : <p className="card p-4 text-muted">Карточка недоступна.</p>}
    </section>
  }

  if (roster) return <RegistrationList key={roster.id} item={roster} headers={headers} onClose={() => {
    setRoster(null)
    refresh()
  }} />

  return <section className="mx-auto max-w-3xl space-y-4">
    <a className="text-link inline-flex" href="#profile">← Профиль</a>
    <div className="flex flex-wrap items-center justify-between gap-3">
      <h1 className="section-title">Админка</h1>
      <button className="button secondary" type="button" disabled={loading || removing} onClick={refresh}>Обновить</button>
    </div>
    <div className="flex flex-wrap gap-2" role="group" aria-label="Раздел админки">
      {tabs.map(({ value, label }) => <button key={value} type="button" aria-pressed={tab === value}
        className={'button ' + (tab === value ? 'primary' : 'secondary')}
        disabled={removing}
        onClick={() => { location.hash = 'admin/' + value; setMentorToRemove(null); setNotice('') }}>{label}</button>)}
      <a className="button secondary" href="#admin/requests">Заявки менторам</a>
    </div>
    {notice && <p className="text-muted" role="status">{notice}</p>}
    {error && <p className="error" role="alert">{error}</p>}
    {loading && !overview && <p className="text-muted" role="status">Загрузка…</p>}
    {overview && <>
      {mentorToRemove ? <div className="card space-y-3 p-4" ref={removeConfirmation} tabIndex={-1}
        role="group" aria-labelledby="remove-mentor-title">
        <h2 className="font-bold" id="remove-mentor-title">Убрать из списка менторов?</h2>
        <p className="wrap-break-word">{mentorToRemove.displayName}</p>
        <div className="flex flex-wrap gap-2">
          <button type="button" className="button secondary" disabled={removing} onClick={() => setMentorToRemove(null)}>Отмена</button>
          <button type="button" className="button primary" disabled={removing}
            onClick={() => void removeMentor(mentorToRemove)}>{removing ? 'Удаляем…' : 'Удалить'}</button>
        </div>
      </div> :
        <button type="button" className="button primary"
          onClick={() => { setNotice(''); location.hash = 'admin/' + tab + '/new' }}>{settings.add}</button>}
      {tab === 'mentor' ?
        mentors.length ? mentors.map((item) => <AdminRow key={item.id} name={item.displayName}
          details={item.skills.join(', ')}
          onEdit={item.linkedProfile || mentorToRemove ? undefined : () => { setNotice(''); location.hash = 'admin/mentor/edit/' + item.id }}
          onRemove={mentorToRemove || loading ? undefined : () => { setNotice(''); setError(''); setMentorToRemove(item) }} />)
          : <p className="text-muted">В этом разделе пока пусто.</p>
        : activities.length ? activities.map((item) => <AdminRow key={item.id} name={item.title}
          details={moscowDate.format(new Date(item.startsAt)) + ' МСК' + (item.provisional ? ' · Предварительно' : '')}
          registrations={{ count: item.registrations, open: () => setRoster(item) }}
          onEdit={() => { setNotice(''); location.hash = 'admin/' + item.kind + '/edit/' + item.id }} />)
          : <p className="text-muted">В этом разделе пока пусто.</p>}
    </>}
  </section>
}

function AdminRow({ name, details, registrations, onEdit, onRemove }: {
  name: string; details: string; registrations?: { count: number; open: () => void }; onEdit?: () => void; onRemove?: () => void
}) {
  return <article className="card flex flex-wrap items-center justify-between gap-3 p-4">
    <div className="min-w-0 space-y-1">
      <h2 className="font-bold wrap-break-word">{name}</h2>
      {details && <p className="text-muted">{details}</p>}
      {registrations && <button className="text-link inline-flex min-h-11 items-center gap-1 font-semibold"
        aria-label={'Посмотреть записавшихся: ' + name + ', ' + registrations.count}
        type="button" onClick={registrations.open}>Записалось: <strong>{registrations.count}</strong> →</button>}
    </div>
    <div className="flex flex-wrap gap-2">
      {onEdit && <button className="button secondary" type="button" onClick={onEdit} aria-label={'Редактировать: ' + name}>Редактировать</button>}
      {onRemove && <button className="button secondary" type="button" onClick={onRemove} aria-label={'Удалить ментора: ' + name}>Удалить</button>}
    </div>
  </article>
}

interface Registrant {
  displayName?: string
  fullName?: string
  studyGroup?: string
  telegramUsername?: string
  telegramId?: string
}

function RegistrationList({ item, headers, onClose }: {
  item: AdminActivity; headers: Headers; onClose: () => void
}) {
  const [entries, setEntries] = useState<Registrant[] | null>(null)
  const [error, setError] = useState('')
  const [exportError, setExportError] = useState('')
  const [exporting, setExporting] = useState(false)
  const [sentFilename, setSentFilename] = useState('')
  const [revision, setRevision] = useState(0)
  const heading = useRef<HTMLHeadingElement>(null)
  const rosterPath = '/admin/activities/' + encodeURIComponent(item.id) + '/registrations'

  useEffect(() => {
    heading.current?.focus()
    window.scrollTo(0, 0)
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    request<Registrant[]>(rosterPath, {
      headers, signal: controller.signal,
    }).then((result) => {
      if (!controller.signal.aborted) setEntries(result)
    }, (issue: Error) => {
      if (!controller.signal.aborted) setError(issue.message)
    })
    return () => controller.abort()
  }, [headers, rosterPath, revision])

  async function sendExcel() {
    if (exporting) return
    setExporting(true)
    setExportError('')
    setSentFilename('')
    try {
      const { filename } = await request<{ filename: string }>(rosterPath + '.xlsx', { method: 'POST', headers })
      setSentFilename(filename)
    } catch (issue) {
      setExportError((issue as Error).message)
    } finally {
      setExporting(false)
    }
  }

  return <section className="mx-auto max-w-3xl space-y-4">
    <button className="text-link inline-flex min-h-11 items-center" type="button" onClick={onClose}>← Админка</button>
    <div className="flex flex-wrap items-start justify-between gap-3">
      <div className="min-w-0 space-y-1">
        <h1 className="section-title" ref={heading} tabIndex={-1}>Записавшиеся{entries ? ' · ' + entries.length : ''}</h1>
        <p className="text-muted wrap-break-word">{item.title}</p>
      </div>
      <button className="button secondary" type="button" disabled={!entries || exporting} onClick={() => void sendExcel()}>
        {exporting ? 'Отправляем Excel…' : 'Отправить Excel в чат'}
      </button>
    </div>
    {exportError && <p className="error" role="alert">{exportError}</p>}
    {sentFilename && <p className="text-sm text-muted wrap-break-word" role="status">Файл {sentFilename} отправлен в личный чат с ботом.</p>}
    {error ? <div className="card space-y-3 p-4">
      <p className="error" role="alert">{error}</p>
      <button className="button secondary" type="button" onClick={() => {
        setError('')
        setRevision((value) => value + 1)
      }}>Повторить</button>
    </div> : !entries ? <p className="text-muted" role="status">Загрузка…</p>
      : entries.length ? <ul className="card divide-y divide-white/10 px-4">
        {entries.map((person, index) => <li className="flex flex-wrap items-center justify-between gap-2 py-3" key={index}>
          <div className="min-w-0">
            <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
              <p className="font-semibold wrap-break-word">{person.fullName || person.displayName || 'Telegram ID ' + person.telegramId}</p>
              {person.studyGroup && <span className="text-sm wrap-break-word text-muted">{person.studyGroup}</span>}
            </div>
            {person.fullName && person.displayName && person.fullName !== person.displayName &&
              <p className="text-sm wrap-break-word text-muted">{person.displayName}</p>}
          </div>
          {person.telegramUsername && <ExternalLink className="text-link" url={'https://t.me/' + person.telegramUsername}>
            @{person.telegramUsername}
          </ExternalLink>}
        </li>)}
      </ul> : <p className="card p-4 text-muted">Пока никто не записался.</p>}
  </section>
}

function moscowInput(value?: string) {
  return value ? new Date(Date.parse(value) + 3 * 60 * 60 * 1000).toISOString().slice(0, 19) : ''
}

function moscowTimestamp(value: string) {
  return value + (value.length === 16 ? ':00' : '') + '+03:00'
}

function AdminEditor({ editor, title, backLabel, headers, onSaved, onCancel }: {
  editor: Editor; title: string; backLabel: string; headers: Headers; onSaved: () => void; onCancel: () => void
}) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const [provisional, setProvisional] = useState(Boolean(editor.kind !== 'mentor' && editor.item?.provisional))
  const mentoring = editor.kind === 'mentor'

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending) return
    const values = new FormData(event.currentTarget)
    const field = (name: string) => String(values.get(name) ?? '').trim()
    const tags = (name: string) => field(name).split(',').map((value) => value.trim()).filter(Boolean)
    const item = editor.item
    const target = '/admin/' + (mentoring ? 'mentors' : 'activities') + (item ? '/' + encodeURIComponent(item.id) : '')
    const requestHeaders = new Headers(headers)
    requestHeaders.set('Content-Type', 'application/json')
    const payload = mentoring ? {
      displayName: field('displayName'), bio: field('bio'), skills: tags('skills'),
      interests: tags('interests'), telegramUsername: field('telegramUsername'),
    } : {
      kind: editor.kind, title: field('title'), description: field('description'), location: field('location'),
      topics: tags('topics'), provisional: values.has('provisional'), startsAt: moscowTimestamp(field('startsAt')),
    }
    setPending(true)
    setError('')
    try {
      await request(target, { headers: requestHeaders, method: item ? 'PUT' : 'POST', body: JSON.stringify(payload) })
      onSaved()
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setPending(false)
    }
  }

  return <section className="mx-auto max-w-3xl space-y-4" aria-labelledby="admin-editor-title">
    <button className="text-link inline-flex" type="button" disabled={pending} onClick={onCancel}>← {backLabel}</button>
    <h1 className="section-title" id="admin-editor-title">{title}</h1>
    <form className="card space-y-4 p-4 sm:p-5" onSubmit={save}>
      <fieldset disabled={pending} className="space-y-3">
        {editor.kind === 'mentor' ? <>
          <label className="field-label">Имя<input className="field w-full" name="displayName" required maxLength={60} defaultValue={editor.item?.displayName} /></label>
          <label className="field-label">О менторе<textarea className="field w-full" name="bio" rows={3} maxLength={400} defaultValue={editor.item?.bio} /></label>
          <label className="field-label">Навыки через запятую<input className="field w-full" name="skills" maxLength={330} defaultValue={editor.item?.skills.join(', ')} /></label>
          <label className="field-label">Интересы через запятую<input className="field w-full" name="interests" maxLength={330} defaultValue={editor.item?.interests.join(', ')} /></label>
          <label className="field-label">Публичный Telegram username<input className="field w-full" name="telegramUsername" maxLength={33} defaultValue={editor.item?.telegramUsername} /></label>
        </> : <>
          <label className="field-label">Название<input className="field w-full" name="title" required maxLength={160} defaultValue={editor.item?.title} /></label>
          <label className="field-label">Описание<textarea className="field w-full" name="description" rows={4} required={editor.kind === 'event'} maxLength={3000} defaultValue={editor.item?.description} /></label>
          <label className="field-label">Место<input className="field w-full" name="location" required={editor.kind === 'event'} maxLength={240} defaultValue={editor.item?.location} /></label>
          <label className="field-label min-w-0">Начало, МСК<input className="field w-full min-w-0" type="datetime-local" name="startsAt" required step={1}
            defaultValue={moscowInput(editor.item?.startsAt)} onChange={() => setProvisional(false)} /></label>
          <label className="flex items-center gap-2 text-sm"><input type="checkbox" name="provisional"
            checked={provisional} onChange={(event) => setProvisional(event.target.checked)} />Предварительная дата</label>
          {provisional && <p className="text-sm text-muted">Напоминания выключены, пока дата предварительная.</p>}
          <label className="field-label">Темы через запятую<input className="field w-full" name="topics" maxLength={620} defaultValue={editor.item?.topics?.join(', ')} /></label>
        </>}
      </fieldset>
      {error && <p role="alert" className="error">{error}</p>}
      <div className="flex flex-wrap gap-2">
        <button className="button primary" disabled={pending} type="submit">{pending ? 'Сохраняем…' : 'Сохранить'}</button>
        <button className="button secondary" disabled={pending} type="button" onClick={onCancel}>Отмена</button>
      </div>
    </form>
  </section>
}

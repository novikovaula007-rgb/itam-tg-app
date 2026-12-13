import { useLocale } from './Locale'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { request } from './api'
import type { OrganizerMode, OrganizerSettings } from './api'

const modes = [
  { id: 'off', label: 'Отключить связь' },
  { id: 'contacts', label: 'Показать контакты в карточке' },
] as const

export function ActivityOrganizer({ activityId, headers }: { activityId: string; headers: Headers }) {
  const { t } = useLocale()
  const [settings, setSettings] = useState<OrganizerSettings | null>(null)
  const [mode, setMode] = useState<OrganizerMode>('off')
  const [contacts, setContacts] = useState('')
  const [saving, setSaving] = useState(false)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [retry, setRetry] = useState(0)
  const path = '/activities/' + encodeURIComponent(activityId) + '/organizer'

  useEffect(() => {
    const controller = new AbortController()
    request<OrganizerSettings>(path, { headers, signal: controller.signal }).then((result) => {
      if (controller.signal.aborted) return
      setSettings(result)
      setMode(result.mode)
      setContacts(result.contacts ?? '')
    }, (issue: Error) => {
      if (!controller.signal.aborted) setError(issue.message)
    })
    return () => controller.abort()
  }, [headers, path, retry])

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (saving) return
    setSaving(true)
    setNotice('')
    setError('')
    const requestHeaders = new Headers(headers)
    requestHeaders.set('Content-Type', 'application/json')
    try {
      const result = await request<OrganizerSettings>(path, {
        method: 'PUT', headers: requestHeaders, body: JSON.stringify({ mode, contacts }),
      })
      setSettings(result)
      setMode(result.mode)
      setContacts(result.contacts ?? '')
      setNotice(t("Способ связи сохранён."))
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setSaving(false)
    }
  }

  if ((!settings || !settings.canEdit && settings.mode === 'off') && !error) return null

  return <section className="card mt-4 space-y-3 p-5 sm:p-8" aria-labelledby="activity-organizer-title">
    <h2 className="text-lg font-bold" id="activity-organizer-title">{t("Организатор")}</h2>
    {settings?.canEdit ? <form className="space-y-3" onSubmit={save}>
      <fieldset className="space-y-2" disabled={saving}>
        <legend className="field-label">{t("Как участники могут связаться с вами")}</legend>
        {modes.map((option) => <label key={option.id} className="flex items-center gap-2 text-sm">
          <input type="radio" name="organizer-mode" checked={mode === option.id} value={option.id}
            onChange={() => { setMode(option.id); setNotice('') }} />
          {t(option.label)}
        </label>)}
        {mode === 'contacts' && <div>
          <label className="field-label" htmlFor="organizer-contacts">{t("Контакты")}</label>
          <textarea id="organizer-contacts" className="field w-full resize-y" rows={2} maxLength={200} required
            value={contacts} placeholder={t("Например, @username или рабочая почта")} aria-describedby="organizer-contacts-note"
            onChange={(event) => { setContacts(event.target.value); setNotice('') }} />
          <p className="text-sm text-muted" id="organizer-contacts-note">{t("Эти контакты будут видны в карточке активности.")}</p>
        </div>}
      </fieldset>
      <button type="submit" className="button primary" disabled={saving || mode === 'contacts' && !contacts.trim()}>
        {saving ? t("Сохраняем…") : t("Сохранить способ связи")}
      </button>
      {notice && <p className="text-sm text-muted" role="status">{t(notice)}</p>}
    </form> : settings?.mode === 'contacts' ? <p className="whitespace-pre-line wrap-break-word text-muted">{settings.contacts}</p> : null}
    {error && <p className="error" role="alert">{t(error)}</p>}
    {error && !settings && <button type="button" className="button secondary" onClick={() => {
      setError('')
      setRetry((value) => value + 1)
    }}>{t("Повторить")}</button>}
  </section>
}

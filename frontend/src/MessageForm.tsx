import { useState } from 'react'
import type { FormEvent } from 'react'
import { request } from './api'

export function MessageForm({ path, headers, organizer = false }: { path: string; headers: Headers; organizer?: boolean }) {
  const [text, setText] = useState('')
  const [sending, setSending] = useState(false)
  const [sent, setSent] = useState<{ telegramDelivered: boolean } | null>(null)
  const [error, setError] = useState('')
  const inputId = organizer ? 'organizer-message' : 'profile-message'

  async function send(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!text.trim() || sending) return
    setSending(true)
    setError('')
    setSent(null)
    try {
      const requestHeaders = new Headers(headers)
      requestHeaders.set('Content-Type', 'application/json')
      const delivery = await request<{ sent: boolean; telegramDelivered: boolean }>(path, {
        method: 'POST', headers: requestHeaders, body: JSON.stringify({ message: text }),
      })
      setText('')
      setSent(delivery)
    } catch (issue) {
      setError((issue as Error).message)
    } finally {
      setSending(false)
    }
  }

  return <form className="space-y-3" onSubmit={send}>
    <label className="field-label" htmlFor={inputId}>{organizer ? 'Вопрос организатору' : 'Сообщение участнику'}</label>
    <p className="text-sm text-muted" id={inputId + '-note'}>
      {organizer ? 'Организатор увидит сообщение в уведомлениях Mini App.' : 'Получатель увидит сообщение в уведомлениях, а бот отправит копию в Telegram.'}
      {' '}Вместе с текстом отображается имя из <a className="text-link" href="#profile">вашего профиля</a> и @username, если он задан.
    </p>
    <textarea id={inputId} className="field w-full resize-y" rows={4} maxLength={500} required
      aria-describedby={inputId + '-note'} value={text} disabled={sending}
      onChange={(event) => { setText(event.target.value); setSent(null); setError('') }} />
    <button type="submit" className="button primary" disabled={!text.trim() || sending}>
      {sending ? 'Отправляем…' : organizer ? 'Написать организатору' : 'Отправить сообщение'}
    </button>
    {sent && <p className="text-sm text-muted" role="status">
      {sent.telegramDelivered ? 'Сообщение доставлено в уведомления и Telegram.' : 'Сообщение доставлено в уведомления Mini App.'}
    </p>}
    {error && <p className="error" role="alert">{error}</p>}
  </form>
}

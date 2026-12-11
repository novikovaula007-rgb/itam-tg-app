import { useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { request } from './api'
import type { SupportAnswer, SupportTurn } from './api'
import { ExternalLink } from './components'

const suggestions = [
  'Как записаться на мероприятие?',
  'Как подтвердить посещение по QR?',
  'Какие есть ближайшие активности?',
]
const date = new Intl.DateTimeFormat('ru-RU', {
  day: 'numeric',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
  timeZone: 'Europe/Moscow',
})

function ChatAnswer({ answer }: { answer: SupportAnswer }) {
  return (
    <article className="support-chat-answer space-y-2">
      <h3 className="text-xs font-bold uppercase tracking-wide text-muted">
        {answer.ai ? 'Помощник ITAM' : 'Справка ITAM'}
      </h3>
      <p className="whitespace-pre-line wrap-break-word text-sm leading-relaxed">{answer.text}</p>
      {answer.links.length > 0 && (
        <div className="flex flex-wrap gap-3 pt-1">
          {answer.links.map(({ path, label }) => (
            <a key={path} className="text-link" href={path}>
              {label} ↗
            </a>
          ))}
        </div>
      )}
    </article>
  )
}

export function SupportChat({ headers, privacyURL }: { headers: Headers; privacyURL?: string }) {
  const signedIn = headers.has('Authorization') || headers.has('X-Demo-User')
  const [history, setHistory] = useState<SupportTurn[] | null>(null)
  const [loadError, setLoadError] = useState('')
  const [retry, setRetry] = useState(0)
  const [question, setQuestion] = useState('')
  const [pendingQuestion, setPendingQuestion] = useState('')
  const [sendError, setSendError] = useState('')
  const sending = useRef(false)
  const transcript = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!signedIn) return
    const controller = new AbortController()
    request<SupportTurn[]>('/support/history', { headers, signal: controller.signal }).then(
      (turns) => {
        if (!controller.signal.aborted) setHistory(turns)
      },
      (issue: Error) => {
        if (!controller.signal.aborted) setLoadError(issue.message)
      }
    )
    return () => controller.abort()
  }, [headers, retry, signedIn])

  useEffect(() => {
    if (transcript.current) transcript.current.scrollTop = transcript.current.scrollHeight
  }, [history, pendingQuestion])

  async function ask(value: string) {
    const text = value.trim()
    if (!history || !text || sending.current) return
    sending.current = true
    setQuestion(value)
    setPendingQuestion(text)
    setSendError('')
    try {
      const requestHeaders = new Headers(headers)
      requestHeaders.set('Content-Type', 'application/json')
      const result = await request<{ history: SupportTurn[] }>('/support', {
        method: 'POST',
        headers: requestHeaders,
        body: JSON.stringify({ question: text }),
      })
      setHistory(result.history)
      setQuestion('')
    } catch (issue) {
      setSendError((issue as Error).message)
    } finally {
      sending.current = false
      setPendingQuestion('')
    }
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    void ask(question)
  }

  return (
    <section className="mx-auto max-w-3xl space-y-4" aria-labelledby="support-title">
      <header className="space-y-1">
        <h1 className="section-title" id="support-title">
          Помощник ITAM
        </h1>
        <p className="text-sm text-muted">
          Задайте вопрос о Mini App, мероприятиях, курсах или сервисах клуба.
        </p>
      </header>

      {!signedIn ? (
        <p className="card p-5 text-muted">
          Откройте Mini App через Telegram, чтобы задать вопрос и увидеть свою историю.
        </p>
      ) : loadError ? (
        <div className="card space-y-3 p-5">
          <p role="alert" className="error">
            {loadError}
          </p>
          <button
            type="button"
            className="button secondary"
            onClick={() => {
              setLoadError('')
              setRetry((value) => value + 1)
            }}
          >
            Повторить
          </button>
        </div>
      ) : !history ? (
        <p role="status" className="text-sm text-muted">
          Загружаем чат…
        </p>
      ) : (
        <div className="support-chat">
          {history.length > 0 || pendingQuestion ? (
            <div
              className="support-chat-log space-y-4"
              ref={transcript}
              role="log"
              aria-label="История чата"
              aria-busy={!!pendingQuestion}
              tabIndex={0}
            >
              {history.map((turn) => (
                <div key={turn.id} className="space-y-2.5">
                  <article className="support-chat-question space-y-1">
                    <div className="flex flex-wrap items-baseline justify-between gap-2">
                      <h3 className="text-xs font-bold">Вы</h3>
                      <time className="text-xs" dateTime={turn.createdAt}>
                        {date.format(new Date(turn.createdAt))}
                      </time>
                    </div>
                    <p className="whitespace-pre-line wrap-break-word text-sm font-medium">{turn.question}</p>
                  </article>
                  <ChatAnswer answer={turn.answer} />
                </div>
              ))}
              {pendingQuestion && (
                <div className="space-y-2.5">
                  <article className="support-chat-question space-y-1">
                    <h3 className="text-xs font-bold">Вы</h3>
                    <p className="whitespace-pre-line wrap-break-word text-sm font-medium">{pendingQuestion}</p>
                  </article>
                  <p className="support-chat-answer text-sm text-muted" role="status">
                    Готовим ответ…
                  </p>
                </div>
              )}
            </div>
          ) : (
            <div className="flex flex-wrap gap-2 p-4 sm:p-5" aria-label="Примеры вопросов">
              {suggestions.map((suggestion) => (
                <button
                  key={suggestion}
                  className="button secondary"
                  type="button"
                  onClick={() => void ask(suggestion)}
                >
                  {suggestion}
                </button>
              ))}
            </div>
          )}

          <form className="support-chat-compose space-y-3 p-4 sm:p-5" onSubmit={submit}>
            <label className="field-label" htmlFor="support-question">
              Ваш вопрос
            </label>
            <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
              <textarea
                className="field min-w-0 flex-1 resize-y"
                id="support-question"
                maxLength={500}
                rows={2}
                aria-describedby="support-note"
                placeholder="Где посмотреть мои записи?"
                value={question}
                onChange={(event) => setQuestion(event.target.value)}
                disabled={!!pendingQuestion}
                required
              />
              <button
                className="button primary self-end"
                type="submit"
                disabled={!!pendingQuestion || !question.trim()}
              >
                Спросить
              </button>
            </div>
            {sendError && (
              <p className="error" role="alert">
                {sendError}
              </p>
            )}
            <p className="text-xs text-muted" id="support-note">
              Чат хранит последние 20 сообщений. Не указывайте персональные данные, пароли и коды.
              {privacyURL && (
                <>
                  {' '}
                  <ExternalLink className="text-link" url={privacyURL}>
                    Политика обработки данных
                  </ExternalLink>
                </>
              )}
            </p>
          </form>
        </div>
      )}
    </section>
  )
}
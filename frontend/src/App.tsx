import { useEffect, useMemo, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { request } from './api'
import type { Config, Listing, Progress } from './api'
import { CatalogSearch } from './CatalogSearch'
import type { CatalogFilter } from './CatalogSearch'
import { ActivityDetail, Cards, ExternalLink, itamURL, Services } from './components'
import { Notifications } from './Notifications'
import { Profile } from './Profile'
import { openedProfile, PublicProfile } from './PublicProfile'
import { recommendationFeed, Recommendations } from './Recommendations'
import { SupportChat } from './SupportChat'
import { authHeaders, launchTarget, readQR, scanQR } from './telegram'
import type { QRTarget } from './telegram'

type TabId = 'catalog' | 'recommendations' | 'mine' | 'profile'

function TabIcon({ id }: { id: TabId }) {
  if (id === 'catalog') {
    return (
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.1" strokeLinecap="round" strokeLinejoin="round">
        <rect x="3" y="4" width="8" height="7" rx="2.2" />
        <rect x="13" y="4" width="8" height="7" rx="2.2" />
        <rect x="3" y="13" width="8" height="7" rx="2.2" />
        <rect x="13" y="13" width="8" height="7" rx="2.2" />
      </svg>
    )
  }
  if (id === 'recommendations') {
    return (
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.1" strokeLinecap="round" strokeLinejoin="round">
        <path d="M12 3l2.2 5.4L20 10.6l-5.8 2.2L12 18.2l-2.2-5.4L4 10.6l5.8-2.2L12 3z" />
        <circle cx="19" cy="18" r="1.5" fill="currentColor" stroke="none" />
      </svg>
    )
  }
  if (id === 'mine') {
    return (
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
        <rect x="3.5" y="4.5" width="17" height="15" rx="4" />
        <path d="M8.5 12.2l2.3 2.3 4.8-5" />
      </svg>
    )
  }
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.1" strokeLinecap="round" strokeLinejoin="round">
      <circle cx="12" cy="8.2" r="3.8" />
      <path d="M5.5 19.5c0-3.2 2.9-5.5 6.5-5.5s6.5 2.3 6.5 5.5" />
    </svg>
  )
}

const tabs: { id: TabId; label: string }[] = [
  { id: 'catalog', label: 'Каталог' },
  { id: 'recommendations', label: 'Лента' },
  { id: 'mine', label: 'Мои записи' },
  { id: 'profile', label: 'Профиль' },
]

function currentPage() {
  const page = location.hash.slice(1)
  if (
    page === 'notifications' ||
    page === 'services' ||
    page === 'support' ||
    tabs.some((tab) => tab.id === page) ||
    page.startsWith('activity/') ||
    recommendationFeed(page) ||
    openedProfile(page)
  ) {
    return page
  }
  const target = 'person/' + (new URLSearchParams(location.search).get('itam_person') || '')
  if (openedProfile(target)) return target
  const activity = launchTarget()
  return activity ? 'activity/' + activity.id : 'catalog'
}

export default function App() {
  const [qr, setQR] = useState<QRTarget | null>(launchTarget)
  const [page, setPage] = useState(currentPage)
  const [config, setConfig] = useState<Config | null>(null)
  const [items, setItems] = useState<Listing[] | null>(null)
  const [loadError, setLoadError] = useState('')
  const [unread, setUnread] = useState(0)
  const [retry, setRetry] = useState(0)
  const [query, setQuery] = useState('')
  const [kind, setKind] = useState<CatalogFilter>('all')
  const [manualOpen, setManualOpen] = useState(false)
  const [manual, setManual] = useState('')
  const [qrError, setQRError] = useState('')
  const [chatDrawerOpen, setChatDrawerOpen] = useState(false)
  const manualInput = useRef<HTMLInputElement>(null)
  const main = useRef<HTMLElement>(null)

  useEffect(() => {
    const updatePage = () => {
      setPage(currentPage())
      setManualOpen(false)
      setQRError('')
      window.scrollTo(0, 0)
      main.current?.focus({ preventScroll: true })
    }
    setPage(currentPage())
    window.addEventListener('hashchange', updatePage)
    return () => window.removeEventListener('hashchange', updatePage)
  }, [])

  useEffect(() => {
    if (config) return
    const controller = new AbortController()
    request<Config>('/config', { signal: controller.signal }).then(setConfig, (error: Error) => {
      if (!controller.signal.aborted) setLoadError(error.message)
    })
    return () => controller.abort()
  }, [config, retry])

  const headers = useMemo(() => (config ? authHeaders(config.demo) : null), [config])
  const viewingNotifications = page === 'notifications'

  useEffect(() => {
    if (viewingNotifications || !headers || (!headers.has('Authorization') && !headers.has('X-Demo-User'))) return
    const requestHeaders = headers
    const controller = new AbortController()
    let lastRequest = 0
    async function refreshUnread() {
      const currentRequest = ++lastRequest
      try {
        const result = await request<{ unread: number }>('/notifications?summary=1', {
          headers: requestHeaders,
          signal: controller.signal,
        })
        if (!controller.signal.aborted && lastRequest === currentRequest) setUnread(result.unread)
      } catch {
        // The inbox shows errors when opened.
      }
    }
    void refreshUnread()
    const timer = window.setInterval(() => void refreshUnread(), 15000)
    window.addEventListener('focus', refreshUnread)
    return () => {
      controller.abort()
      window.clearInterval(timer)
      window.removeEventListener('focus', refreshUnread)
    }
  }, [headers, viewingNotifications])

  useEffect(() => {
    if (!headers) return
    const requestHeaders = headers
    const controller = new AbortController()
    let lastRequest = 0

    async function refresh() {
      const currentRequest = ++lastRequest
      try {
        const updated = await request<Listing[]>('/activities', {
          headers: requestHeaders,
          signal: controller.signal,
        })
        if (controller.signal.aborted || currentRequest !== lastRequest) return
        setItems((previous) => {
          const known = new Map(previous?.map(({ activity, progress }) => [activity.id, progress]))
          return updated.map((item) => {
            const progress = known.get(item.activity.id)
            return progress ? { ...item, progress: { ...progress, ...item.progress } } : item
          })
        })
        setLoadError('')
      } catch (issue) {
        if (!controller.signal.aborted && currentRequest === lastRequest) setLoadError((issue as Error).message)
      }
    }

    void refresh()
    const timer = window.setInterval(() => void refresh(), 30000)
    window.addEventListener('focus', refresh)
    return () => {
      controller.abort()
      window.clearInterval(timer)
      window.removeEventListener('focus', refresh)
    }
  }, [headers, retry])

  useEffect(() => {
    if (manualOpen) {
      manualInput.current?.focus()
      manualInput.current?.scrollIntoView({ block: 'nearest' })
    }
  }, [manualOpen])

  function showQR(value: string) {
    const target = readQR(value)
    if (!target) {
      setManualOpen(true)
      setQRError('Код не распознан. Попросите организатора показать QR-код ITAM.')
      return
    }
    if (items && !items.some(({ activity }) => activity.id === target.id)) {
      setManualOpen(true)
      setQRError('Этой активности нет в каталоге.')
      return
    }
    setQR(target)
    setManual('')
    setManualOpen(false)
    setQRError('')
    const next = '#activity/' + target.id
    if (location.hash !== next) location.hash = next
  }

  function openScanner() {
    setQRError('')
    if (!scanQR(showQR)) setManualOpen(true)
  }

  function submitQR(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    showQR(manual)
  }

  function updateProgress(id: string, progress: Progress) {
    setItems(
      (previous) =>
        previous?.map((item) =>
          item.activity.id === id ? { ...item, progress: { ...item.progress, ...progress } } : item
        ) ?? null
    )
  }

  const detailID = page.startsWith('activity/') ? page.slice('activity/'.length) : null
  const feed = recommendationFeed(page)
  const person = openedProfile(page)
  const activeTab =
    detailID !== null || person?.origin === 'search'
      ? 'catalog'
      : person?.origin === 'notifications'
        ? 'notifications'
        : feed || person
          ? 'recommendations'
          : page
  const detail = items?.find(({ activity }) => activity.id === detailID)
  const myItems = items?.filter(({ progress }) => progress.registeredAt)
  const mentorshipURL = config?.mentorshipUrl || itamURL

  function retryLoad() {
    setLoadError('')
    setRetry((n) => n + 1)
  }

  function navigation(className: string) {
    return (
      <nav className={className} aria-label="Основная навигация">
        {tabs.map((tab) => (
          <a key={tab.id} href={'#' + tab.id} aria-current={activeTab === tab.id ? 'page' : undefined}>
            <span className="soft-icon" aria-hidden="true">
              <TabIcon id={tab.id} />
            </span>
            <span>{tab.label}</span>
          </a>
        ))}
      </nav>
    )
  }

  return (
    <>
      <header className="topbar">
        <div className="layout flex items-center justify-between gap-4 py-3">
          <a href="#catalog" className="brand" aria-label="ITAM — каталог">
            <span className="brand-sign">IT</span>
            <strong>ITAM</strong>
          </a>
          {navigation('nav nav-desktop')}
          <div className="flex shrink-0 items-center gap-2">
            <a
              className="top-link services-link"
              href="#services"
              aria-current={activeTab === 'services' ? 'page' : undefined}
            >
              Сервисы
            </a>
            <a
              className="notifications-link"
              href="#notifications"
              aria-current={activeTab === 'notifications' ? 'page' : undefined}
              aria-label={unread ? `Уведомления, непрочитанных: ${unread}` : 'Уведомления'}
              title="Уведомления"
            >
              <span className="notifications-icon" aria-hidden="true" />
              <span className="notifications-label">Уведомления</span>
              {unread > 0 && (
                <span className="notifications-count" aria-hidden="true">
                  {unread > 99 ? '99+' : unread}
                </span>
              )}
            </a>
            <ExternalLink className="top-link" url={itamURL}>
              <span className="sr-only min-[900px]:not-sr-only">Сайт ITAM&nbsp;</span>↗
            </ExternalLink>
          </div>
        </div>
      </header>

      <main ref={main} tabIndex={-1} className="layout main-content space-y-6 sm:space-y-8">
        {config?.demo && <p className="demo-label">Деморежим · пробные активности</p>}

        {manualOpen && (
          <form className="card manual-panel space-y-3 p-5" onSubmit={submitQR}>
            <div className="flex items-center justify-between gap-3">
              <label htmlFor="manual-qr" className="field-label" style={{ marginBottom: 0 }}>
                Код или ссылка от организатора
              </label>
              <button type="button" className="text-link" onClick={() => setManualOpen(false)}>
                Закрыть
              </button>
            </div>
            <div className="flex flex-wrap gap-2">
              <input
                ref={manualInput}
                id="manual-qr"
                className="field min-w-36 flex-1"
                value={manual}
                onChange={(event) => setManual(event.target.value)}
                autoComplete="off"
                autoCapitalize="none"
                maxLength={512}
                required
              />
              <button type="submit" className="button primary">
                Открыть карточку
              </button>
            </div>
            {qrError && (
              <p role="alert" className="error">
                {qrError}
              </p>
            )}
          </form>
        )}

        {page !== 'services' &&
          (!(page === 'profile' || page === 'support' || feed || person || viewingNotifications) || !headers) &&
          loadError && (
            <div role="alert" className="card flex flex-wrap items-center justify-between gap-3 p-5">
              <p className="error">{loadError}</p>
              <button type="button" className="button secondary" onClick={retryLoad}>
                Повторить
              </button>
            </div>
          )}

        {page === 'catalog' && (
          <>
            <section className="hero">
              <div className="relative space-y-4 sm:space-y-5">
                <h1>
                  Активности <span>ITAM</span>
                </h1>
                <p>Выберите мероприятие или курс. Запишитесь и подтвердите участие по QR-коду на месте.</p>
                <button type="button" className="button primary" onClick={openScanner}>
                  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M4 7V5a1 1 0 0 1 1-1h2" />
                    <path d="M17 4h2a1 1 0 0 1 1 1v2" />
                    <path d="M20 17v2a1 1 0 0 1-1 1h-2" />
                    <path d="M7 20H5a1 1 0 0 1-1-1v-2" />
                    <rect x="8" y="8" width="8" height="8" rx="1.5" />
                  </svg>
                  <span>Сканировать QR</span>
                </button>
              </div>
            </section>

            <CatalogSearch
              items={items}
              headers={headers}
              loadError={loadError}
              query={query}
              kind={kind}
              onQueryChange={setQuery}
              onKindChange={setKind}
            />

            <section aria-labelledby="services-title" className="space-y-4">
              <h2 id="services-title" className="section-title">
                Сервисы ITAM
              </h2>
              <Services mentorshipURL={mentorshipURL} />
            </section>
          </>
        )}

        {page === 'mine' && (
          <section className="space-y-4">
            <h1 className="section-title">Мои записи</h1>
            {items && headers && !headers.has('Authorization') && !headers.has('X-Demo-User') ? (
              <p className="card p-5 text-muted">Откройте мини-приложение через Telegram, чтобы увидеть свои записи.</p>
            ) : myItems?.length ? (
              <Cards items={myItems} />
            ) : myItems ? (
              <div className="card space-y-3 p-5">
                <p className="text-muted">У вас пока нет записей.</p>
                <a className="button primary" href="#catalog">
                  Перейти в каталог
                </a>
              </div>
            ) : (
              !loadError && (
                <p role="status" className="text-muted">
                  Загружаем записи…
                </p>
              )
            )}
          </section>
        )}

        {page === 'services' && (
          <section className="space-y-4">
            <h1 className="section-title">Сервисы ITAM</h1>
            <Services mentorshipURL={mentorshipURL} />
          </section>
        )}

        {page === 'profile' &&
          (headers ? (
            <Profile headers={headers} />
          ) : (
            !loadError && (
              <p className="text-muted" role="status">
                Загружаем профиль…
              </p>
            )
          ))}

        {page === 'support' &&
          (headers ? (
            <SupportChat headers={headers} privacyURL={config?.supportPrivacyUrl} />
          ) : (
            !loadError && (
              <p className="text-muted" role="status">
                Загружаем чат…
              </p>
            )
          ))}

        {viewingNotifications &&
          (headers ? (
            <Notifications headers={headers} onUnread={setUnread} />
          ) : (
            !loadError && (
              <p className="text-muted" role="status">
                Загружаем уведомления…
              </p>
            )
          ))}

        {feed &&
          (headers ? (
            <Recommendations key={feed.id} feed={feed} headers={headers} />
          ) : (
            !loadError && (
              <p className="text-muted" role="status">
                Загружаем рекомендации…
              </p>
            )
          ))}

        {person &&
          (headers ? (
            <PublicProfile key={person.ref} reference={person.ref} origin={person.origin} headers={headers} />
          ) : (
            !loadError && (
              <p className="text-muted" role="status">
                Загружаем профиль…
              </p>
            )
          ))}

        {detailID !== null &&
          (detail && headers ? (
            <ActivityDetail
              key={detailID + (qr?.id === detailID ? qr.code || '' : '')}
              item={detail}
              headers={headers}
              code={qr?.id === detailID ? qr.code : undefined}
              onScan={openScanner}
              onProgress={updateProgress}
            />
          ) : items ? (
            <div className="card space-y-3 p-5">
              <h1 className="section-title">Активность не найдена</h1>
              <a className="text-link" href="#catalog">
                ← Все активности
              </a>
            </div>
          ) : (
            !loadError && (
              <p role="status" className="text-muted">
                Открываем карточку…
              </p>
            )
          ))}
      </main>

      {/* Плавающий круг ИИ-помощника справа снизу */}
      {page !== 'support' && (
        <button
          type="button"
          className="chat-fab"
          aria-label="Открыть помощника ITAM"
          onClick={() => setChatDrawerOpen(true)}
        >
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
            <path d="M21 11.5a8.38 8.38 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.38 8.38 0 0 1-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.38 8.38 0 0 1 3.8-.9h.5a8.48 8.48 0 0 1 8 8v.5z" />
          </svg>
        </button>
      )}

      {/* Выдвижное окно с реальным SupportChat */}
      {chatDrawerOpen && page !== 'support' && (
        <div className="chat-drawer-backdrop" onClick={() => setChatDrawerOpen(false)}>
          <div className="chat-drawer-panel" onClick={(e) => e.stopPropagation()}>
            <div className="mb-3 flex justify-end">
              <button type="button" className="button secondary" onClick={() => setChatDrawerOpen(false)}>
                Закрыть
              </button>
            </div>
            {headers ? (
              <SupportChat headers={headers} privacyURL={config?.supportPrivacyUrl} />
            ) : (
              <p className="text-muted" role="status">
                Загружаем чат…
              </p>
            )}
          </div>
        </div>
      )}

      {navigation('nav nav-mobile')}
    </>
  )
}
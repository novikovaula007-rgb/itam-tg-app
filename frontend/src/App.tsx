import { useEffect, useMemo, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { request } from './api'
import type { Config, Kind, Listing, Progress } from './api'
import { ActivityDetail, Cards, ExternalLink, itamURL, Services } from './components'
import { authHeaders, launchTarget, readQR, scanQR } from './telegram'
import type { QRTarget } from './telegram'

const tabs = [
  { id: 'catalog', label: 'Каталог', icon: '▰' },
  { id: 'mine', label: 'Мои записи', icon: '✓' },
  { id: 'services', label: 'Сервисы', icon: '◇' },
] as const

function currentPage() {
  const page = location.hash.slice(1)
  return page === 'mine' || page === 'services' || page.startsWith('activity/') ? page : 'catalog'
}

export default function App() {
  const [qr, setQR] = useState<QRTarget | null>(launchTarget)
  const [page, setPage] = useState(currentPage)
  const [config, setConfig] = useState<Config | null>(null)
  const [items, setItems] = useState<Listing[] | null>(null)
  const [loadError, setLoadError] = useState('')
  const [retry, setRetry] = useState(0)
  const [query, setQuery] = useState('')
  const [kind, setKind] = useState<Kind | 'all'>('all')
  const [manualOpen, setManualOpen] = useState(false)
  const [manual, setManual] = useState('')
  const [qrError, setQRError] = useState('')
  const manualInput = useRef<HTMLInputElement>(null)
  const main = useRef<HTMLElement>(null)

  useEffect(() => {
    const start = launchTarget()
    if (start && !location.hash) location.replace('#activity/' + start.id)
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

  const headers = useMemo(() => config ? authHeaders(config.demo) : null, [config])
  useEffect(() => {
    if (!headers) return
    const requestHeaders = headers
    const controller = new AbortController()
    let lastRequest = 0

    async function refresh() {
      const currentRequest = ++lastRequest
      try {
        const updated = await request<Listing[]>('/activities', { headers: requestHeaders, signal: controller.signal })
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
    setItems((previous) => previous?.map((item) => item.activity.id === id ? { ...item, progress: { ...item.progress, ...progress } } : item) ?? null)
  }

  const detailID = page.startsWith('activity/') ? page.slice('activity/'.length) : null
  const activeTab = detailID !== null ? 'catalog' : page
  const detail = items?.find(({ activity }) => activity.id === detailID)
  const term = query.trim().toLocaleLowerCase('ru')
  const filtered = items?.filter(({ activity }) => (kind === 'all' || activity.kind === kind) &&
    [activity.title, activity.description, activity.location].some((value) => value.toLocaleLowerCase('ru').includes(term)))
  const myItems = items?.filter(({ progress }) => progress.registeredAt)
  const mentorshipURL = config?.mentorshipUrl || itamURL

  function navigation(className: string) {
    return <nav className={className} aria-label="Основная навигация">
      {tabs.map((tab) => <a key={tab.id} href={'#' + tab.id} aria-current={activeTab === tab.id ? 'page' : undefined}>
        <span aria-hidden="true">{tab.icon}</span><span>{tab.label}</span>
      </a>)}
    </nav>
  }

  return <>
    <header className="topbar">
      <div className="layout flex items-center justify-between gap-4 py-3.5">
        <a href="#catalog" className="brand" aria-label="ITAM — каталог">
          <span className="brand-sign">IT</span><strong>ITAM</strong>
        </a>
        {navigation('nav nav-desktop')}
        <ExternalLink className="top-link" url={itamURL}>Сайт ITAM ↗</ExternalLink>
      </div>
    </header>

    <main ref={main} tabIndex={-1} className="layout main-content space-y-6 sm:space-y-8">
      {config?.demo && <p className="demo-label">Деморежим · пробные активности</p>}
      {manualOpen && <form className="card manual-panel space-y-2 p-4" onSubmit={submitQR}>
        <div className="flex items-center justify-between gap-3">
          <label htmlFor="manual-qr" className="field-label">Код или ссылка от организатора</label>
          <button type="button" className="text-link" onClick={() => setManualOpen(false)}>Закрыть</button>
        </div>
        <div className="flex flex-wrap gap-2">
          <input ref={manualInput} id="manual-qr" className="field min-w-36 flex-1" value={manual}
            onChange={(event) => setManual(event.target.value)} autoComplete="off" autoCapitalize="none" maxLength={512} required />
          <button type="submit" className="button primary">Открыть карточку</button>
        </div>
        {qrError && <p role="alert" className="error">{qrError}</p>}
      </form>}
      {page !== 'services' && loadError && <div role="alert" className="card flex flex-wrap items-center justify-between gap-3 p-4">
        <p className="error">{loadError}</p>
        <button type="button" className="button secondary" onClick={() => { setLoadError(''); setRetry((n) => n + 1) }}>Повторить</button>
      </div>}

      {page === 'catalog' && <>
        <section className="hero">
          <div className="hero-decoration" aria-hidden="true"><i /><i /><i /></div>
          <div className="relative space-y-4 sm:space-y-5">
            <h1>Активности <span>ITAM</span></h1>
            <p>Выберите мероприятие или курс. Запишитесь и подтвердите участие по QR-коду на месте.</p>
            <button type="button" className="button primary" onClick={openScanner}><span aria-hidden="true">▦</span> Сканировать QR</button>
          </div>
        </section>

        <section aria-labelledby="catalog-title" className="space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <h2 id="catalog-title" className="section-title">Каталог</h2>
            <div className="filters" aria-label="Тип активности">
              {([{ id: 'all', label: 'Все' }, { id: 'event', label: 'Мероприятия' }, { id: 'course', label: 'Курсы' }] as const).map((filter) =>
                <button key={filter.id} type="button" aria-pressed={kind === filter.id} onClick={() => setKind(filter.id)}>{filter.label}</button>)}
            </div>
          </div>
          <div className="search-wrap">
            <span aria-hidden="true">⌕</span>
            <input className="field search w-full" type="search" aria-label="Поиск по каталогу"
              placeholder="Поиск по названию или месту" value={query} onChange={(event) => setQuery(event.target.value)} />
          </div>
          {filtered ? (filtered.length ? <Cards items={filtered} /> : <p className="card p-5 text-muted">По вашему запросу ничего не найдено.</p>)
            : !loadError && <p role="status" className="text-muted">Загружаем каталог…</p>}
        </section>

        <section aria-labelledby="services-title" className="space-y-4">
          <h2 id="services-title" className="section-title">Сервисы ITAM</h2>
          <Services mentorshipURL={mentorshipURL} />
        </section>
      </>}

      {page === 'mine' && <section className="space-y-4">
        <h1 className="section-title">Мои записи</h1>
        {items && headers && !headers.has('Authorization') && !headers.has('X-Demo-User') ?
          <p className="card p-5 text-muted">Откройте мини-приложение через Telegram, чтобы увидеть свои записи.</p>
          : myItems?.length ? <Cards items={myItems} /> : myItems ? <div className="card space-y-3 p-5">
            <p className="text-muted">У вас пока нет записей.</p>
            <a className="button primary" href="#catalog">Перейти в каталог</a>
          </div> : !loadError && <p role="status" className="text-muted">Загружаем записи…</p>}
      </section>}

      {page === 'services' && <section className="space-y-4">
        <h1 className="section-title">Сервисы ITAM</h1>
        <Services mentorshipURL={mentorshipURL} />
      </section>}

      {detailID !== null && (detail && headers ?
        <ActivityDetail key={detailID + (qr?.id === detailID ? qr.code || '' : '')} item={detail} headers={headers}
          code={qr?.id === detailID ? qr.code : undefined} onScan={openScanner} onProgress={updateProgress} />
        : items ? <div className="card space-y-3 p-5"><h1 className="section-title">Активность не найдена</h1><a className="text-link" href="#catalog">← Все активности</a></div>
          : !loadError && <p role="status" className="text-muted">Открываем карточку…</p>)}
    </main>
    {navigation('nav nav-mobile')}
  </>
}

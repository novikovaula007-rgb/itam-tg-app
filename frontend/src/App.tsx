import { useLocale } from './Locale'
import { useEffect, useMemo, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { request } from './api'
import type { Config, Listing, ProfileResponse, Progress } from './api'
import { ActivityDetail, Cards, itamURL } from './components'
import { Profile } from './Profile'
import { ProfileWelcome } from './ProfileWelcome'
import { TelegramAvatar } from './Avatar'
import { PeopleDirectory } from './PeopleDirectory'
import { openedProfile, PublicProfile } from './PublicProfile'
import { Mentors } from './Mentors'
import { ActivitySection } from './ActivitySection'
import { Home } from './Home'
import { Admin, adminPage } from './Admin'
import { AdminMentorRequests } from './AdminMentorRequests'
import { ServiceSection } from './ServiceSection'
import { authHeaders, launchTarget, readQR, scanQR } from './telegram'
import type { QRTarget } from './telegram'

const tabs = [
  { id: 'events', label: 'События', icon: 'M8 3v4m8-4v4M3 10h18M5 5h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2Z' },
  { id: 'courses', label: 'Курсы', icon: 'M12 6v15m0-15C9 3 6 3.5 3 4v15c3-.5 6-1 9 2 3-3 6-2.5 9-2V4c-3-.5-6-1-9 2Z' },
  { id: 'mentors', label: 'Менторы', icon: 'M2 9l10-5 10 5-10 5-10-5Zm4 2v6a10 10 0 0 0 12 0v-6m4-2v7' },
  { id: 'people', label: 'Люди', icon: 'M13 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0ZM2 20a7 6 0 0 1 14 0m0-16a4 4 0 0 1 0 8m2 2a6 6 0 0 1 4 6' },
  { id: 'services', label: 'Сервисы ITAM', icon: 'M4 4h6v6H4zm10 0h6v6h-6zM4 14h6v6H4zm10 0h6v6h-6z' },
] as const

function currentPage() {
  const page = location.hash.slice(1)
  if (page === 'home' || page === 'catalog') return 'home'
  if (page === 'recommendations' || page === 'recommendations/events') return 'events'
  if (page === 'recommendations/courses') return 'courses'
  if (page === 'recommendations/mentors') return 'mentors'
  if (page === 'recommendations/people') return 'people'
  if (
    adminPage(page) || page === 'mine' || page === 'profile' || page === 'profile/visits' || page === 'mentors/requests' || page === 'mentors/incoming' ||
    tabs.some((tab) => tab.id === page) ||
    page.startsWith('activity/') || page.startsWith('services/') ||
    openedProfile(page)
  ) {
    return page
  }
  const params = new URLSearchParams(location.search)
  const target = 'person/' + (params.get('itam_person') || '')
  if (openedProfile(target)) return target
  const activityID = params.get('itam_activity') || ''
  if (/^[a-z0-9][a-z0-9-]{0,29}$/.test(activityID)) return 'activity/' + activityID
  const activity = launchTarget()
  return activity ? 'activity/' + activity.id : 'home'
}

export default function App() {
  const { t } = useLocale()
  const [qr, setQR] = useState<QRTarget | null>(launchTarget)
  const [page, setPage] = useState(currentPage)
  const [config, setConfig] = useState<Config | null>(null)
  const [items, setItems] = useState<Listing[] | null>(null)
  const [loadError, setLoadError] = useState('')
  const [retry, setRetry] = useState(0)
  const [adminAllowed, setAdminAllowed] = useState<boolean | null>(null)
  const [welcome, setWelcome] = useState<{ initiallyPublic: boolean } | null>(null)
  const [manualOpen, setManualOpen] = useState(false)
  const [manual, setManual] = useState('')
  const [qrError, setQRError] = useState('')
  const progressVersion = useRef(0)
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
  useEffect(() => {
    if (!headers?.has('Authorization')) return
    const controller = new AbortController()
    request<{ allowed: boolean }>('/admin/access', { headers, signal: controller.signal }).then(({ allowed }) => {
      if (!controller.signal.aborted) setAdminAllowed(allowed)
    }, () => {
      if (!controller.signal.aborted) setAdminAllowed(false)
    })
    return () => controller.abort()
  }, [headers])

  useEffect(() => {
    if (!headers?.has('Authorization')) return
    const controller = new AbortController()
    void request<ProfileResponse>('/profile', { method: 'PATCH', headers, signal: controller.signal }).then(({ needsOnboarding, profile }) => {
      if (!controller.signal.aborted && needsOnboarding) setWelcome({ initiallyPublic: profile?.discoverable ?? false })
    }, () => undefined)
    return () => controller.abort()
  }, [headers])

  useEffect(() => {
    if (!headers) return
    const requestHeaders = headers
    const controller = new AbortController()
    let lastRequest = 0

    async function refresh() {
      const currentRequest = ++lastRequest
      const currentProgress = progressVersion.current
      try {
        const updated = await request<Listing[]>('/activities', {
          headers: requestHeaders,
          signal: controller.signal,
        })
        if (controller.signal.aborted || currentRequest !== lastRequest || progressVersion.current !== currentProgress) return
        setItems(updated)
        setLoadError('')
      } catch (issue) {
        if (!controller.signal.aborted && currentRequest === lastRequest && progressVersion.current === currentProgress) {
          setLoadError((issue as Error).message)
        }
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
      setQRError(t("Код не распознан. Попросите организатора показать QR-код ITAM."))
      return
    }
    if (items && !items.some(({ activity }) => activity.id === target.id)) {
      setManualOpen(true)
      setQRError(t("Этой активности нет в каталоге."))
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
    if (!scanQR(showQR, t("Наведите камеру на QR-код организатора"))) setManualOpen(true)
  }

  function submitQR(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    showQR(manual)
  }

  function updateProgress(id: string, progress: Progress) {
    progressVersion.current += 1
    setLoadError('')
    setItems(
      (previous) =>
        previous?.map((item) =>
          item.activity.id === id ? { ...item, progress } : item
        ) ?? null
    )
  }

  const detailID = page.startsWith('activity/') ? page.slice('activity/'.length) : null
  const person = openedProfile(page)
  const detail = items?.find(({ activity }) => activity.id === detailID)
  const myItems = items?.filter(({ progress }) => progress.registeredAt)
  const profilePage = page === 'profile' || page === 'profile/visits'
  const admin = adminPage(page)
  const peoplePage = page === 'people'
  const mentorsPage = page === 'mentors' || page.startsWith('mentors/')
  const servicesPage = page === 'services' || page.startsWith('services/')
  const activityKind = page === 'events' ? 'event' : page === 'courses' ? 'course' : null
  const signedIn = Boolean(headers?.has('Authorization') || headers?.has('X-Demo-User'))
  const activeTab = detailID !== null ? (detail?.activity.kind === 'course' ? 'courses' : 'events')
    : person ? (person.origin === 'mentors' ? 'mentors' : 'people')
    : mentorsPage ? 'mentors'
    : profilePage || page === 'mine' || admin ? 'profile'
    : servicesPage ? 'services' : page
  const mentorshipURL = config?.mentorshipUrl || itamURL

  function retryLoad() {
    setLoadError('')
    setRetry((n) => n + 1)
  }

  function navigation(placement: 'desktop' | 'mobile') {
    return (
      <nav className={'nav nav-' + placement} aria-label={t("Основная навигация")}>
        {tabs.map((tab) => (
          <a key={tab.id} href={'#' + tab.id} aria-current={activeTab === tab.id ? 'page' : undefined}>
            <span className="soft-icon" aria-hidden="true"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor"
              strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"><path d={tab.icon} /></svg></span>
            <span>{t(placement === 'mobile' && tab.id === 'services' ? 'Сервис' : tab.label)}</span>
          </a>
        ))}
      </nav>
    )
  }

  if (welcome && headers) {
    return <main className="layout" data-scene="welcome"><ProfileWelcome headers={headers} initiallyPublic={welcome.initiallyPublic}
      onComplete={() => setWelcome(null)} /></main>
  }

  return (
    <>
      <header className="topbar">
        <div className="layout flex items-center justify-between gap-4 py-3">
          <a className="header-home" href="#home" aria-current={page === 'home' ? 'page' : undefined}>
            {t("Главная")}
          </a>
          {navigation('desktop')}
          <div className="flex shrink-0 items-center gap-2">
            <button type="button" className="header-checkin" onClick={openScanner}>
              <svg width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <rect x="3" y="3" width="7" height="7" rx="1" />
                <rect x="14" y="3" width="7" height="7" rx="1" />
                <rect x="3" y="14" width="7" height="7" rx="1" />
                <path d="M14 14h3v3h-3zm7 0h-1m1 4v3m-7 0h3v-1" />
              </svg>{t("Чекин")}</button>
            <a className="header-profile" href="#profile" aria-label={t("Открыть профиль")}
              aria-current={activeTab === 'profile' ? 'page' : undefined}>
              <TelegramAvatar className="header-avatar" />
            </a>
          </div>
        </div>
      </header>

      <main ref={main} tabIndex={-1} data-scene={person ? 'person' : detail?.activity.kind ?? activeTab}
        className={'layout main-content space-y-6 sm:space-y-8' + (page === 'home' ? ' main-content-home' : '')}>
        {config?.demo && <p className="demo-label">{t("Деморежим")}</p>}

        {manualOpen && (
          <form className="card manual-panel space-y-3 p-5" onSubmit={submitQR}>
            <div className="flex items-center justify-between gap-3">
              <label htmlFor="manual-qr" className="field-label" style={{ marginBottom: 0 }}>{t("Код или ссылка от организатора")}</label>
              <button type="button" className="text-link" onClick={() => setManualOpen(false)}>{t("Закрыть")}</button>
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
              <button type="submit" className="button primary">{t("Открыть карточку")}</button>
            </div>
            {qrError && (
              <p role="alert" className="error">
                {qrError}
              </p>
            )}
          </form>
        )}

        {!servicesPage &&
          (!(profilePage || mentorsPage || peoplePage || person) || !headers) &&
          loadError && (
            <div role="alert" className="card flex flex-wrap items-center justify-between gap-3 p-5">
              <p className="error">{t(loadError)}</p>
              <button type="button" className="button secondary" onClick={retryLoad}>{t("Повторить")}</button>
            </div>
          )}

        {page === 'home' && <Home />}

        {activityKind && <ActivitySection key={activityKind} kind={activityKind} items={items}
          signedIn={signedIn} loadError={loadError} onScan={openScanner} />}

        {page === 'mine' && (
          <section className="space-y-4 my-registrations">
            <h1 className="section-title">{t("Мои записи")}</h1>
            {items && headers && !headers.has('Authorization') && !headers.has('X-Demo-User') ? (
              <p className="card p-5 text-muted">{t("Откройте мини-приложение через Telegram, чтобы увидеть свои записи.")}</p>
            ) : myItems?.length ? (
              <Cards items={myItems} />
            ) : myItems ? (
              <div className="card space-y-3 p-5">
                <p className="text-muted">{t("У вас пока нет записей.")}</p>
                <a className="button primary" href="#events">{t("События")}</a>
              </div>
            ) : (
              !loadError && (
                <p role="status" className="text-muted">{t("Загружаем записи…")}</p>
              )
            )}
          </section>
        )}

        {servicesPage && <ServiceSection mentorshipURL={mentorshipURL} serviceID={page.split('/')[1]} />}

        {admin && (
          headers && adminAllowed === true ? (admin.tab === 'requests' ? <AdminMentorRequests headers={headers} />
            : <Admin page={admin} headers={headers} onActivitiesChanged={retryLoad} />)
            : ((!headers && !loadError) || (headers?.has('Authorization') && adminAllowed === null))
              ? <p className="text-muted" role="status">Проверяем доступ…</p>
              : <div className="card space-y-3 p-5"><p>У вас нет доступа к админке.</p><a className="text-link" href="#profile">← Профиль</a></div>
        )}

        {profilePage &&
          (headers ? (
            <Profile key={page} canAdmin={adminAllowed === true} initialView={page === 'profile/visits' ? 'visits' : 'courses'}
              headers={headers} items={items} activityError={loadError} onRetryActivities={retryLoad} />
          ) : (
            !loadError && (
              <p className="text-muted" role="status">{t("Загружаем профиль…")}</p>
            )
          ))}

        {mentorsPage &&
          (headers ? (
            <Mentors key={page} view={page === 'mentors/requests' ? 'outgoing' : page === 'mentors/incoming' ? 'incoming' : 'directory'} headers={headers} />
          ) : (
            !loadError && (
              <p className="text-muted" role="status">{t("Загружаем менторов…")}</p>
            )
          ))}

        {peoplePage && <section className="space-y-5">
          <h1 className="section-title">{t("Люди")}</h1>
          {headers ? <PeopleDirectory kind="people" headers={headers} /> :
            !loadError && <p className="text-muted" role="status">{t("Загружаем профили…")}</p>}
        </section>}

        {person &&
          (headers ? (
            <PublicProfile key={person.ref} reference={person.ref} origin={person.origin === 'mentors' ? 'mentors' : 'people'} headers={headers} />
          ) : (
            !loadError && (
              <p className="text-muted" role="status">{t("Загружаем профиль…")}</p>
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
              <h1 className="section-title">{t("Активность не найдена")}</h1>
              <a className="text-link" href="#events">{t("← Все активности")}</a>
            </div>
          ) : (
            !loadError && (
              <p role="status" className="text-muted">{t("Открываем карточку…")}</p>
            )
          ))}
      </main>

      {page !== 'home' && navigation('mobile')}
    </>
  )
}

interface TelegramApp {
  initData: string
  initDataUnsafe?: {
    start_param?: string
    user?: { first_name: string; last_name?: string; username?: string; photo_url?: string }
  }
  ready: () => void
  expand: () => void
  isVersionAtLeast?: (version: string) => boolean
  showScanQrPopup?: (options: { text: string }, callback: (text: string) => boolean) => void
  openTelegramLink?: (url: string) => void
  openLink?: (url: string) => void
}

declare global {
  interface Window {
    Telegram?: { WebApp?: TelegramApp }
  }
}

export const telegram = window.Telegram?.WebApp

export interface QRTarget {
  id: string
  code?: string
}

export function readQR(text: string): QRTarget | null {
  let payload = text.trim()
  if (/^https:\/\//i.test(payload)) {
    try {
      const url = new URL(payload)
      if (url.hostname !== 't.me' || url.username || url.password) return null
      payload = url.searchParams.get('startapp') || ''
    } catch {
      return null
    }
  }
  const code = /^ck_([a-z0-9][a-z0-9-]{0,29})_\d{1,12}_[A-Za-z0-9_-]{22}$/.exec(payload)
  if (code) return { id: code[1], code: payload }
  const link = /^event_([a-z0-9][a-z0-9-]{0,29})$/.exec(payload)
  return link ? { id: link[1] } : null
}

export function launchTarget() {
  const start = telegram?.initDataUnsafe?.start_param ||
    new URLSearchParams(location.search).get('tgWebAppStartParam')
  return start ? readQR(start) : null
}

export function authHeaders(demo: boolean) {
  const headers = new Headers()
  if (demo) {
    let identity: string | null = null
    try { identity = localStorage.getItem('itam-demo-id') } catch { /* browser storage may be disabled */ }
    if (!identity || !/^\d{1,15}$/.test(identity)) {
      const values = crypto.getRandomValues(new Uint32Array(2))
      identity = String(1 + values[0] * 65536 + (values[1] & 65535))
      try { localStorage.setItem('itam-demo-id', identity) } catch { /* use the identity in this tab */ }
    }
    headers.set('X-Demo-User', identity)
  } else if (telegram?.initData) {
    headers.set('Authorization', 'tma ' + telegram.initData)
  }
  return headers
}

export function scanQR(onResult: (value: string) => void, prompt: string): boolean {
  if (!telegram?.initData || !telegram.isVersionAtLeast?.('6.4') || !telegram.showScanQrPopup) return false
  try {
    telegram.showScanQrPopup({ text: prompt }, (value) => {
      onResult(value)
      return true
    })
    return true
  } catch {
    return false
  }
}

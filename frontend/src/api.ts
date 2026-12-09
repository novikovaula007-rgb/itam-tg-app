export type Kind = 'event' | 'course'

export interface Activity {
  id: string
  kind: Kind
  title: string
  description: string
  location: string
  startsAt: string
  endsAt: string
}

export interface Progress {
  registeredAt?: string
  checkedInAt?: string
}

export interface Listing {
  activity: Activity
  progress: Progress
  registrationOpen: boolean
  checkInOpen: boolean
}

export interface Config {
  demo: boolean
  mentorshipUrl: string
}

export async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch('/api' + path, { ...options, cache: 'no-store' }).catch((error: unknown) => {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new Error('Не удалось связаться с сервером. Проверьте подключение и попробуйте ещё раз.')
  })
  const data = await response.json().catch(() => null)
  if (!response.ok || data === null) {
    throw new Error(data?.error || 'Сервис временно недоступен. Попробуйте ещё раз.')
  }
  return data as T
}

export function recordProgress(id: string, action: 'registration' | 'checkin', headers: Headers, code?: string) {
  const requestHeaders = new Headers(headers)
  if (code !== undefined) requestHeaders.set('Content-Type', 'application/json')
  return request<Progress>('/activities/' + encodeURIComponent(id) + '/' + action, {
    method: 'PUT', headers: requestHeaders,
    body: code === undefined ? undefined : JSON.stringify({ code }),
  })
}

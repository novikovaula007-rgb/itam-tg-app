export type Kind = 'event' | 'course'

export interface Activity {
  id: string
  kind: Kind
  title: string
  description: string
  location: string
  topics?: string[]
  example?: boolean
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
  supportPrivacyUrl?: string
}

export interface SupportAnswer {
  text: string
  links: { label: string; path: string }[]
  ai?: boolean
}

export interface SupportTurn {
  id: string
  question: string
  answer: SupportAnswer
  createdAt: string
}

export interface UserProfile {
  displayName: string
  bio: string
  contacts: string
  interests: string[]
  skills: string[]
  seekingMentor: boolean
  availableToMentor: boolean
  discoverable: boolean
  shareBio: boolean
  shareContacts: boolean
  allowMessages: boolean
}

export interface SuggestedActivity extends Listing {
  reason: string
}

export interface SuggestedPerson {
  profileRef?: string
  displayName: string
  interests: string[]
  skills: string[]
  reason?: string
  example?: boolean
  availableToMentor?: boolean
}

export interface PublicProfileData {
  displayName: string
  bio?: string
  contacts?: string
  interests: string[]
  skills: string[]
  availableToMentor: boolean
  canMessage: boolean
  example?: boolean
}

export interface ProfileResponse {
  profile: UserProfile | null
}

export interface InboxNotification {
  id: string
  senderName: string
  text: string
  replyRef?: string
  activityId?: string
  activityTitle?: string
  createdAt: string
  readAt?: string
}

export type OrganizerMode = 'off' | 'contacts' | 'messages'

export interface OrganizerSettings {
  mode: OrganizerMode
  contacts?: string
  canEdit: boolean
  canMessage: boolean
}

export interface NotificationInbox {
  items: InboxNotification[]
  unread: number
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

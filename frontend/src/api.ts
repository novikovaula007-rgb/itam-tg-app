export type Kind = 'event' | 'course'

export interface Activity {
  id: string
  kind: Kind
  title: string
  description: string
  location: string
  coverUrl?: string
  topics?: string[]
  provisional?: boolean
  startsAt: string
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

export interface UserProfile {
  displayName: string
  fullName?: string
  about?: string
  studyGroup?: string
  interests: string[]
  skills: string[]
  seekingMentor: boolean
  availableToMentor: boolean
  discoverable: boolean
}

export interface SuggestedPerson {
  photoUrl?: string
  profileRef?: string
  displayName: string
  studyGroup?: string
  interests: string[]
  skills: string[]
  reason?: string
  availableToMentor?: boolean
}

export interface PublicProfileData {
  photoUrl?: string
  telegramUsername?: string
  canApply?: boolean
  mentorRequestSent?: boolean
  displayName: string
  studyGroup?: string
  mentorBio?: string
  about?: string
  interests: string[]
  skills: string[]
  availableToMentor: boolean
}

export type MentorRequestStatus = 'pending' | 'accepted' | 'rejected' | 'withdrawn'

export interface MentorRequest {
  name: string
  profileRef?: string
  topic: string
  status: MentorRequestStatus
  createdAt: string
}

export interface MentorRequests {
  incoming: MentorRequest[]
  outgoing: MentorRequest[]
}

export interface ProfileResponse {
  profile: UserProfile | null
  needsOnboarding?: boolean
}

export type OrganizerMode = 'off' | 'contacts'

export interface OrganizerSettings {
  mode: OrganizerMode
  contacts?: string
  canEdit: boolean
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

export function setProfileVisibility(headers: Headers, discoverable: boolean, confirmWelcome = false) {
  const requestHeaders = new Headers(headers)
  requestHeaders.set('Content-Type', 'application/json')
  return request<{ profile: UserProfile }>('/profile/visibility', {
    method: 'PUT', headers: requestHeaders, body: JSON.stringify({ discoverable, confirmWelcome }),
  })
}

export function recordProgress(id: string, action: 'registration' | 'checkin' | 'cancel', headers: Headers, code?: string) {
  const requestHeaders = new Headers(headers)
  if (code !== undefined) requestHeaders.set('Content-Type', 'application/json')
  const path = '/activities/' + encodeURIComponent(id) + '/' + (action === 'checkin' ? 'checkin' : 'registration')
  return request<Progress>(path, {
    method: action === 'cancel' ? 'DELETE' : 'PUT', headers: requestHeaders,
    body: code === undefined ? undefined : JSON.stringify({ code }),
  })
}

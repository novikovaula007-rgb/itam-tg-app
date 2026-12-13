import { useState } from 'react'
import { telegram } from './telegram'

type AvatarProps = { className: string; name?: string; photoUrl?: string }

export function TelegramAvatar({ className, name }: Omit<AvatarProps, 'photoUrl'>) {
  const user = telegram?.initData ? telegram.initDataUnsafe?.user : undefined
  return <Avatar className={className} name={name || user?.first_name} photoUrl={user?.photo_url} />
}

export function Avatar({ className, name = '', photoUrl }: AvatarProps) {
  const [failedPhoto, setFailedPhoto] = useState<string>()
  const initials = name.trim().split(/\s+/).slice(0, 2).map((part) => Array.from(part)[0] ?? '').join('').toLocaleUpperCase()

  return <span className={className} aria-hidden="true">
    {photoUrl && /^(?:https:\/\/|\/(?![/\\]))/i.test(photoUrl) && photoUrl !== failedPhoto ? (
      <img className="size-full object-cover" src={photoUrl} alt="" referrerPolicy="no-referrer"
        onError={() => setFailedPhoto(photoUrl)} />
    ) : initials || (
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
        <circle cx="12" cy="8" r="3.5" />
        <path d="M5 20a7 7 0 0 1 14 0" />
      </svg>
    )}
  </span>
}

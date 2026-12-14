import { useState } from 'react'
import { setProfileVisibility } from './api'
import { useLocale } from './Locale'

export function ProfileVisibility({ checked, onChange, disabled = false, firstVisit = false }: {
  checked: boolean
  onChange: (checked: boolean) => void
  disabled?: boolean
  firstVisit?: boolean
}) {
  const { t } = useLocale()
  return <label className="profile-visibility card">
    <span className="profile-visibility-icon" aria-hidden="true">
      <img src="/home/mentors.png" alt="" width="64" height="48" />
    </span>
    <span className="min-w-0">
      <strong className="block">{t(firstVisit ? 'Показывать мой профиль' : 'Публичный профиль')}</strong>
      <span className="profile-visibility-description">{t('Участники смогут увидеть ваше имя, фото, группу, описание, интересы, навыки и Telegram-ник, если он есть.')}</span>
    </span>
    <input className="profile-switch" type="checkbox" role="switch" checked={checked} disabled={disabled}
      onChange={(event) => onChange(event.target.checked)} />
  </label>
}

export function ProfileWelcome({ headers, initiallyPublic, onComplete }: {
  headers: Headers
  initiallyPublic: boolean
  onComplete: () => void
}) {
  const { t } = useLocale()
  const [visible, setVisible] = useState(initiallyPublic)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')

  async function finish(discoverable: boolean) {
    if (pending) return
    setPending(true)
    setError('')
    try {
      await setProfileVisibility(headers, discoverable, true)
      onComplete()
    } catch (issue) {
      setError((issue as Error).message)
      setPending(false)
    }
  }

  return <section className="profile-welcome" aria-labelledby="profile-welcome-title">
    <header className="profile-welcome-heading">
      <span className="profile-welcome-brand">ITAM</span>
      <h1 id="profile-welcome-title">{t('Найдите своих в ITAM')}</h1>
      <p>{t('С открытым профилем другим участникам проще найти вас и познакомиться.')}</p>
    </header>
    <ul className="profile-welcome-features">
      <li>
        <span className="profile-welcome-feature-icon" aria-hidden="true">
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor"
            strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round">
            <circle cx="9" cy="8" r="3" />
            <path d="M3 19v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2M16 5a3 3 0 0 1 0 6m2 2.5a4 4 0 0 1 3 3.9V19" />
          </svg>
        </span>
        <div><strong>{t('Найдите одногруппников')}</strong>
          <p>{t('Ищите участников по учебной группе.')}</p></div>
      </li>
      <li>
        <span className="profile-welcome-feature-icon" aria-hidden="true">
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor"
            strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round">
            <circle cx="10" cy="13" r="5.5" />
            <path d="m14 17 4.5 4.5M18.5 2l1.2 2.8L22.5 6l-2.8 1.2L18.5 10l-1.2-2.8L14.5 6l2.8-1.2L18.5 2Z" />
          </svg>
        </span>
        <div><strong>{t('Поиск по интересам')}</strong>
          <p>{t('Находите людей с похожими интересами и навыками.')}</p></div>
      </li>
    </ul>
    <ProfileVisibility firstVisit checked={visible} disabled={pending} onChange={setVisible} />
    <p className="text-sm text-muted">{t('Видимость можно изменить в профиле в любой момент.')}</p>
    <div className="profile-welcome-actions">
      <button className="button primary" type="button" disabled={pending} onClick={() => void finish(visible)}>
        {t(pending ? 'Сохраняем изменения…' : 'Продолжить')}
      </button>
      <button className="button secondary" type="button" disabled={pending} onClick={() => void finish(false)}>
        {t('Оставить профиль закрытым')}
      </button>
    </div>
    {error && <p className="error" role="alert">{t(error)}</p>}
  </section>
}

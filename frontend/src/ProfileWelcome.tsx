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
      <img src="/home/mentors.png" alt="" width="64" height="48" />
      <h1 id="profile-welcome-title">{t('Найдите своих в ITAM')}</h1>
      <p>{t('С открытым профилем другим участникам проще найти вас и познакомиться.')}</p>
    </header>
    <ul className="profile-welcome-features">
      <li><span aria-hidden="true">▦</span><div><strong>{t('Найдите одногруппников')}</strong>
        <p>{t('Ищите участников по учебной группе.')}</p></div></li>
      <li><span aria-hidden="true">✦</span><div><strong>{t('Поиск по интересам')}</strong>
        <p>{t('Находите людей с похожими интересами и навыками.')}</p></div></li>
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

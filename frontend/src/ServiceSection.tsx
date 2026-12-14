import { useState } from 'react'
import { clubs } from './clubs'
import type { Club } from './clubs'
import { ExternalLink, itamURL } from './components'
import { useLocale } from './Locale'
import { normalizeTopic } from './TopicFilters'

const mentoring = {
  title: 'Менторская программа',
  description: 'Найдите наставника и обсудите свой учебный или карьерный план.',
}

function ClubCover({ club, large = false }: { club: Club; large?: boolean }) {
  return <div className={'club-cover club-cover-' + club.id + (large ? ' club-cover-large' : '')} aria-hidden="true">
    <img src={`/clubs/${club.id}.svg`} alt="" loading={large ? 'eager' : 'lazy'} decoding="async" />
  </div>
}

export function ServiceSection({ mentorshipURL, serviceID }: { mentorshipURL: string; serviceID?: string }) {
  const { t } = useLocale()
  const [query, setQuery] = useState('')
  const clubsOnly = serviceID === 'clubs'
  const club = clubs.find(({ id }) => id === serviceID)
  const terms = normalizeTopic(query).split(' ').filter(Boolean)
  const matches = (fields: readonly string[]) => {
    const text = normalizeTopic(fields.flatMap((field) => [field, t(field)]).join(' '))
    return terms.every((term) => text.includes(term))
  }
  const visibleClubs = clubs.filter(({ title, description, topics }) => matches([title, description, ...topics, 'Клубы']))
  const showStar = !clubsOnly && terms.length === 0

  if (serviceID && !clubsOnly) return <section className="space-y-4">
    <a className="text-link inline-flex" href="#services">← {t("Сервисы ITAM")}</a>
    {club ? <article className="card club-detail">
      <ClubCover club={club} large />
      <div className="space-y-4 p-5 sm:p-7">
        <h1 className="section-title">{t(club.title)}</h1>
        <p className="text-muted">{t(club.description)}</p>
        <ul className="flex flex-wrap gap-2" aria-label={t("Темы клуба")}>
          {club.topics.map((topic) => <li className="person-tag" key={topic}>{t(topic)}</li>)}
        </ul>
        <ExternalLink className="button secondary" url={itamURL + 'club/' + club.slug}>{t("Страница клуба ↗")}</ExternalLink>
      </div>
    </article> : serviceID === 'mentoring' ? <article className="card space-y-4 p-5 sm:p-7">
      <h1 className="section-title">{t(mentoring.title)}</h1>
      <p className="text-muted">{t(mentoring.description)}</p>
      <div className="flex flex-wrap gap-2">
        <a className="button primary" href="#mentors">{t("Менторы")}</a>
        <ExternalLink className="button secondary" url={mentorshipURL}>{t("Открыть сайт ITAM ↗")}</ExternalLink>
      </div>
    </article> : <h1 className="section-title">{t("Сервис не найден")}</h1>}
  </section>

  return <section className="services-list space-y-5">
    {clubsOnly && <a className="text-link inline-flex" href="#services">← {t("Сервисы ITAM")}</a>}
    <div className="services-heading">
      <h1 className="section-title">{t(clubsOnly ? "Клубы ITAM" : "Сервисы ITAM")}</h1>
      {!clubsOnly && <span className="services-search-mascot" aria-hidden="true">
        <img src="/services/itam-star.webp" alt="" width="960" height="960" draggable={false} />
        <span>?</span>
      </span>}
    </div>
    <input className="field w-full" type="search" aria-label={t("Поиск по клубам и сервисам")} placeholder={t("Поиск по клубам и сервисам")}
      maxLength={100} value={query} onChange={(event) => setQuery(event.target.value)} />
    {visibleClubs.length > 0 && <section className="space-y-3" aria-label={t("Клубы ITAM")}>
      {!clubsOnly && <h2 className="text-xl font-bold">{t("Клубы ITAM")}</h2>}
      <ul className="club-grid">
        {visibleClubs.map((item) => <li key={item.id}>
          <a className="card club-card" href={'#services/' + item.id}>
            <ClubCover club={item} />
            <div className="club-card-copy">
              {clubsOnly ? <h2>{t(item.title)}</h2> : <h3>{t(item.title)}</h3>}
              <p>{t(item.description)}</p>
            </div>
            <span className="club-card-arrow" aria-hidden="true">↗</span>
          </a>
        </li>)}
      </ul>
    </section>}
    {showStar && <div className="services-star" aria-hidden="true">
      <img src="/services/itam-star.webp" alt="" width="960" height="960" decoding="async" draggable={false} />
    </div>}
    {!visibleClubs.length && <p className="card p-5 text-muted">{t("По вашему запросу ничего не найдено.")}</p>}
  </section>
}

import { useState } from 'react'
import { clubs } from './clubs'
import type { Club } from './clubs'
import { ExternalLink, itamURL } from './components'
import { useLocale } from './Locale'
import { normalizeTopic } from './TopicFilters'
import { opportunities } from './opportunities'
import { opportunityDetails } from './opportunityDetails'

const mentoring = {
  title: 'Менторская программа',
  description: 'Найдите наставника и обсудите свой учебный или карьерный план.',
}

function ClubCover({ club, large = false }: { club: Club; large?: boolean }) {
  return <div className={'club-cover club-cover-' + club.id + (large ? ' club-cover-large' : '')} aria-hidden="true">
    <img src={`/clubs/${club.id}.svg`} alt="" loading={large ? 'eager' : 'lazy'} decoding="async" />
  </div>
}

function preloadClubMascot(id: Club['id']) {
  const image = new Image()
  image.fetchPriority = 'low'
  image.src = `/clubs/stars/${id}.webp`
}

export function ServiceSection({ mentorshipURL, serviceID }: { mentorshipURL: string; serviceID?: string }) {
  const { t } = useLocale()
  const [query, setQuery] = useState('')
  const clubsOnly = serviceID === 'clubs'
  const opportunitiesOnly = serviceID === 'opportunities'
  const opportunity = opportunities.find(({ id }) => serviceID === 'opportunity-' + id)
  const club = clubs.find(({ id }) => id === serviceID)
  const terms = normalizeTopic(query).split(' ').filter(Boolean)
  const matches = (fields: readonly string[]) => {
    const text = normalizeTopic(fields.flatMap((field) => [field, t(field)]).join(' '))
    return terms.every((term) => text.includes(term))
  }
  const visibleClubs = clubs.filter(({ title, description, topics }) => matches([title, description, ...topics, 'Клубы']))
  const visibleOpportunities = opportunities.filter(({ title, description }) => matches([title, description, 'Возможности']))
  const showStar = !clubsOnly && !opportunitiesOnly && terms.length === 0
  const searchLabel = t("Поиск по клубам и сервисам")

  if (opportunity) {
    const detail = opportunityDetails[opportunity.id]
    return <section className="mx-auto max-w-2xl space-y-5">
    <a className="text-link inline-flex" href="#services/opportunities">← {t('Все возможности')}</a>
    <div className="opportunity-art rounded-2xl" aria-hidden="true">{t(detail.cover)}</div>
    <article className="space-y-6">
      <h1 className="section-title">{t(opportunity.title)}</h1>
      <p className="text-muted">{t(opportunity.description)}</p>
      {opportunity.id === 'hackathon-guide' && <nav className="card grid gap-2 p-4" aria-label={t('Содержание')}>
        <h2 className="font-bold">{t('Содержание')}</h2>
        {detail.sections.map(({ title }, index) => title && <button className="text-link text-left" key={title} type="button"
          onClick={() => document.getElementById('opportunity-section-' + index)?.scrollIntoView()}>{t(title)}</button>)}
      </nav>}
      {detail.sections.map(({ title, paragraphs, items, ordered, links }, index) => {
        const List = ordered ? 'ol' : 'ul'
        return <section id={'opportunity-section-' + index} className="opportunity-copy space-y-3" key={index}>
          {title && <h2 className="text-xl font-bold">{t(title)}</h2>}
          {paragraphs?.map((paragraph) => <p key={paragraph}>{t(paragraph)}</p>)}
          {items && <List className={(ordered ? 'list-decimal' : 'list-disc') + ' space-y-2 pl-5'}>
            {items.map((item) => <li key={item}>{t(item)}</li>)}
          </List>}
          {links && <ul className="space-y-2">{links.map(({ label, href }) => <li key={label}>
            {href.startsWith('#') ? <a className="text-link" href={href}>{t(label)}</a>
              : <ExternalLink className="text-link" url={href}>{t(label)} ↗</ExternalLink>}
          </li>)}</ul>}
        </section>
      })}
      {opportunity.href && opportunity.action && (opportunity.href.startsWith('#')
        ? <a className="button primary" href={opportunity.href}>{t(opportunity.action)}</a>
        : <ExternalLink className="button primary" url={opportunity.href}>{t(opportunity.action)} ↗</ExternalLink>)}
    </article>
    </section>
  }

  if (serviceID && !clubsOnly && !opportunitiesOnly) return <section className="space-y-4">
    <a className="text-link inline-flex" href="#services">← {t("Сервисы ITAM")}</a>
    {club ? <><article className="card club-detail">
      <ClubCover club={club} large />
      <div className="space-y-4 p-5 sm:p-7">
        <h1 className="section-title">{t(club.title)}</h1>
        <p className="text-muted">{t(club.description)}</p>
        <ul className="flex flex-wrap gap-2" aria-label={t("Темы клуба")}>
          {club.topics.map((topic) => <li className="person-tag" key={topic}>{t(topic)}</li>)}
        </ul>
        <ExternalLink className="button secondary" url={itamURL + 'club/' + club.slug}>{t("Страница клуба ↗")}</ExternalLink>
      </div>
    </article>
      <img className="club-mascot" src={`/clubs/stars/${club.id}.webp`} alt="" decoding="async" draggable={false} />
    </> : serviceID === 'mentoring' ? <article className="card space-y-4 p-5 sm:p-7">
      <h1 className="section-title">{t(mentoring.title)}</h1>
      <p className="text-muted">{t(mentoring.description)}</p>
      <div className="flex flex-wrap gap-2">
        <a className="button primary" href="#mentors">{t("Менторы")}</a>
        <ExternalLink className="button secondary" url={mentorshipURL}>{t("Открыть сайт ITAM ↗")}</ExternalLink>
      </div>
    </article> : <h1 className="section-title">{t("Сервис не найден")}</h1>}
  </section>

  return <section className="services-list space-y-5">
    <div className="services-heading">
      <h1 className="section-title">{t("Сервисы ITAM")}</h1>
      <span className="services-search-mascot" aria-hidden="true">
        <img src="/services/itam-star-small.webp" alt="" width="180" height="180" draggable={false} />
        <span>?</span>
      </span>
    </div>
    <input className="field w-full" type="search" aria-label={searchLabel} placeholder={searchLabel}
      maxLength={100} value={query} onChange={(event) => setQuery(event.target.value)} />
    <nav className="filters topic-filters" aria-label={t('Сервисы ITAM')}>
      <a className="service-filter" href="#services/clubs" aria-current={!opportunitiesOnly ? 'page' : undefined}>
        <svg aria-hidden="true" width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="9" cy="8" r="3" /><path d="M3 19v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2M16 5a3 3 0 0 1 0 6m2 2.5a4 4 0 0 1 3 3.9V19" />
        </svg> {t('Клубы')}
      </a>
      <a className="service-filter" href="#services/opportunities" aria-current={opportunitiesOnly ? 'page' : undefined}>
        <svg aria-hidden="true" width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="9" /><path d="m15.7 8.3-2 5.4-5.4 2 2-5.4Z" />
        </svg> {t('Возможности')}
      </a>
    </nav>
    {!opportunitiesOnly && visibleClubs.length > 0 && <section className="space-y-3" aria-label={t("Клубы ITAM")}>
      <h2 className="text-xl font-bold">{t("Клубы ITAM")}</h2>
      <ul className="club-grid">
        {visibleClubs.map((item) => <li key={item.id}>
          <a className="card club-card" href={'#services/' + item.id}
            onPointerEnter={() => preloadClubMascot(item.id)} onFocus={() => preloadClubMascot(item.id)}>
            <ClubCover club={item} />
            <div className="club-card-copy">
              <h3>{t(item.title)}</h3>
              <p>{t(item.description)}</p>
            </div>
            <span className="club-card-arrow" aria-hidden="true">↗</span>
          </a>
        </li>)}
      </ul>
    </section>}
    {showStar && <div className="services-star" aria-hidden="true">
      <img src="/services/itam-star.webp" alt="" width="960" height="960" loading="lazy" decoding="async" draggable={false} />
    </div>}
    {opportunitiesOnly && <ul className="opportunity-grid">
      {visibleOpportunities.map((item) => <li key={item.id}>
        <a className="card opportunity-card" href={'#services/opportunity-' + item.id}>
          <div className="opportunity-art" aria-hidden="true">{t(opportunityDetails[item.id].cover)}</div>
          <div className="space-y-1 p-4">
            <h2 className="font-bold">{t(item.title)}</h2>
            <p className="text-sm text-muted">{t(item.description)}</p>
          </div>
        </a>
      </li>)}
    </ul>}
    {!(opportunitiesOnly ? visibleOpportunities : visibleClubs).length &&
      <p className="card p-5 text-muted">{t("По вашему запросу ничего не найдено.")}</p>}
  </section>
}

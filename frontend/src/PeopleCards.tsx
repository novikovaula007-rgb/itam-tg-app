import { Avatar } from './Avatar'
import { useLocale } from './Locale'
import type { SuggestedPerson } from './api'

export type ProfileOrigin = 'people' | 'mentors' | 'search'

export function PeopleCards({ items, origin, compact = false }: { items: SuggestedPerson[]; origin: ProfileOrigin; compact?: boolean }) {
  const { t } = useLocale()
  if (compact) return <ul className="recommendation-people grid list-none gap-3 md:grid-cols-2">
    {items.map((person, index) => {
      const tags = [...new Set([...person.skills, ...person.interests])].slice(0, 4)
      const content = <>
        <Avatar className="person-monogram" name={person.displayName} photoUrl={person.photoUrl} />
        <div className="min-w-0">
          <h3 className="wrap-break-word font-bold">{person.displayName}</h3>
          <p className="text-sm text-muted">{t(person.availableToMentor ? 'Ментор' : 'Участник ITAM')}</p>
          {person.studyGroup && <p className="wrap-break-word text-sm text-muted">{person.studyGroup}</p>}
          {person.reason && <p className="mt-1 wrap-break-word text-sm text-muted">{person.reason}</p>}
          {tags.length > 0 && <div className="mt-2 flex flex-wrap gap-1.5">
            {tags.map((tag) => <span className="person-tag" key={tag}>{tag}</span>)}
          </div>}
        </div>
        {person.profileRef && <span className="person-chevron" aria-hidden="true">›</span>}
      </>
      return <li key={person.profileRef || `${person.displayName}-${index}`}>
        {person.profileRef ? <a className="card recommendation-person" href={`#person/${person.profileRef}/${origin}`}>{content}</a>
          : <article className="card recommendation-person">{content}</article>}
      </li>
    })}
  </ul>
  return <ul className="grid list-none gap-3 md:grid-cols-2">
    {items.map((person, index) => <li className="card p-5 sm:p-6" key={person.profileRef || `${person.displayName}-${index}`}>
      {person.profileRef ? <a className="block space-y-3 rounded-sm" href={`#person/${person.profileRef}/${origin}`}>
        <PersonSummary person={person} />
        <span className="text-link">{t("Открыть профиль ↗")}</span>
      </a> : <div className="space-y-3"><PersonSummary person={person} /></div>}
    </li>)}
  </ul>
}

function PersonSummary({ person }: { person: SuggestedPerson }) {
  const { t } = useLocale()
  return <>
    <div className="flex flex-wrap items-center gap-2">
      <h3 className="wrap-break-word text-xl font-bold tracking-tight">{person.displayName}</h3>
      {person.availableToMentor && <span className="status">{t("Ментор")}</span>}
    </div>
    {person.reason && <p className="text-sm font-semibold text-muted">{person.reason}</p>}
    {person.interests.length > 0 && <p className="wrap-break-word text-sm"><strong>{t("Интересы")}</strong> · {person.interests.join(', ')}</p>}
    {person.skills.length > 0 && <p className="wrap-break-word text-sm"><strong>{t("Навыки")}</strong> · {person.skills.join(', ')}</p>}
  </>
}

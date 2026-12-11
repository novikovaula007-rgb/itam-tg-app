import type { SuggestedPerson } from './api'

export type ProfileOrigin = 'people' | 'mentors' | 'search'

export function PeopleCards({ items, origin }: { items: SuggestedPerson[]; origin: ProfileOrigin }) {
  return <ul className="grid list-none gap-3 md:grid-cols-2">
    {items.map((person, index) => <li className="card p-5 sm:p-6" key={person.profileRef || `${person.displayName}-${index}`}>
      {person.profileRef ? <a className="block space-y-3 rounded-sm" href={`#person/${person.profileRef}/${origin}`}>
        <PersonSummary person={person} />
        <span className="text-link">Открыть профиль ↗</span>
      </a> : <div className="space-y-3"><PersonSummary person={person} /></div>}
    </li>)}
  </ul>
}

function PersonSummary({ person }: { person: SuggestedPerson }) {
  return <>
    <div className="flex flex-wrap items-center gap-2">
      <h3 className="wrap-break-word text-xl font-bold tracking-tight">{person.displayName}</h3>
      {person.availableToMentor && <span className="status">Ментор</span>}
      {person.example && <span className="kind border text-muted">Тестовый пример</span>}
    </div>
    {person.reason && <p className="text-sm font-semibold text-muted">{person.reason}</p>}
    {person.interests.length > 0 && <p className="wrap-break-word text-sm"><strong>Интересы</strong> · {person.interests.join(', ')}</p>}
    {person.skills.length > 0 && <p className="wrap-break-word text-sm"><strong>Навыки</strong> · {person.skills.join(', ')}</p>}
  </>
}

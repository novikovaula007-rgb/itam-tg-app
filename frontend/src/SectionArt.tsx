const illustrations = {
  courses: <>
    <path d="M56 70h16l4 14H52z" fill="currentColor" opacity=".65" />
    <rect x="44" y="82" width="40" height="8" rx="4" fill="currentColor" />
    <rect x="18" y="15" width="92" height="59" rx="11" fill="currentColor" />
    <rect x="25" y="22" width="78" height="45" rx="6" fill="#17192b" />
    <path d="m52 35-8 9 8 9m24-18 8 9-8 9m-8-20-8 22" fill="none" stroke="#fff" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
    <path d="M79 59h11" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" />
  </>,
  events: <>
    <rect x="16" y="19" width="85" height="61" rx="12" fill="currentColor" />
    <path d="M16 41V31a12 12 0 0 1 12-12h61a12 12 0 0 1 12 12v10Z" fill="#174350" opacity=".65" />
    <path d="M36 14v16m44-16v16" stroke="currentColor" strokeWidth="7" strokeLinecap="round" />
    {[27, 44, 61, 78].map((x) => <rect key={x} x={x} y="47" width="11" height="9" rx="2.5" fill="#174350" opacity=".32" />)}
    {[27, 44, 61].map((x) => <rect key={x} x={x} y="62" width="11" height="9" rx="2.5" fill="#174350" opacity={x === 61 ? '.8' : '.32'} />)}
    <circle cx="95" cy="72" r="20" fill="#172936" stroke="currentColor" strokeWidth="4" />
    <path d="M95 62v11h8" stroke="#fff" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
  </>,
  people: <>
    <rect x="57" y="13" width="54" height="60" rx="10" fill="#253b68" stroke="currentColor" strokeWidth="3.5" />
    <circle cx="84" cy="33" r="8" fill="currentColor" opacity=".8" />
    <path d="M69 59a15 15 0 0 1 30 0v2H69z" fill="currentColor" opacity=".8" />
    <rect x="17" y="33" width="57" height="56" rx="10" fill="#1b344b" stroke="#a9eaff" strokeWidth="3.5" />
    <circle cx="45" cy="52" r="8" fill="#a9eaff" />
    <path d="M30 77a15 15 0 0 1 30 0v2H30z" fill="#a9eaff" />
  </>,
  mentors: <>
    <circle cx="37" cy="58" r="12" fill="currentColor" opacity=".75" />
    <path d="M17 86a20 20 0 0 1 40 0v2H17z" fill="currentColor" opacity=".75" />
    <circle cx="88" cy="58" r="12" fill="currentColor" />
    <path d="M68 86a20 20 0 0 1 40 0v2H68z" fill="currentColor" />
    <path d="M50 11h34a12 12 0 0 1 0 24H62l-10 8v-8h-2a12 12 0 0 1 0-24Z" fill="#ffe1fc" />
    <path d="M55 23h.1m11.9 0h.1m11.9 0h.1" stroke="#583362" strokeWidth="4" strokeLinecap="round" />
  </>,
}

export function SectionArt({ kind, className }: { kind: keyof typeof illustrations; className: string }) {
  return <svg className={className} width="128" height="96" viewBox="0 0 128 96" aria-hidden="true" focusable="false">
    <path d="M12 17q1.5 6 7 7-5.5 1-7 7-1.5-6-7-7 5.5-1 7-7Zm103 58q1.5 6 7 7-5.5 1-7 7-1.5-6-7-7 5.5-1 7-7Z" fill="currentColor" opacity=".8" />
    {illustrations[kind]}
  </svg>
}

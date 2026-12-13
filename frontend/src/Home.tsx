import { useLocale } from './Locale'
import { clubs } from './clubs'

const sections = [
  {
    id: 'courses',
    title: 'Курсы',
    description: 'Найти, чему научиться',
  },
  {
    id: 'events',
    title: 'События',
    description: 'Узнать, что будет дальше',
  },
  {
    id: 'people',
    title: 'Люди',
    description: 'Найти по имени, группе или навыкам',
  },
  {
    id: 'mentors',
    title: 'Менторы',
    description: 'Найти наставника',
  },
] as const

export function Home() {
  const { t } = useLocale()

  return (
    <section className="home-screen" aria-labelledby="home-title">
      <h1 className="sr-only" id="home-title">{t("Главная")}</h1>
      <nav className="catalog-posters" aria-labelledby="home-title">
        {sections.map((section) => (
          <a className={'catalog-poster poster-' + section.id} key={section.id} href={'#' + section.id}>
            <img className="poster-art" src={'/home/' + section.id + '.png'} width="64" height="48" alt="" />
            <span className="poster-arrow" aria-hidden="true">↗</span>
            <span className="poster-copy">
              <strong>{t(section.title)}</strong>
              <span>{t(section.description)}</span>
            </span>
          </a>
        ))}
        <a className="catalog-poster poster-services" href="#services">
          <span className="poster-arrow" aria-hidden="true">↗</span>
          <span className="poster-copy">
            <strong>{t('Сервисы ITAM')}</strong>
            <span>{t('Клубы и программы')}</span>
          </span>
          <span className="poster-club-logos" aria-hidden="true">
            {clubs.map((club) => <span className="poster-club-logo" key={club.id}>
              <img src={'/clubs/' + club.id + '.svg'} alt="" decoding="async" draggable={false} />
            </span>)}
          </span>
        </a>
      </nav>
    </section>
  )
}

const itamBot = 'https://t.me/itatmisis_bot'
const university = 'https://misis.ru/students/card_student/communities/itam/'
const competitions = 'https://misis.ru/university/struktura-universiteta/centers/olympiads/'

export const opportunities = [
  { id: 'mentoring', title: 'Программа менторства', description: 'Выбери специалиста, сформулируй запрос и развивайся вместе с ITAM.Alumni.', href: '#mentors', action: 'Выбрать ментора' },
  { id: 'community', title: 'Где нас найти?', description: 'Клубы, сообщества и пространства ITAM в Университете МИСИС.', href: '#services/clubs', action: 'Посмотреть клубы' },
  { id: 'hackathon-guide', title: 'База знаний Хакатон-клуба', description: 'Материалы для подготовки к хакатонам и командной работе.', href: 'https://itatmisis.ru/club/hakaton', action: 'Открыть страницу Хакатон-клуба' },
  { id: 'competition-support', title: 'Поддержка на соревнованиях', description: 'Как получить поддержку сообщества для участия в соревнованиях.', href: competitions, action: 'Поддержка от МИСИС' },
  { id: 'trips', title: 'Выездные поездки', description: 'Возможности участвовать в профильных выездных мероприятиях.', href: competitions, action: 'Сборы и соревнования МИСИС' },
  { id: 'course-credit', title: 'Перезачёт предметов', description: 'Справка о возможностях перезачёта результатов профильной активности.', href: itamBot, action: 'Открыть ITAM.Bot' },
  { id: 'coworking', title: 'Коворкинг ITAM', description: 'Пространство для учёбы, проектов, встреч команд и клубов.', href: university, action: 'Открыть страницу ITAM в МИСИС' },
  { id: 'education', title: 'Образование', description: 'Курсы и образовательные программы ITAM.', href: '#courses', action: 'Посмотреть курсы' },
  { id: 'events', title: 'Мероприятия', description: 'Лекции, митапы, соревнования и встречи сообщества.', href: '#events', action: 'Открыть события' },
  { id: 'team', title: 'Подбор команды', description: 'Найди участников для проекта, хакатона или соревнования.', href: '#people', action: 'Найти участников' },
  { id: 'achievements', title: 'Мои достижения', description: 'Здесь появятся твои достижения.' },
]

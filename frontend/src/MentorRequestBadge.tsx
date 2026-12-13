import type { MentorRequestStatus } from './api'
import { useLocale } from './Locale'

const labels: Record<MentorRequestStatus, string> = {
  pending: 'На рассмотрении',
  accepted: 'Принята',
  rejected: 'Отклонена',
  withdrawn: 'Отозвана',
}

export function MentorRequestBadge({ status = 'pending' }: { status?: MentorRequestStatus }) {
  const { t } = useLocale()
  return <span className="status mentor-request-status" data-status={status}>{t(labels[status])}</span>
}

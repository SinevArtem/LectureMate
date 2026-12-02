import { UserRound } from 'lucide-react'
import { useState } from 'react'
import type { Student } from '../../data/profile'

export function Avatar({ student, size = 'small' }: { student: Student; size?: 'small' | 'large' }) {
  const [failed, setFailed] = useState('')
  const src = student.avatarUpdatedAt
    ? '/api/avatars/' + encodeURIComponent(student.username) + '?v=' + encodeURIComponent(student.avatarUpdatedAt)
    : ''

  return (
    <span aria-hidden="true" className={`grid shrink-0 place-items-center overflow-hidden rounded-full border border-border bg-surface-2 text-muted ${size === 'large' ? 'h-16 w-16' : 'h-10 w-10'}`}>
      {src && failed !== src
        ? <img src={src} alt="" className="h-full w-full object-cover" onError={() => setFailed(src)} />
        : <UserRound className={size === 'large' ? 'h-8 w-8' : 'h-5 w-5'} />}
    </span>
  )
}

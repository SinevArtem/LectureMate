import { useEffect, useRef } from 'react'
import type { Profile } from '../../data/profile'

const dayMs = 24 * 60 * 60 * 1000
const monthFormat = new Intl.DateTimeFormat('ru', { month: 'short', timeZone: 'UTC' })
const dayFormat = new Intl.DateTimeFormat('ru', { dateStyle: 'long', timeZone: 'UTC' })
const pluralRules = new Intl.PluralRules('ru')
const counts = { one: 'задача', few: 'задачи', many: 'задач', other: 'задач' }
const intensity = ['bg-surface-2', 'bg-emerald-950 text-white', 'bg-emerald-800 text-white', 'bg-emerald-600', 'bg-emerald-400']

function dayName(date: Date, count: number) {
  const plural = pluralRules.select(count)
  return `${dayFormat.format(date)} · ${count} ${counts[plural as keyof typeof counts]}`
}

export function ActivityCalendar({ activity, selected, onSelect }: {
  activity: Profile['activity']
  selected: string
  onSelect: (date: string) => void
}) {
  const scroll = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (scroll.current) scroll.current.scrollLeft = scroll.current.scrollWidth
  }, [activity.today])
  const firstDay = new Date(activity.start + 'T00:00:00Z')
  const lastDay = new Date(activity.today + 'T00:00:00Z').getTime()
  const start = firstDay.getTime() - ((firstDay.getUTCDay() + 6) % 7) * dayMs
  const weeks = Array.from({ length: Math.floor((lastDay - start) / (7 * dayMs)) + 1 }, (_, week) => {
    const dates = Array.from({ length: 7 }, (_, day) => new Date(start + (week * 7 + day) * dayMs))
    const monthStart = dates.find((date) => date.getUTCDate() === 1 && date >= firstDay && date.getTime() <= lastDay)
    return { dates, month: monthStart ? monthFormat.format(monthStart) : '' }
  })
  const total = Object.values(activity.days).reduce((sum, count) => sum + count, 0)

  return (
    <section className="mt-8 rounded-xl border border-border bg-surface px-4 py-4 sm:px-5" aria-labelledby="activity-title">
      <div className="mb-3 flex flex-wrap items-baseline justify-between gap-2">
        <h2 id="activity-title" className="text-lg font-semibold">Активность за год</h2>
        <p className="text-sm text-muted">Решено задач: {total}</p>
      </div>
      <div className="overflow-x-auto pb-2" ref={scroll}>
        <div className="flex w-max gap-1">
          <div className="mt-5 grid shrink-0 grid-rows-7 gap-1 text-[10px] leading-3 text-muted" aria-hidden="true">
            <span>Пн</span><span /><span>Ср</span><span /><span>Пт</span><span /><span>Вс</span>
          </div>
          {weeks.map(({ dates, month }) => (
            <div key={dates[0].toISOString()} className="flex w-3 flex-col gap-1">
              <span className="mb-1 h-3 whitespace-nowrap text-[10px] leading-3 text-muted" aria-hidden="true">{month}</span>
              {dates.map((date) => {
                const day = date.toISOString().slice(0, 10)
                const count = activity.days[day] ?? 0
                const color = intensity[Math.min(count, 4)]
                const label = dayName(date, count)
                if (!count) {
                  return <span key={day} aria-hidden="true" className={`h-3 w-3 rounded-[3px] ${day >= activity.start && day <= activity.today ? color : ''}`} title={label} />
                }
                return (
                  <button key={day} type="button" className={`control-feedback h-3 w-3 shrink-0 rounded-[3px] hover:ring-2 hover:ring-accent ${color} ${selected === day ? 'ring-2 ring-accent' : ''}`}
                    aria-label={label} title={label} aria-pressed={selected === day}
                    onClick={() => onSelect(day)} />
                )
              })}
            </div>
          ))}
        </div>
      </div>
      <div className="mt-2 flex flex-wrap justify-between gap-2 text-xs text-muted">
        <span>{total ? 'Выберите день, чтобы увидеть задачи.' : 'За этот период решённых задач пока нет.'}</span>
        <span className="flex items-center gap-1">
          Меньше {intensity.map((color) => <span key={color} className={`h-3 w-3 rounded-[3px] ${color}`} aria-hidden="true" />)} Больше
        </span>
      </div>
    </section>
  )
}

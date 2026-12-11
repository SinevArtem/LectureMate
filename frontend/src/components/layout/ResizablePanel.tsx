import { useCallback, useEffect, useState, type CSSProperties, type PointerEvent, type ReactNode } from 'react'
import { PanelLeftOpen, PanelRightOpen } from 'lucide-react'
import { cn } from '../../lib/utils'

interface ResizablePanelProps {
  side: 'left' | 'right'
  storageKey: string
  defaultWidth: number
  minWidth: number
  maxWidth?: number
  mobileClassName?: string
  label: string
  children: ReactNode
}

// ResizablePanel renders a side panel that is full-width on mobile and a
// drag-resizable column on desktop. The drag handle sits on the inner edge
// (between the board and the panel). Dragging past the minimum or
// double-clicking the divider collapses the panel into a narrow rail.
export function ResizablePanel({
  side,
  storageKey,
  defaultWidth,
  minWidth,
  maxWidth = 560,
  mobileClassName = '',
  label,
  children,
}: ResizablePanelProps) {
  const [width, setWidth] = useState(() => {
    const saved = Number(localStorage.getItem(storageKey + ':width'))
    return saved >= minWidth && saved <= maxWidth ? saved : defaultWidth
  })
  const [collapsed, setCollapsed] = useState(() => localStorage.getItem(storageKey + ':collapsed') === '1')

  useEffect(() => {
    localStorage.setItem(storageKey + ':width', String(width))
  }, [storageKey, width])
  useEffect(() => {
    localStorage.setItem(storageKey + ':collapsed', collapsed ? '1' : '0')
  }, [storageKey, collapsed])

  const startDrag = useCallback((event: PointerEvent<HTMLDivElement>) => {
    event.preventDefault()
    const startX = event.clientX
    const startWidth = width
    const wasCollapsed = collapsed
    const direction = side === 'left' ? 1 : -1
    const onMove = (move: globalThis.PointerEvent) => {
      const delta = direction * (move.clientX - startX)
      if (wasCollapsed) {
        if (delta < 48) return
        setCollapsed(false)
        setWidth(Math.min(maxWidth, Math.max(minWidth, defaultWidth + delta)))
        return
      }
      const next = startWidth + delta
      if (next < minWidth * 0.6) {
        setCollapsed(true)
      } else {
        setCollapsed(false)
        setWidth(Math.min(maxWidth, Math.max(minWidth, next)))
      }
    }
    const onUp = () => {
      window.removeEventListener('pointermove', onMove)
      window.removeEventListener('pointerup', onUp)
      document.body.style.cursor = ''
    }
    document.body.style.cursor = 'col-resize'
    window.addEventListener('pointermove', onMove)
    window.addEventListener('pointerup', onUp)
  }, [collapsed, defaultWidth, maxWidth, minWidth, side, width])

  const expandIcon = side === 'left' ? <PanelLeftOpen className="h-4 w-4" /> : <PanelRightOpen className="h-4 w-4" />

  const dragHandle = (
    <div
      onPointerDown={startDrag}
      onDoubleClick={() => setCollapsed(!collapsed)}
      title={collapsed ? 'Потяните, чтобы развернуть панель' : 'Перетащите, чтобы изменить ширину. Двойной клик — скрыть.'}
      className="group hidden w-4 shrink-0 cursor-col-resize touch-none items-center justify-center md:flex"
    >
      <span className="h-14 w-1.5 rounded-full bg-border/70 transition group-hover:bg-accent/60 group-active:bg-accent" />
    </div>
  )

  if (collapsed) {
    return (
      <>
        {side === 'right' && dragHandle}
        <div className="hidden min-h-0 w-11 shrink-0 md:block">
          <button
            type="button"
            onClick={() => setCollapsed(false)}
            title={`Показать панель «${label}»`}
            className="flex h-full w-full flex-col items-center gap-2 rounded-2xl border border-border bg-surface py-3 text-muted transition hover:text-text"
          >
            {expandIcon}
            <span className="text-[10px] [writing-mode:vertical-rl]">{label}</span>
          </button>
        </div>
        {side === 'left' && dragHandle}
      </>
    )
  }

  return (
    <>
      {side === 'right' && dragHandle}
      <div
        className={cn('min-h-0 shrink-0 md:w-[var(--panel-width)]', mobileClassName)}
        style={{ '--panel-width': width + 'px' } as CSSProperties}
      >
        {children}
      </div>
      {side === 'left' && dragHandle}
    </>
  )
}

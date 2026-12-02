import { useCallback, useEffect, useRef, useState } from 'react'
import type { Editor } from 'tldraw'

type FormulaRow = {
  line: number
  latex: string
  status: 'correct' | 'incorrect' | 'unchecked' | 'unreadable'
  message: string
}

type Completion = { saved: boolean; points: number }

const autoCheckInterval = 10_000
const drawingPause = 1_000

async function exportBoard(editor: Editor, useSelection: boolean) {
  const selection = useSelection ? editor.getSelectedShapeIds() : []
  const ids = selection.length ? selection : [...editor.getCurrentPageShapeIds()]
  const bounds = selection.length ? editor.getSelectionPageBounds() : editor.getCurrentPageBounds()
  if (!ids.length || !bounds) {
    throw new Error('Сначала напишите формулу на доске.')
  }

  const padding = 12
  const longestSide = Math.max(bounds.w, bounds.h) + 2 * padding
  try {
    const { blob } = await editor.toImage(ids, {
      format: 'png',
      background: true,
      darkMode: false,
      padding,
      pixelRatio: 1,
      scale: Math.min(3, 1600 / longestSide),
    })
    return blob
  } catch {
    throw new Error('Не удалось сделать снимок доски. Попробуйте выделить формулу.')
  }
}

export function useFormulaRecognition(editor: Editor | null, taskId: string, onSolved: (taskId: string) => void) {
  const [results, setResults] = useState<(FormulaRow & { id: number; manual: boolean })[]>([])
  const [isRecognizing, setIsRecognizing] = useState(false)
  const [autoEnabled, setAutoEnabled] = useState(true)
  const [error, setError] = useState('')
  const [completion, setCompletion] = useState<Completion | null>(null)
  const pending = useRef<{ controller: AbortController; automatic: boolean } | null>(null)
  const nextId = useRef(0)
  const revision = useRef(0)
  const lastEdit = useRef(0)
  const checkedSnapshot = useRef('')

  useEffect(() => () => {
    pending.current?.controller.abort()
    pending.current = null
  }, [])

  useEffect(() => {
    if (!editor) return
    return editor.store.listen(() => {
      revision.current++
      lastEdit.current = performance.now()
    }, { scope: 'document' })
  }, [editor])

  const submit = useCallback(async (
    endpoint: 'recognize' | 'discriminant',
    contentType: string,
    prepare: () => Promise<Blob | string>,
    isCurrent: () => boolean = () => true,
    automatic = false,
  ) => {
    if (pending.current) return
    const request = new AbortController()
    pending.current = { controller: request, automatic }
    setError('')
    setIsRecognizing(true)

    try {
      const body = await prepare()
      if (request.signal.aborted || !isCurrent()) return
      const response = await fetch('/api/' + endpoint + '?' + new URLSearchParams({ task: taskId }), {
        method: 'POST',
        headers: { 'Content-Type': contentType },
        body,
        signal: request.signal,
      }).catch(() => {
        throw new Error('Не удалось подключиться к backend распознавания.')
      })
      const data = await response.json().catch(() => null)
      if (!response.ok || !Array.isArray(data?.rows) || !data.rows.length) {
        throw new Error(data?.error ?? 'Сервис распознавания недоступен. Попробуйте позже.')
      }
      if (request.signal.aborted || !isCurrent()) return
      const recognized = (data.rows as FormulaRow[]).map((row) => ({ ...row, id: nextId.current++, manual: endpoint === 'discriminant' }))
      setResults((previous) => [
        ...(endpoint === 'discriminant' ? previous : previous.filter((row) => row.manual)),
        ...recognized,
      ])
      if (data.completion) {
        setCompletion(data.completion as Completion)
        onSolved(taskId)
      }
      if (typeof data.error === 'string') setError(data.error)
    } catch (reason) {
      if (!request.signal.aborted && isCurrent()) {
        setError(reason instanceof Error ? reason.message : 'Не удалось распознать формулу.')
      }
    } finally {
      if (pending.current?.controller === request) {
        pending.current = null
        setIsRecognizing(false)
      }
    }
  }, [onSolved, taskId])

  const recognize = useCallback((automatic = false) => {
    if (!editor || pending.current) return
    const snapshot = () => editor.getCurrentPageId() + ':' + revision.current
    const key = snapshot()
    const fullBoard = automatic || editor.getSelectedShapeIds().length === 0
    if (automatic && checkedSnapshot.current === key) return
    if (fullBoard && editor.getCurrentPageShapeIds().size > 0) checkedSnapshot.current = key
    return submit('recognize', 'image/png', () => exportBoard(editor, !automatic), () => key === snapshot(), automatic)
  }, [editor, submit])

  useEffect(() => {
    if (!editor || !autoEnabled) return
    const tick = window.setInterval(() => {
      if (document.visibilityState !== 'visible' || pending.current || editor.inputs.getIsPointing() ||
          editor.getEditingShapeId() || performance.now() - lastEdit.current < drawingPause) return
      if (!editor.getCurrentPageShapeIds().size) {
        setResults((previous) => previous.some((row) => !row.manual) ? previous.filter((row) => row.manual) : previous)
        return
      }
      void recognize(true)
    }, autoCheckInterval)
    return () => window.clearInterval(tick)
  }, [autoEnabled, editor, recognize])

  function toggleAuto(enabled: boolean) {
    setAutoEnabled(enabled)
    if (!enabled && pending.current?.automatic) {
      pending.current.controller.abort()
      checkedSnapshot.current = ''
    }
  }

  function checkValue(value: string) {
    return submit('discriminant', 'text/plain; charset=UTF-8', async () => value)
  }

  function clear() {
    setResults([])
    setError('')
  }

  return { results, isRecognizing, error, completion, autoEnabled, toggleAuto, recognize, checkValue, clear }
}

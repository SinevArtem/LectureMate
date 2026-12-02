import { useEffect, useRef, useState } from 'react'
import type { Editor } from 'tldraw'

type FormulaRow = {
  line: number
  latex: string
  status: 'correct' | 'incorrect' | 'unchecked' | 'unreadable'
  message: string
}

async function exportBoard(editor: Editor) {
  const selection = editor.getSelectedShapeIds()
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

export function useFormulaRecognition(editor: Editor | null, taskId: string) {
  const [results, setResults] = useState<(FormulaRow & { id: number; manual: boolean })[]>([])
  const [isRecognizing, setIsRecognizing] = useState(false)
  const [error, setError] = useState('')
  const pending = useRef<AbortController | null>(null)
  const nextId = useRef(0)

  useEffect(() => () => pending.current?.abort(), [])

  async function submit(endpoint: 'recognize' | 'discriminant', contentType: string, prepare: () => Promise<Blob | string>) {
    if (pending.current) return
    const request = new AbortController()
    pending.current = request
    setError('')
    setIsRecognizing(true)

    try {
      const body = await prepare()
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
      if (request.signal.aborted) return
      const recognized = (data.rows as FormulaRow[]).map((row) => ({ ...row, id: nextId.current++, manual: endpoint === 'discriminant' }))
      setResults((previous) => [...previous, ...recognized])
      if (typeof data.error === 'string') setError(data.error)
    } catch (reason) {
      if (!request.signal.aborted) {
        setError(reason instanceof Error ? reason.message : 'Не удалось распознать формулу.')
      }
    } finally {
      if (!request.signal.aborted) {
        pending.current = null
        setIsRecognizing(false)
      }
    }
  }

  function recognize() {
    if (editor) return submit('recognize', 'image/png', () => exportBoard(editor))
  }

  function checkValue(value: string) {
    return submit('discriminant', 'text/plain; charset=UTF-8', async () => value)
  }

  function clear() {
    setResults([])
    setError('')
  }

  return { results, isRecognizing, error, recognize, checkValue, clear }
}

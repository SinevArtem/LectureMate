import { useMemo } from 'react'
import katex from 'katex'
import 'katex/dist/katex.min.css'

function stripDelimiters(source: string) {
  const text = source.trim()
  for (const [open, close] of [['$$', '$$'], ['$', '$'], ['\\[', '\\]'], ['\\(', '\\)']]) {
    if (text.startsWith(open) && text.endsWith(close) && text.length > open.length + close.length) {
      return text.slice(open.length, -close.length).trim()
    }
  }
  return text
}

export function Formula({ source }: { source: string }) {
  const text = stripDelimiters(source)
  const markup = useMemo(() => {
    if (text.length > 1024 || !/[\d\\=<>√]/.test(text)) return null
    const latex = text
      .replace(/([0-9])\s+(?=[0-9])/g, '$1')
      .replace(/(?<=\d)\s*,\s*(?=\d)/g, '{,}')
      .replace(/^\s*(Ответ)\s*([:.=]?)\s*/i, '\\text{$1$2}\\enspace ')
    try {
      return katex.renderToString(latex, {
        trust: false,
        strict: 'ignore',
        throwOnError: true,
        maxExpand: 100,
        maxSize: 8,
      })
    } catch {
      return null
    }
  }, [text])

  if (!markup) return <span className="whitespace-pre-wrap break-words">{text}</span>
  return <span dangerouslySetInnerHTML={{ __html: markup }} />
}

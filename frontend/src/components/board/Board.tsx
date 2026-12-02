import { Tldraw, type Editor } from 'tldraw'
import { getAssetUrlsByImport } from '@tldraw/assets/imports.vite'
import 'tldraw/tldraw.css'

const assetUrls = getAssetUrlsByImport()

export function Board({ onMount }: { onMount: (editor: Editor) => void }) {
  return (
    <div className="relative h-full w-full overflow-hidden rounded-2xl border border-border bg-white">
      <Tldraw onMount={onMount} assetUrls={assetUrls} licenseKey={import.meta.env.VITE_TLDRAW_LICENSE_KEY} />
    </div>
  )
}

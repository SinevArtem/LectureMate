import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

const proxy = {
  '/api': 'http://127.0.0.1:8787',
}

export default defineConfig({
  plugins: [react(), tailwindcss()],
  optimizeDeps: { exclude: ['@tldraw/assets/imports.vite'] },
  server: { proxy },
  preview: { proxy },
})

import { contextBridge, ipcRenderer } from 'electron'
import type { HealthResult } from './server.js'

export type SettingsInfo = {
  serverUrl: string
  defaultServerUrl: string
  version: string
}

export type SaveResult = { ok: true; serverUrl: string } | { ok: false; error: string }

const api = {
  getSettings: (): Promise<SettingsInfo> => ipcRenderer.invoke('settings:get'),
  saveServerUrl: (serverUrl: string): Promise<SaveResult> => ipcRenderer.invoke('settings:save', serverUrl),
  checkServer: (serverUrl?: string): Promise<HealthResult> => ipcRenderer.invoke('server:check', serverUrl),
  closeSettings: (): Promise<void> => ipcRenderer.invoke('settings:close'),
}

contextBridge.exposeInMainWorld('lecturemateDesktop', api)

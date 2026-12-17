import { contextBridge, ipcRenderer } from 'electron'
import type { IpcRendererEvent } from 'electron'
import type { HealthResult } from './server.js'
import type { LocalServerStatus, RunEvent } from './local-server.js'

export type SettingsInfo = {
  serverUrl: string
  defaultServerUrl: string
  projectPath: string | null
  version: string
}

export type SaveResult = { ok: true; serverUrl: string } | { ok: false; error: string }
export type LocalActionResult = { ok: true } | { ok: false; error: string }

const api = {
  getSettings: (): Promise<SettingsInfo> => ipcRenderer.invoke('settings:get'),
  saveServerUrl: (serverUrl: string): Promise<SaveResult> => ipcRenderer.invoke('settings:save', serverUrl),
  checkServer: (serverUrl?: string): Promise<HealthResult> => ipcRenderer.invoke('server:check', serverUrl),
  closeSettings: (): Promise<void> => ipcRenderer.invoke('settings:close'),
  chooseProjectDir: (): Promise<string | null> => ipcRenderer.invoke('project:choose'),
  getLocalServerStatus: (): Promise<LocalServerStatus> => ipcRenderer.invoke('local-server:status'),
  startLocalServer: (): Promise<LocalActionResult> => ipcRenderer.invoke('local-server:start'),
  stopLocalServer: (): Promise<LocalActionResult> => ipcRenderer.invoke('local-server:stop'),
  onLocalServerEvent: (listener: (event: RunEvent) => void): (() => void) => {
    const handler = (_event: IpcRendererEvent, payload: RunEvent) => listener(payload)
    ipcRenderer.on('local-server:event', handler)
    return () => ipcRenderer.removeListener('local-server:event', handler)
  },
}

contextBridge.exposeInMainWorld('lecturemateDesktop', api)

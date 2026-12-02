import { BrowserRouter, Route, Routes, useMatch } from 'react-router-dom'
import { FullscreenProvider, useFullscreen } from './context/FullscreenContext'
import { AppHeader } from './components/layout/AppHeader'
import { Dashboard } from './pages/Dashboard'
import { SolvePage } from './pages/SolvePage'
import { LibraryPage } from './pages/LibraryPage'
import { ProfilePage } from './pages/ProfilePage'
import { FriendsPage } from './pages/FriendsPage'
import { useFriendships } from './hooks/useFriendships'

function AppShell() {
  const { isFullscreen } = useFullscreen()
  const friends = useFriendships(useMatch('/friends') !== null)

  return (
    <div className="flex min-h-screen flex-col bg-bg text-text">
      {/* Скрываем через CSS — компонент остаётся в дереве */}
      <div className={isFullscreen ? 'hidden' : ''}>
        <AppHeader hasFriendRequests={friends.hasIncoming} />
      </div>

      <main className="flex-1">
        <Routes>
          <Route path="/" element={<Dashboard />} />
          <Route path="/solve" element={<SolvePage />} />
          <Route path="/library" element={<LibraryPage />} />
          <Route path="/profile" element={<ProfilePage hasFriendRequests={friends.hasIncoming} onSessionChange={friends.reset} />} />
          <Route path="/profile/:username" element={<ProfilePage hasFriendRequests={friends.hasIncoming} onSessionChange={friends.reset} />} />
          <Route path="/friends" element={<FriendsPage entries={friends.entries} loadError={friends.error} refresh={friends.refresh} />} />
        </Routes>
      </main>
    </div>
  )
}

export default function App() {
  return (
    <FullscreenProvider>
      <BrowserRouter>
        <AppShell />
      </BrowserRouter>
    </FullscreenProvider>
  )
}

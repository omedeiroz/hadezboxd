import { useState } from 'react'
import { Route, Routes, useLocation } from 'react-router'
import { api } from './api'
import { RequireAuth, useAuth } from './auth'
import { Header } from './components/Header'
import { QuickLogModal } from './components/QuickLogModal'
import { Footer, Loading } from './components/Status'
import { errorMessage } from './format'
import { useAsync } from './hooks'
import { SignInPage, SignUpPage } from './pages/AuthPages'
import { DiaryPage } from './pages/DiaryPage'
import { DirectorPage } from './pages/DirectorPage'
import { FilmPage } from './pages/FilmPage'
import { HomePage, PopularPage } from './pages/HomePage'
import { ImportPage } from './pages/ImportPage'
import { WatchlistPage } from './pages/WatchlistPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { PickPage } from './pages/PickPage'
import { LikesPage, ProfilePage, ReviewsPage, WatchedFilmsPage } from './pages/ProfilePages'
import { SettingsPage } from './pages/SettingsPage'
import { SearchPage } from './pages/SearchPage'

const AUTH_PATHS = ['/entrar', '/criar-conta']

export default function App() {
  const location = useLocation()
  const { user, ready } = useAuth()
  const [quickLogOpen, setQuickLogOpen] = useState(false)
  const health = useAsync(() => api.health(), [])

  // O cabeçalho flutua sobre o backdrop na página do filme, no destaque do início e no login.
  const path = location.pathname
  const overlayHeader =
    path.startsWith('/filme/') || (!user && (path === '/' || AUTH_PATHS.includes(path)))

  return (
    <div className="app">
      <Header overlay={overlayHeader} onLog={() => setQuickLogOpen(true)} />

      {health.error ? (
        <div className="banner" role="alert">
          <div className="container">{errorMessage(health.error)}</div>
        </div>
      ) : health.data && !health.data.tmdb_configured ? (
        <div className="banner" role="alert">
          <div className="container">
            O token do TMDB não está configurado. Defina TMDB_READ_ACCESS_TOKEN em backend/.env e reinicie o
            backend.
          </div>
        </div>
      ) : null}

      <main className={`site-body${overlayHeader ? '' : ' site-body--gradient'}`}>
        {!ready ? (
          <div className="page-loading">
            <Loading />
          </div>
        ) : (
          <Routes>
            <Route path="/" element={<HomePage />} />
            <Route path="/populares" element={<PopularPage />} />
            <Route path="/perfil" element={<RequireAuth><ProfilePage /></RequireAuth>} />
            <Route path="/configuracoes" element={<RequireAuth><SettingsPage /></RequireAuth>} />
            <Route path="/meus-filmes" element={<RequireAuth><WatchedFilmsPage /></RequireAuth>} />
            <Route path="/resenhas" element={<RequireAuth><ReviewsPage /></RequireAuth>} />
            <Route path="/curtidos" element={<RequireAuth><LikesPage /></RequireAuth>} />
            <Route path="/quero-assistir" element={<RequireAuth><WatchlistPage /></RequireAuth>} />
            <Route path="/sortear" element={<RequireAuth><PickPage /></RequireAuth>} />
            <Route path="/importar" element={<RequireAuth><ImportPage /></RequireAuth>} />
            <Route path="/entrar" element={<SignInPage />} />
            <Route path="/criar-conta" element={<SignUpPage />} />
            <Route path="/busca" element={<SearchPage />} />
            <Route path="/filme/:id" element={<FilmPage />} />
            <Route path="/diretor/:id" element={<DirectorPage />} />
            <Route
              path="/diario"
              element={
                <RequireAuth>
                  <DiaryPage />
                </RequireAuth>
              }
            />
            <Route path="*" element={<NotFoundPage />} />
          </Routes>
        )}
      </main>

      <Footer />

      {quickLogOpen && user && <QuickLogModal onClose={() => setQuickLogOpen(false)} />}
    </div>
  )
}

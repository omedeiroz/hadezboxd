import { useEffect, useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { api } from '../api'
import { useAuth } from '../auth'
import { CloseIcon, PlusIcon } from '../components/icons'
import { PickPreferencesForm } from '../components/PickPreferencesForm'
import { Poster } from '../components/Poster'
import { FilmSearchModal } from '../components/QuickLogModal'
import { ErrorBox, Loading } from '../components/Status'
import { FAVORITE_SLOTS } from '../film'
import { errorMessage } from '../format'
import { useAsync, useDocumentTitle } from '../hooks'
import type { FavoriteFilm } from '../types'

type Slots = (FavoriteFilm | null)[]

const POSITIONS = Array.from({ length: FAVORITE_SLOTS }, (_, i) => i + 1)

function toSlots(favorites: FavoriteFilm[]): Slots {
  return POSITIONS.map((position) => favorites.find((f) => f.position === position) ?? null)
}

/** "Editar perfil": nome de exibição, bio e os 5 filmes favoritos. */
export function SettingsPage() {
  useDocumentTitle('Editar perfil')
  const { user, updateUser } = useAuth()
  const navigate = useNavigate()
  const profile = useAsync(() => api.profile(), [user?.id])

  const [displayName, setDisplayName] = useState('')
  const [bio, setBio] = useState('')
  const [slots, setSlots] = useState<Slots>(() => POSITIONS.map(() => null))
  const [picking, setPicking] = useState<number | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!profile.data) return
    setDisplayName(profile.data.user.display_name)
    setBio(profile.data.user.bio)
    setSlots(toSlots(profile.data.favorites))
  }, [profile.data])

  if (!user) return null

  async function save(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const saved = await api.updateProfile({
        display_name: displayName,
        bio,
        favorites: slots.flatMap((film, i) =>
          film
            ? [
                {
                  position: i + 1,
                  tmdb_id: film.tmdb_id,
                  title: film.title,
                  release_date: film.release_date,
                  poster_path: film.poster_path,
                },
              ]
            : [],
        ),
      })
      updateUser(saved.user)
      navigate('/perfil')
    } catch (err) {
      setError(errorMessage(err))
      setBusy(false)
    }
  }

  function setSlot(index: number, film: FavoriteFilm | null) {
    setSlots((current) => current.map((slot, i) => (i === index ? film : slot)))
  }

  return (
    <div className="container settings-page">
      <h1 className="settings-title">Configurações da conta</h1>
      <nav className="settings-tabs" aria-label="Configurações">
        <span className="is-active">Perfil</span>
      </nav>

      {profile.loading ? (
        <Loading />
      ) : profile.error ? (
        <ErrorBox error={profile.error} onRetry={profile.reload} />
      ) : (
        <form className="settings-form" onSubmit={save}>
          <div className="settings-fields">
            <label className="auth-field">
              <span className="field-label">Nome de usuário</span>
              <input className="field field--dark" value={user.username} disabled />
            </label>
            <label className="auth-field">
              <span className="field-label">Nome de exibição</span>
              <input
                className="field field--dark"
                maxLength={50}
                value={displayName}
                placeholder={user.username}
                onChange={(e) => setDisplayName(e.target.value)}
              />
            </label>
            <label className="auth-field">
              <span className="field-label">E-mail</span>
              <input className="field field--dark" value={user.email} disabled />
            </label>
            <label className="auth-field">
              <span className="field-label">Bio</span>
              <textarea
                className="field field--dark settings-bio"
                maxLength={500}
                value={bio}
                onChange={(e) => setBio(e.target.value)}
              />
            </label>
          </div>

          <div className="settings-favorites">
            <h2 className="field-label">Filmes favoritos</h2>
            <p className="field-hint">Clique num espaço vazio para escolher um filme. Eles aparecem no perfil nessa ordem.</p>
            <div className="favorite-grid favorite-grid--edit">
              {slots.map((film, index) =>
                film ? (
                  <div key={index} className="favorite-slot is-filled">
                    <Poster
                      tmdbId={film.tmdb_id}
                      title={film.title}
                      year={film.year}
                      posterPath={film.poster_path}
                      link={false}
                    />
                    <button
                      type="button"
                      className="favorite-remove"
                      onClick={() => setSlot(index, null)}
                      aria-label={`Remover ${film.title} dos favoritos`}
                      title="Remover"
                    >
                      <CloseIcon size={14} />
                    </button>
                  </div>
                ) : (
                  <button
                    key={index}
                    type="button"
                    className="favorite-slot poster-slot"
                    onClick={() => setPicking(index)}
                    aria-label="Escolher filme favorito"
                  >
                    <PlusIcon size={20} />
                  </button>
                ),
              )}
            </div>
          </div>

          {error && (
            <p className="form-error settings-error" role="alert">
              {error}
            </p>
          )}

          <div className="settings-actions">
            <button type="submit" className="button button--green" disabled={busy}>
              {busy ? 'Salvando…' : 'Salvar alterações'}
            </button>
          </div>
        </form>
      )}

      <PickPreferencesForm />

      {picking !== null && (
        <FilmSearchModal
          title="Escolher filme favorito…"
          onClose={() => setPicking(null)}
          onPick={(movie) => {
            if (slots.some((s) => s?.tmdb_id === movie.id)) {
              setError(`“${movie.title}” já está nos seus favoritos.`)
            } else {
              setError(null)
              setSlot(picking, {
                position: picking + 1,
                tmdb_id: movie.id,
                title: movie.title,
                release_date: movie.release_date,
                year: movie.year,
                poster_path: movie.poster_path,
              })
            }
            setPicking(null)
          }}
        />
      )}
    </div>
  )
}

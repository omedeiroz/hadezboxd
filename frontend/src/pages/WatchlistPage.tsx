import { useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { api } from '../api'
import { useAuth } from '../auth'
import { CloseIcon } from '../components/icons'
import { Poster } from '../components/Poster'
import { ProfileHeader } from '../components/ProfileHeader'
import { Empty, ErrorBox, Loading } from '../components/Status'
import { errorMessage } from '../format'
import { useAsync, useDocumentTitle } from '../hooks'
import type { WatchlistItem } from '../types'
import { isWatchlistSort, pickFromWatchlist, sortWatchlist, WATCHLIST_SORTS } from '../watchlistView'

export function WatchlistPage() {
  useDocumentTitle('Quero assistir')
  const { user } = useAuth()
  const diary = useAsync(() => api.diary(), [user?.id])
  const list = useAsync(() => api.watchlist(), [user?.id])
  const [params, setParams] = useSearchParams()
  const sortParam = params.get('ordem')
  const sort = isWatchlistSort(sortParam) ? sortParam : 'added'
  const [picked, setPicked] = useState<WatchlistItem | null>(null)
  const [removing, setRemoving] = useState<Set<number>>(new Set())
  const [error, setError] = useState<string | null>(null)

  const items = useMemo(() => sortWatchlist(list.data ?? [], sort), [list.data, sort])

  async function remove(item: WatchlistItem) {
    setError(null)
    setRemoving((prev) => new Set(prev).add(item.tmdb_id))
    try {
      await api.removeFromWatchlist(item.tmdb_id)
      list.setData((prev) => (prev ?? []).filter((i) => i.tmdb_id !== item.tmdb_id))
      setPicked((p) => (p?.tmdb_id === item.tmdb_id ? null : p))
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setRemoving((prev) => {
        const next = new Set(prev)
        next.delete(item.tmdb_id)
        return next
      })
    }
  }

  const draw = () => setPicked((last) => pickFromWatchlist(items, last?.tmdb_id ?? null))

  return (
    <div className="container profile-page">
      <ProfileHeader entries={diary.data ?? []} />
      <h2 className="section-heading">
        <span>Quero assistir</span>
        {list.data && (
          <span className="section-count">
            {items.length.toLocaleString('pt-BR')} {items.length === 1 ? 'filme' : 'filmes'}
          </span>
        )}
      </h2>

      {list.loading ? (
        <Loading />
      ) : list.error ? (
        <ErrorBox error={list.error} onRetry={list.reload} />
      ) : items.length === 0 ? (
        <Empty>
          <p className="empty-title">Sua lista está vazia.</p>
          <p>
            Na página de um filme, toque em <strong>Quero ver</strong> para guardá-lo aqui. Quando você registrar o filme no
            diário, ele sai da lista sozinho.
          </p>
          <Link className="button" to="/populares">
            Ver filmes populares
          </Link>
        </Empty>
      ) : (
        <>
          <div className="watchlist-toolbar">
            <label className="diary-filter">
              <span>Ordenar</span>
              <select
                value={sort}
                onChange={(e) => setParams(e.target.value === 'added' ? {} : { ordem: e.target.value }, { replace: true })}
              >
                {WATCHLIST_SORTS.map((s) => (
                  <option key={s.value} value={s.value}>
                    {s.label}
                  </option>
                ))}
              </select>
            </label>
            <button type="button" className="button button--green" onClick={draw}>
              {picked ? 'Sortear outro' : 'Sortear um daqui'}
            </button>
          </div>

          {picked && (
            <section className="watchlist-pick" aria-live="polite">
              <Poster tmdbId={picked.tmdb_id} title={picked.title} year={picked.year} posterPath={picked.poster_path} size="md" />
              <div>
                <p className="watchlist-pick-label">Que tal hoje?</p>
                <h3 className="watchlist-pick-title">
                  <Link to={`/filme/${picked.tmdb_id}`}>{picked.title}</Link>
                  {picked.year && <span className="film-year"> {picked.year}</span>}
                </h3>
                {picked.original_title && picked.original_title !== picked.title && (
                  <p className="import-original">{picked.original_title}</p>
                )}
                <div className="watchlist-pick-actions">
                  <Link className="button button--green" to={`/filme/${picked.tmdb_id}`}>
                    Ver filme
                  </Link>
                  <button type="button" className="button" onClick={() => setPicked(null)}>
                    Fechar
                  </button>
                </div>
              </div>
            </section>
          )}

          {error && (
            <p className="form-error" role="alert">
              {error}
            </p>
          )}
          <div className="poster-grid poster-grid--8">
            {items.map((item) => (
              <div key={item.tmdb_id} className="poster-card">
                <div className="poster-card-frame">
                  <Poster tmdbId={item.tmdb_id} title={item.title} year={item.year} posterPath={item.poster_path} />
                  <div className="poster-actions">
                    <button
                      type="button"
                      className="watchlist-remove"
                      onClick={() => remove(item)}
                      disabled={removing.has(item.tmdb_id)}
                      aria-label={`Tirar ${item.title} da lista`}
                      title="Tirar da lista"
                    >
                      <CloseIcon size={16} />
                    </button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </>
      )}
    </div>
  )
}

import { useMemo, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router'
import { api, imageUrl } from '../api'
import { useAuth } from '../auth'
import { DIRECTOR_FILTERS, directorStats, filterFilmography, isDirectorFilter, isUpcoming } from '../directorView'
import { ClockIcon, EyeIcon, HeartIcon } from '../components/icons'
import { Poster } from '../components/Poster'
import { Empty, ErrorBox, Loading } from '../components/Status'
import { errorMessage, formatDate, starsText, today } from '../format'
import { useAsync, useDocumentTitle } from '../hooks'
import type { DirectedFilm } from '../types'
import { NotFoundPage } from './NotFoundPage'

export function DirectorPage() {
  const { id } = useParams()
  const personId = Number(id)
  const validId = Number.isInteger(personId) && personId > 0
  const { user } = useAuth()
  const director = useAsync(() => (validId ? api.director(personId) : Promise.resolve(null)), [personId, user?.id])
  const [params, setParams] = useSearchParams()
  const filterParam = params.get('filtro')
  const filter = isDirectorFilter(filterParam) ? filterParam : 'all'
  const showShorts = params.get('curtas') === '1'
  const [busy, setBusy] = useState<Set<number>>(new Set())
  const [error, setError] = useState<string | null>(null)
  const [bioOpen, setBioOpen] = useState(false)
  useDocumentTitle(director.data?.name ?? 'Diretor')

  const data = director.data
  const films = useMemo(() => filterFilmography(data?.films ?? [], filter, showShorts), [data, filter, showShorts])
  const stats = useMemo(() => directorStats(data?.films ?? [], showShorts, today()), [data, showShorts])
  const shortCount = data?.films.filter((f) => f.short).length ?? 0

  if (!validId) return <NotFoundPage />
  if (director.loading) return <div className="container"><Loading /></div>
  if (director.error || !data) {
    return (
      <div className="container narrow">
        <ErrorBox error={director.error} onRetry={director.reload} />
      </div>
    )
  }

  function setParam(key: string, value: string | null) {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }

  async function toggleWatchlist(film: DirectedFilm) {
    setError(null)
    setBusy((prev) => new Set(prev).add(film.id))
    try {
      if (film.in_watchlist) {
        await api.removeFromWatchlist(film.id)
      } else {
        await api.addToWatchlist({
          tmdb_id: film.id,
          title: film.title,
          original_title: film.original_title,
          release_date: film.release_date,
          poster_path: film.poster_path || null,
        })
      }
      director.setData((prev) =>
        prev && { ...prev, films: prev.films.map((f) => (f.id === film.id ? { ...f, in_watchlist: !film.in_watchlist } : f)) },
      )
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setBusy((prev) => {
        const next = new Set(prev)
        next.delete(film.id)
        return next
      })
    }
  }

  const photo = imageUrl(data.profile_path, 'w185')
  const life = [
    data.birthday && `Nascimento: ${formatDate(data.birthday)}${data.place_of_birth ? `, ${data.place_of_birth}` : ''}`,
    data.deathday && `Morte: ${formatDate(data.deathday)}`,
  ].filter(Boolean)
  const todayISO = today()

  return (
    <div className="container director-page">
      <header className="director-header">
        {photo ? (
          <img className="director-photo" src={photo} alt={data.name} />
        ) : (
          <span className="director-photo director-photo--empty" aria-hidden="true">
            {data.name.slice(0, 1)}
          </span>
        )}
        <div className="director-info">
          <p className="director-kicker">Filmes dirigidos por</p>
          <h1 className="director-name">{data.name}</h1>
          {life.map((line) => (
            <p key={line as string} className="director-life">
              {line}
            </p>
          ))}
          {user && stats.total > 0 && (
            <p className="director-stats">
              Você viu <strong>{stats.watched}</strong> de <strong>{stats.total}</strong>{' '}
              {stats.total === 1 ? 'filme' : 'filmes'}
              {stats.average !== null && (
                <>
                  {' · '}sua média <strong>{stats.average.toLocaleString('pt-BR')}</strong> ★
                </>
              )}
            </p>
          )}
          {data.biography && (
            <div className={`director-bio${bioOpen ? ' is-open' : ''}`}>
              <p>{data.biography}</p>
              {data.biography.length > 320 && (
                <button type="button" className="link-button" onClick={() => setBioOpen((o) => !o)}>
                  {bioOpen ? 'Mostrar menos' : 'Mostrar mais'}
                </button>
              )}
            </div>
          )}
        </div>
      </header>

      <h2 className="section-heading">
        <span>Filmografia</span>
        <span className="section-count">
          {films.length.toLocaleString('pt-BR')} {films.length === 1 ? 'filme' : 'filmes'}
        </span>
      </h2>

      {data.films.length > 0 && (
        <div className="watchlist-toolbar">
          {user && (
            <label className="diary-filter">
              <span>Mostrar</span>
              <select value={filter} onChange={(e) => setParam('filtro', e.target.value === 'all' ? null : e.target.value)}>
                {DIRECTOR_FILTERS.map((f) => (
                  <option key={f.value} value={f.value}>
                    {f.label}
                  </option>
                ))}
              </select>
            </label>
          )}
          {shortCount > 0 && (
            <label className="director-shorts">
              <input type="checkbox" checked={showShorts} onChange={(e) => setParam('curtas', e.target.checked ? '1' : null)} />
              Mostrar curtas ({shortCount})
            </label>
          )}
        </div>
      )}

      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}

      {films.length === 0 ? (
        <Empty>
          {data.films.length === 0
            ? 'O TMDB não tem filmes dirigidos por esta pessoa.'
            : filter === 'missing'
              ? 'Você já viu todos os filmes desta lista.'
              : filter === 'watched'
                ? 'Você ainda não viu nenhum filme desta lista.'
                : 'Só há curtas nesta filmografia. Marque “Mostrar curtas” para vê-los.'}
        </Empty>
      ) : (
        <div className="poster-grid poster-grid--8">
          {films.map((film) => {
            const upcoming = isUpcoming(film, todayISO)
            return (
              <div key={film.id} className={`poster-card${film.watched ? ' is-watched' : ''}`}>
                <div className="poster-card-frame">
                  <Poster tmdbId={film.id} title={film.title} year={film.year} posterPath={film.poster_path} />
                  {film.watched && (
                    <span className="director-watched" title="Você já viu">
                      <EyeIcon size={14} />
                      <span className="sr-only">Você já viu</span>
                    </span>
                  )}
                  {user && !film.watched && (
                    <div className={`poster-actions${film.in_watchlist ? ' is-pinned' : ''}`}>
                      <button
                        type="button"
                        className={`director-want${film.in_watchlist ? ' is-on' : ''}`}
                        onClick={() => toggleWatchlist(film)}
                        disabled={busy.has(film.id)}
                        aria-pressed={film.in_watchlist}
                        aria-label={film.in_watchlist ? `Tirar ${film.title} do Quero assistir` : `Quero ver ${film.title}`}
                        title={film.in_watchlist ? 'Na lista Quero assistir' : 'Quero ver'}
                      >
                        <ClockIcon size={16} />
                      </button>
                    </div>
                  )}
                </div>
                <p className="poster-meta">
                  <span>{upcoming ? (film.release_date ? `Estreia ${film.year}` : 'Em breve') : film.year}</span>
                  {film.short && <span className="director-tag">curta</span>}
                  {film.rating ? <span className="rating rating--muted">{starsText(film.rating)}</span> : null}
                  {film.liked && <HeartIcon size={11} className="like-icon" />}
                </p>
              </div>
            )
          })}
        </div>
      )}

      <p className="director-source">
        Filmografia do{' '}
        <a href={`https://www.themoviedb.org/person/${data.id}`} target="_blank" rel="noreferrer">
          TMDB
        </a>
        . {user ? null : <><Link to="/entrar">Entre</Link> para ver quais você já assistiu.</>}
      </p>
    </div>
  )
}

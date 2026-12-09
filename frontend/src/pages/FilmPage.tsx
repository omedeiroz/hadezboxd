import { useEffect, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router'
import { api, imageUrl } from '../api'
import { useAuth } from '../auth'
import { ClockIcon, EyeIcon, HeartIcon } from '../components/icons'
import { LikeButton } from '../components/LikeButton'
import { LogModal } from '../components/LogModal'
import { Poster } from '../components/Poster'
import { ErrorBox, Loading } from '../components/Status'
import { StarInput } from '../components/StarInput'
import { buildInput, filmFromDetails } from '../film'
import { errorMessage, formatDate, starsText, watchedText } from '../format'
import { useAsync, useDocumentTitle } from '../hooks'
import type { Credits, DiaryEntry, LogFields, MovieDetails } from '../types'
import { NotFoundPage } from './NotFoundPage'

export function FilmPage() {
  const { id } = useParams()
  const tmdbId = Number(id)
  const validId = Number.isInteger(tmdbId) && tmdbId > 0
  const movie = useAsync(() => (validId ? api.movie(tmdbId) : Promise.resolve(null)), [tmdbId])

  if (!validId) return <NotFoundPage />
  if (movie.loading) return <div className="film-page film-page--plain"><Loading /></div>
  if (movie.error || !movie.data) {
    return (
      <div className="film-page film-page--plain">
        <div className="container narrow">
          <ErrorBox error={movie.error} onRetry={movie.reload} />
        </div>
      </div>
    )
  }
  return <Film key={tmdbId} movie={movie.data} />
}

function Film({ movie }: { movie: MovieDetails }) {
  useDocumentTitle(movie.year ? `${movie.title} (${movie.year})` : movie.title)
  const film = filmFromDetails(movie)
  const { user } = useAuth()
  const credits = useAsync(() => api.credits(movie.id), [movie.id])
  const diary = useAsync(() => (user ? api.diaryEntry(movie.id) : Promise.resolve(null)), [movie.id, user?.id])
  const entry = diary.data
  const watchlist = useAsync(() => (user ? api.watchlistItem(movie.id) : Promise.resolve(null)), [movie.id, user?.id])
  const onWatchlist = Boolean(watchlist.data)
  const [params, setParams] = useSearchParams()
  const [logOpen, setLogOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)
  const backdrop = imageUrl(movie.backdrop_path, 'w1280')

  // Vindo do "+ Registrar": abre o diálogo assim que soubermos se já existe registro.
  useEffect(() => {
    if (params.get('registrar') === '1' && !diary.loading) {
      if (user) setLogOpen(true)
      setParams({}, { replace: true })
    }
  }, [params, diary.loading, setParams, user])

  async function quickSave(patch: Partial<LogFields>) {
    setBusy(true)
    setActionError(null)
    try {
      diary.setData(await api.saveEntry(buildInput(film, entry ?? null, patch)))
      // Registrar no diário tira o filme do "Quero assistir" (o backend já fez isso).
      watchlist.setData(null)
    } catch (err) {
      setActionError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  async function toggleWatchlist() {
    setBusy(true)
    setActionError(null)
    try {
      if (onWatchlist) {
        await api.removeFromWatchlist(movie.id)
        watchlist.setData(null)
      } else {
        watchlist.setData(
          await api.addToWatchlist({
            tmdb_id: film.tmdb_id,
            title: film.title,
            original_title: film.original_title,
            release_date: film.release_date,
            poster_path: film.poster_path,
          }),
        )
      }
    } catch (err) {
      setActionError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  async function removeEntry() {
    if (!window.confirm(`Remover “${movie.title}” do seu diário?`)) return
    setBusy(true)
    setActionError(null)
    try {
      await api.deleteEntry(movie.id)
      diary.setData(null)
    } catch (err) {
      setActionError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className={`film-page${backdrop ? ' film-page--backdrop' : ' film-page--plain'}`}>
      {backdrop && (
        <div className="backdrop" aria-hidden="true">
          <div className="backdrop-image" style={{ backgroundImage: `url(${backdrop})` }} />
        </div>
      )}

      <div className="container film-layout">
        <aside className="film-poster-col">
          <Poster
            tmdbId={movie.id}
            title={movie.title}
            year={movie.year}
            posterPath={movie.poster_path}
            size="lg"
            link={false}
          />
          <a
            className="film-tmdb-link"
            href={`https://www.themoviedb.org/movie/${movie.id}`}
            target="_blank"
            rel="noreferrer"
          >
            Ver no TMDB
          </a>
        </aside>

        <section className="film-main">
          <header className="film-header">
            <h1 className="film-title">{movie.title}</h1>
            {movie.year && <span className="film-year">{movie.year}</span>}
            {movie.director && (
              <span className="film-director">
                Dirigido por{' '}
                {movie.director_people?.length ? (
                  movie.director_people.map((person, i) => (
                    <span key={person.id}>
                      {i > 0 && (i === movie.director_people!.length - 1 ? ' e ' : ', ')}
                      <Link to={`/diretor/${person.id}`}>
                        <strong>{person.name}</strong>
                      </Link>
                    </span>
                  ))
                ) : (
                  <strong>{movie.director}</strong>
                )}
              </span>
            )}
            {movie.original_title && movie.original_title !== movie.title && (
              <p className="film-original">‘{movie.original_title}’</p>
            )}
          </header>

          <div className="film-body">
            <div className="film-content">
              {movie.tagline && <h2 className="tagline">{movie.tagline}</h2>}
              <div className="synopsis">
                <p>{movie.overview || 'Sinopse ainda não disponível em português.'}</p>
              </div>

              <FilmTabs movie={movie} credits={credits.data} creditsLoading={credits.loading} />

              {movie.runtime && (
                <p className="film-footer">
                  {movie.runtime} min
                  {movie.release_date && <> · Lançado em {formatDate(movie.release_date)}</>}
                </p>
              )}

              {entry && <YourEntry entry={entry} />}
            </div>

            <aside className="actions-panel" aria-label="Suas ações">
              {!user ? (
                <>
                  <Link className="actions-link" to={`/entrar?next=${encodeURIComponent(`/filme/${movie.id}`)}`}>
                    Entre para registrar, avaliar ou resenhar…
                  </Link>
                  <Link
                    className="actions-link actions-link--muted"
                    to={`/criar-conta?next=${encodeURIComponent(`/filme/${movie.id}`)}`}
                  >
                    Criar conta
                  </Link>
                </>
              ) : diary.loading ? (
                <Loading />
              ) : diary.error ? (
                <ErrorBox error={diary.error} onRetry={diary.reload} />
              ) : (
                <>
                  <div className={`actions-row actions-toggles${entry ? '' : ' actions-toggles--3'}`}>
                    <button
                      type="button"
                      className={`action-toggle action-watch${entry ? ' is-on' : ''}`}
                      aria-pressed={Boolean(entry)}
                      disabled={busy}
                      onClick={() => (entry ? removeEntry() : quickSave({}))}
                      title={entry ? 'Remover do diário' : 'Marcar como assistido hoje'}
                    >
                      <EyeIcon size={30} />
                      <span>{entry ? 'Assistido' : 'Assistir'}</span>
                    </button>
                    <div className="action-toggle action-like">
                      <LikeButton
                        liked={entry?.liked ?? false}
                        onChange={(liked) => quickSave({ liked })}
                        disabled={busy}
                        size={30}
                      />
                      <span>{entry?.liked ? 'Curtido' : 'Curtir'}</span>
                    </div>
                    {!entry && (
                      <button
                        type="button"
                        className={`action-toggle action-watchlist${onWatchlist ? ' is-on' : ''}`}
                        aria-pressed={onWatchlist}
                        disabled={busy || watchlist.loading}
                        onClick={toggleWatchlist}
                        title={onWatchlist ? 'Tirar do Quero assistir' : 'Guardar em Quero assistir'}
                      >
                        <ClockIcon size={30} />
                        <span>{onWatchlist ? 'Na lista' : 'Quero ver'}</span>
                      </button>
                    )}
                  </div>

                  <div className="actions-row actions-rate">
                    <span className="actions-label">{entry?.rating ? 'Avaliado' : 'Avaliar'}</span>
                    <StarInput value={entry?.rating ?? null} onChange={(rating) => quickSave({ rating })} disabled={busy} />
                  </div>

                  <button type="button" className="actions-link" onClick={() => setLogOpen(true)} disabled={busy}>
                    {entry ? 'Editar registro ou resenha…' : 'Resenhar ou registrar…'}
                  </button>
                  {entry && (
                    <button type="button" className="actions-link actions-link--muted" onClick={removeEntry} disabled={busy}>
                      Remover do diário
                    </button>
                  )}

                  {actionError && (
                    <p className="actions-error" role="alert">
                      {actionError}
                    </p>
                  )}
                </>
              )}
            </aside>
          </div>
        </section>
      </div>

      {logOpen && (
        <LogModal
          film={film}
          entry={entry ?? null}
          onClose={() => setLogOpen(false)}
          onSaved={(saved: DiaryEntry) => {
            diary.setData(saved)
            watchlist.setData(null)
            setLogOpen(false)
          }}
          onDeleted={() => {
            diary.setData(null)
            setLogOpen(false)
          }}
        />
      )}
    </div>
  )
}

type Tab = 'elenco' | 'equipe' | 'generos' | 'detalhes'

function FilmTabs({
  movie,
  credits,
  creditsLoading,
}: {
  movie: MovieDetails
  credits: Credits | null
  creditsLoading: boolean
}) {
  const [tab, setTab] = useState<Tab>('elenco')
  const tabs: { id: Tab; label: string }[] = [
    { id: 'elenco', label: 'Elenco' },
    { id: 'equipe', label: 'Equipe' },
    { id: 'generos', label: 'Gêneros' },
    { id: 'detalhes', label: 'Detalhes' },
  ]

  return (
    <div className="film-tabs">
      <div className="tabs" role="tablist" aria-label="Sobre o filme">
        {tabs.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            id={`tab-${t.id}`}
            aria-selected={tab === t.id}
            aria-controls={`panel-${t.id}`}
            className={`tab${tab === t.id ? ' is-active' : ''}`}
            onClick={() => setTab(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>

      <div className="tab-panel" role="tabpanel" id={`panel-${tab}`} aria-labelledby={`tab-${tab}`}>
        {tab === 'elenco' &&
          (creditsLoading ? (
            <p className="muted">Carregando elenco…</p>
          ) : credits && credits.cast.length > 0 ? (
            <p className="slugs">
              {credits.cast.map((member) => (
                <span key={member.name + member.character} className="slug" title={member.character || undefined}>
                  {member.name}
                </span>
              ))}
            </p>
          ) : (
            <p className="muted">Elenco não disponível.</p>
          ))}

        {tab === 'equipe' &&
          (creditsLoading ? (
            <p className="muted">Carregando equipe…</p>
          ) : credits && credits.directors.length > 0 ? (
            <dl className="crew-list">
              <dt>{credits.directors.length > 1 ? 'Direção' : 'Diretor'}</dt>
              <dd className="slugs">
                {credits.director_people?.length
                  ? credits.director_people.map((person) => (
                      <Link key={person.id} to={`/diretor/${person.id}`} className="slug">
                        {person.name}
                      </Link>
                    ))
                  : credits.directors.map((name) => (
                      <span key={name} className="slug">
                        {name}
                      </span>
                    ))}
              </dd>
            </dl>
          ) : (
            <p className="muted">Equipe não disponível.</p>
          ))}

        {tab === 'generos' &&
          (movie.genres.length > 0 ? (
            <p className="slugs">
              {movie.genres.map((genre) => (
                <span key={genre} className="slug">
                  {genre}
                </span>
              ))}
            </p>
          ) : (
            <p className="muted">Nenhum gênero informado.</p>
          ))}

        {tab === 'detalhes' && (
          <dl className="crew-list">
            {movie.original_title && (
              <>
                <dt>Título original</dt>
                <dd>{movie.original_title}</dd>
              </>
            )}
            {movie.original_language && (
              <>
                <dt>Idioma original</dt>
                <dd>{movie.original_language.toUpperCase()}</dd>
              </>
            )}
            {movie.release_date && (
              <>
                <dt>Lançamento</dt>
                <dd>{formatDate(movie.release_date)}</dd>
              </>
            )}
            {movie.runtime && (
              <>
                <dt>Duração</dt>
                <dd>{movie.runtime} min</dd>
              </>
            )}
          </dl>
        )}
      </div>
    </div>
  )
}

function YourEntry({ entry }: { entry: DiaryEntry }) {
  return (
    <section className="your-entry">
      <h2 className="section-heading">
        <span>Seu registro</span>
      </h2>
      <p className="your-entry-meta">
        {watchedText(entry.watched_at)}
        {entry.rating ? <span className="rating">{starsText(entry.rating)}</span> : null}
        {entry.liked && <HeartIcon size={14} className="like-icon" />}
      </p>
      {entry.review ? (
        <div className="review-text">{entry.review}</div>
      ) : (
        <p className="muted">Sem resenha.</p>
      )}
    </section>
  )
}

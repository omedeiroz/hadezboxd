import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { api, imageUrl } from '../api'
import { useAuth } from '../auth'
import { ChevronIcon } from '../components/icons'
import { PosterCard } from '../components/Poster'
import { ErrorBox, Loading } from '../components/Status'
import { useAsync, useDocumentTitle } from '../hooks'
import type { MovieSummary } from '../types'

export function HomePage() {
  useDocumentTitle(null)
  const { user } = useAuth()
  const diary = useAsync(() => (user ? api.diary() : Promise.resolve([])), [user?.id])
  const recent = (diary.data ?? []).slice(0, 6)

  return (
    <>
      {!user && <Hero />}
      <div className="container home">
        {user && (
          <h1 className="home-welcome">
            Bem-vindo de volta, <strong>{user.display_name || user.username}</strong>.{' '}
            <span>Aqui está o que anda sendo assistido…</span>
          </h1>
        )}

        <FindFilm />
        <PopularCarousel />

        {recent.length > 0 && (
          <section className="section">
            <h2 className="section-heading">
              <span>Seu diário recente</span>
              <Link to="/diario">Mais</Link>
            </h2>
            <div className="poster-grid poster-grid--6">
              {recent.map((entry) => (
                <PosterCard
                  key={entry.id}
                  tmdbId={entry.tmdb_id}
                  title={entry.title}
                  year={entry.year}
                  posterPath={entry.poster_path}
                  rating={entry.rating}
                  liked={entry.liked}
                />
              ))}
            </div>
          </section>
        )}
      </div>
    </>
  )
}

/** "Encontrar um filme" no canto direito, como na página de filmes do Letterboxd. */
function FindFilm() {
  const navigate = useNavigate()
  const [query, setQuery] = useState('')

  function submit(event: FormEvent) {
    event.preventDefault()
    const term = query.trim()
    if (term) navigate(`/busca?q=${encodeURIComponent(term)}`)
  }

  return (
    <div className="films-toolbar">
      <form className="find-film" role="search" onSubmit={submit}>
        <label htmlFor="find-film">Encontrar um filme</label>
        <input id="find-film" type="search" value={query} onChange={(e) => setQuery(e.target.value)} />
      </form>
    </div>
  )
}

const CAROUSEL_SIZE = 4

function PopularCarousel() {
  const popular = useAsync(() => api.popular(1), [])
  const [start, setStart] = useState(0)
  const movies = popular.data?.results ?? []
  const lastStart = Math.max(0, movies.length - CAROUSEL_SIZE)

  return (
    <section className="section popular-carousel">
      <h2 className="section-heading">
        <span>Populares esta semana</span>
        <Link to="/populares">Mais</Link>
      </h2>

      {popular.loading ? (
        <Loading />
      ) : popular.error ? (
        <ErrorBox error={popular.error} onRetry={popular.reload} />
      ) : (
        <div className="carousel">
          <button
            type="button"
            className="carousel-arrow carousel-arrow--prev"
            onClick={() => setStart((s) => Math.max(0, s - CAROUSEL_SIZE))}
            disabled={start === 0}
            aria-label="Filmes anteriores"
          >
            <ChevronIcon size={26} />
          </button>
          <div className="carousel-track">
            {movies.slice(start, start + CAROUSEL_SIZE).map((movie) => (
              <PosterCard
                key={movie.id}
                tmdbId={movie.id}
                title={movie.title}
                year={movie.year}
                posterPath={movie.poster_path}
                size="lg"
              />
            ))}
          </div>
          <button
            type="button"
            className="carousel-arrow carousel-arrow--next"
            onClick={() => setStart((s) => Math.min(lastStart, s + CAROUSEL_SIZE))}
            disabled={start >= lastStart}
            aria-label="Próximos filmes"
          >
            <ChevronIcon size={26} />
          </button>
        </div>
      )}
    </section>
  )
}

/** "Mais" dos populares: a grade completa, com carregar mais. */
export function PopularPage() {
  useDocumentTitle('Populares')
  return (
    <div className="container">
      <PopularSection />
    </div>
  )
}

/** Destaque para quem ainda não entrou: backdrop grande e convite para criar conta. */
function Hero() {
  const popular = useAsync(() => api.popular(1), [])
  const film = popular.data?.results.find((m) => m.backdrop_path)
  const backdrop = imageUrl(film?.backdrop_path, 'original')

  return (
    <section className="hero">
      <div className="backdrop hero-backdrop" aria-hidden="true">
        {backdrop && <div className="backdrop-image" style={{ backgroundImage: `url(${backdrop})` }} />}
      </div>
      <div className="container hero-content">
        <h1 className="hero-title">
          Registre os filmes que você viu.
          <br />
          Avalie e escreva o que achou.
          <br />
          Guarde tudo no seu diário.
        </h1>
        <Link to="/criar-conta" className="button button--green button--large">
          Comece agora — é grátis!
        </Link>
        <p className="hero-tagline">Registre • Descubra • Assista</p>
        {film && (
          <p className="hero-credit">
            {film.title}
            {film.year ? ` (${film.year})` : ''}
          </p>
        )}
      </div>
    </section>
  )
}

function PopularSection() {
  const [movies, setMovies] = useState<MovieSummary[]>([])
  const [page, setPage] = useState(1)
  const [totalPages, setTotalPages] = useState(1)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<unknown>(null)
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    let alive = true
    setLoading(true)
    setError(null)
    api
      .popular(page)
      .then(
        (result) => {
          if (!alive) return
          setTotalPages(result.total_pages)
          setMovies((previous) => {
            const base = page === 1 ? [] : previous
            const seen = new Set(base.map((m) => m.id))
            return [...base, ...result.results.filter((m) => !seen.has(m.id))]
          })
        },
        (err) => alive && setError(err),
      )
      .finally(() => alive && setLoading(false))
    return () => {
      alive = false
    }
  }, [page, attempt])

  return (
    <section className="section">
      <h2 className="section-heading">
        <span>Populares esta semana</span>
      </h2>

      {movies.length > 0 && (
        <div className="poster-grid poster-grid--5">
          {movies.map((movie) => (
            <PosterCard
              key={movie.id}
              tmdbId={movie.id}
              title={movie.title}
              year={movie.year}
              posterPath={movie.poster_path}
            />
          ))}
        </div>
      )}

      {loading && <Loading />}
      {error ? <ErrorBox error={error} onRetry={() => setAttempt((n) => n + 1)} /> : null}

      {!loading && !error && page < totalPages && (
        <div className="load-more">
          <button type="button" className="button" onClick={() => setPage((p) => p + 1)}>
            Carregar mais
          </button>
        </div>
      )}
    </section>
  )
}

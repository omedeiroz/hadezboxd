import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { api, imageUrl } from '../api'
import { useAuth } from '../auth'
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
            Bem-vindo de volta, <strong>{user.username}</strong>.{' '}
            <span>Aqui está o que anda sendo assistido…</span>
          </h1>
        )}

        {recent.length > 0 && (
        <section className="section">
          <h2 className="section-heading">
            <span>Seu diário recente</span>
            <Link to="/diario">Ver tudo</Link>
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

        <PopularSection />
      </div>
    </>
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

import { useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { api, imageUrl } from '../api'
import { Poster } from '../components/Poster'
import { Empty, ErrorBox, Loading } from '../components/Status'
import { useAsync, useDocumentTitle } from '../hooks'

export function SearchPage() {
  const [params, setParams] = useSearchParams()
  const query = (params.get('q') ?? '').trim()
  const page = Math.max(1, Number(params.get('pagina')) || 1)
  const result = useAsync(() => (query ? api.search(query, page) : Promise.resolve(null)), [query, page])
  // Diretores só na primeira página; se a busca deles falhar, os filmes aparecem mesmo assim.
  const directors = useAsync(
    () => (query && page === 1 ? api.searchDirectors(query).catch(() => []) : Promise.resolve([])),
    [query, page],
  )
  useDocumentTitle(query ? `Busca: ${query}` : 'Busca')

  function goTo(nextPage: number) {
    setParams({ q: query, pagina: String(nextPage) })
    window.scrollTo(0, 0)
  }

  if (!query) {
    return (
      <div className="container narrow">
        <SearchForm />
      </div>
    )
  }

  const data = result.data
  return (
    <div className="container narrow search-page">
      <h1 className="section-heading search-heading">
        {data
          ? data.total_results > 0
            ? `Encontramos ${data.total_results.toLocaleString('pt-BR')} ${data.total_results === 1 ? 'filme' : 'filmes'} para “${query}”`
            : `Nenhum filme encontrado para “${query}”`
          : `Buscando “${query}”…`}
      </h1>

      {directors.data && directors.data.length > 0 && (
        <section className="search-directors" aria-label="Diretores">
          <h2 className="section-heading">
            <span>Diretores</span>
          </h2>
          <ul className="results">
            {directors.data.slice(0, 5).map((person) => {
              const photo = imageUrl(person.profile_path, 'w185')
              return (
                <li key={person.id} className="result">
                  <Link to={`/diretor/${person.id}`} className="result-poster" tabIndex={-1} aria-hidden="true">
                    {photo ? <img className="director-thumb" src={photo} alt="" loading="lazy" /> : <span className="director-thumb" />}
                  </Link>
                  <div className="result-body">
                    <h3 className="result-title">
                      <Link to={`/diretor/${person.id}`}>{person.name}</Link>
                    </h3>
                    {person.known_for.length > 0 && (
                      <p className="result-original">Conhecido por {person.known_for.join(', ')}</p>
                    )}
                  </div>
                </li>
              )
            })}
          </ul>
        </section>
      )}

      {result.loading && <Loading />}
      {result.error ? <ErrorBox error={result.error} onRetry={result.reload} /> : null}

      {data && data.results.length === 0 && !directors.data?.length && (
        <Empty>Tente outro título, o nome original do filme ou o nome de quem dirigiu.</Empty>
      )}

      {data && data.results.length > 0 && !result.loading && (
        <>
          {directors.data && directors.data.length > 0 && (
            <h2 className="section-heading">
              <span>Filmes</span>
            </h2>
          )}
          <ul className="results">
            {data.results.map((movie) => (
              <li key={movie.id} className="result">
                <div className="result-poster">
                  <Poster tmdbId={movie.id} title={movie.title} year={movie.year} posterPath={movie.poster_path} size="sm" />
                </div>
                <div className="result-body">
                  <h2 className="result-title">
                    <Link to={`/filme/${movie.id}`}>{movie.title}</Link>
                    {movie.year && <span className="result-year">{movie.year}</span>}
                  </h2>
                  {movie.original_title && movie.original_title !== movie.title && (
                    <p className="result-original">Título original: {movie.original_title}</p>
                  )}
                  {movie.overview && <p className="result-overview">{movie.overview}</p>}
                </div>
              </li>
            ))}
          </ul>

          {data.total_pages > 1 && (
            <nav className="pagination" aria-label="Páginas">
              <button type="button" className="button" disabled={page <= 1} onClick={() => goTo(page - 1)}>
                Anterior
              </button>
              <span className="pagination-info">
                Página {page} de {data.total_pages}
              </span>
              <button
                type="button"
                className="button"
                disabled={page >= data.total_pages}
                onClick={() => goTo(page + 1)}
              >
                Próxima
              </button>
            </nav>
          )}
        </>
      )}
    </div>
  )
}

function SearchForm() {
  const [, setParams] = useSearchParams()
  const [value, setValue] = useState('')

  function submit(event: FormEvent) {
    event.preventDefault()
    if (value.trim()) setParams({ q: value.trim() })
  }

  return (
    <form className="search-form" role="search" onSubmit={submit}>
      <h1 className="section-heading">Buscar filmes e diretores</h1>
      <div className="search-form-row">
        <input
          type="search"
          className="field"
          placeholder="Título do filme ou nome do diretor"
          aria-label="Título do filme ou nome do diretor"
          value={value}
          onChange={(e) => setValue(e.target.value)}
          autoFocus
        />
        <button type="submit" className="button button--green">
          Buscar
        </button>
      </div>
    </form>
  )
}

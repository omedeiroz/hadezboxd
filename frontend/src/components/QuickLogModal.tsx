import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router'
import { api, imageUrl } from '../api'
import { errorMessage } from '../format'
import { useDebounced } from '../hooks'
import type { MovieSummary } from '../types'
import { Modal } from './Modal'

interface SearchState {
  results: MovieSummary[]
  loading: boolean
  error: string | null
}

interface FilmSearchModalProps {
  title: string
  onPick: (movie: MovieSummary) => void
  onClose: () => void
}

/** Modal com busca de filme por nome; usado no "+ Registrar" e nos favoritos. */
export function FilmSearchModal({ title, onPick, onClose }: FilmSearchModalProps) {
  const [query, setQuery] = useState('')
  const term = useDebounced(query.trim(), 300)
  const [state, setState] = useState<SearchState>({ results: [], loading: false, error: null })

  useEffect(() => {
    if (!term) {
      setState({ results: [], loading: false, error: null })
      return
    }
    let alive = true
    setState((s) => ({ ...s, loading: true, error: null }))
    api.search(term).then(
      (page) => alive && setState({ results: page.results.slice(0, 8), loading: false, error: null }),
      (error) => alive && setState({ results: [], loading: false, error: errorMessage(error) }),
    )
    return () => {
      alive = false
    }
  }, [term])

  return (
    <Modal onClose={onClose} labelledBy="film-search-title" className="quicklog">
      <h2 id="film-search-title" className="kicker">
        {title}
      </h2>
      <input
        type="search"
        className="field quicklog-input"
        placeholder="Nome do filme"
        aria-label="Nome do filme"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter' && state.results[0]) onPick(state.results[0])
        }}
        data-autofocus
      />

      {state.error && <p className="form-error">{state.error}</p>}
      {state.loading && state.results.length === 0 && <p className="quicklog-hint">Buscando…</p>}
      {!state.loading && term && !state.error && state.results.length === 0 && (
        <p className="quicklog-hint">Nenhum filme encontrado.</p>
      )}

      {state.results.length > 0 && (
        <ul className="quicklog-results">
          {state.results.map((movie) => {
            const thumb = imageUrl(movie.poster_path, 'w92')
            return (
              <li key={movie.id}>
                <button type="button" onClick={() => onPick(movie)}>
                  <span className="quicklog-thumb">{thumb && <img src={thumb} alt="" />}</span>
                  <span className="quicklog-name">{movie.title}</span>
                  {movie.year && <span className="quicklog-year">{movie.year}</span>}
                </button>
              </li>
            )
          })}
        </ul>
      )}
    </Modal>
  )
}

/** O "+ Registrar" do cabeçalho: escolhe o filme e abre o diálogo na página dele. */
export function QuickLogModal({ onClose }: { onClose: () => void }) {
  const navigate = useNavigate()
  return (
    <FilmSearchModal
      title="Adicionar ao seu diário…"
      onClose={onClose}
      onPick={(movie) => {
        onClose()
        navigate(`/filme/${movie.id}?registrar=1`)
      }}
    />
  )
}

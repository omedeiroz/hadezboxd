import { useState, type FormEvent } from 'react'
import { api } from '../api'
import { buildInput } from '../film'
import { errorMessage, today, yearOf } from '../format'
import type { DiaryEntry, FilmInfo } from '../types'
import { LikeButton } from './LikeButton'
import { Modal } from './Modal'
import { Poster } from './Poster'
import { StarInput } from './StarInput'

interface LogModalProps {
  film: FilmInfo
  entry: DiaryEntry | null
  onClose: () => void
  onSaved: (entry: DiaryEntry) => void
  onDeleted?: () => void
}

/** O diálogo "Eu assisti…": data, resenha, nota e curtida. */
export function LogModal({ film, entry, onClose, onSaved, onDeleted }: LogModalProps) {
  const [watchedAt, setWatchedAt] = useState(entry?.watched_at ?? today())
  const [review, setReview] = useState(entry?.review ?? '')
  const [rating, setRating] = useState<number | null>(entry?.rating ?? null)
  const [liked, setLiked] = useState(entry?.liked ?? false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const year = yearOf(film.release_date)

  async function save(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const saved = await api.saveEntry(
        buildInput(film, entry, { watched_at: watchedAt, review, rating, liked }),
      )
      onSaved(saved)
    } catch (err) {
      setError(errorMessage(err))
      setBusy(false)
    }
  }

  async function remove() {
    if (!entry || !window.confirm(`Remover “${film.title}” do seu diário?`)) return
    setBusy(true)
    setError(null)
    try {
      await api.deleteEntry(film.tmdb_id)
      onDeleted?.()
    } catch (err) {
      setError(errorMessage(err))
      setBusy(false)
    }
  }

  return (
    <Modal onClose={onClose} labelledBy="log-title" className="log-modal">
      <form className="log-form" onSubmit={save}>
        <div className="log-poster">
          <Poster tmdbId={film.tmdb_id} title={film.title} year={year} posterPath={film.poster_path} link={false} />
        </div>

        <div className="log-fields">
          <p className="kicker">{entry ? 'Editar registro' : 'Eu assisti…'}</p>
          <h2 id="log-title" className="log-title">
            {film.title} {year && <span className="log-year">{year}</span>}
          </h2>

          <label className="log-date">
            <span>Assisti em</span>
            <input
              type="date"
              className="field"
              max={today()}
              value={watchedAt}
              onChange={(e) => setWatchedAt(e.target.value)}
              aria-describedby="log-date-hint"
            />
            <span id="log-date-hint" className="log-date-hint">
              Deixe em branco se não lembrar.
            </span>
          </label>

          <textarea
            className="field log-review"
            placeholder="Adicione uma resenha…"
            aria-label="Resenha"
            maxLength={20000}
            value={review}
            onChange={(e) => setReview(e.target.value)}
            data-autofocus
          />

          <div className="log-bottom">
            <div className="log-control">
              <span className="field-label">Nota</span>
              <StarInput value={rating} onChange={setRating} disabled={busy} />
            </div>
            <div className="log-control">
              <span className="field-label">Curti</span>
              <LikeButton liked={liked} onChange={setLiked} disabled={busy} size={24} />
            </div>
            <div className="log-actions">
              {entry && (
                <button type="button" className="button button--ghost" onClick={remove} disabled={busy}>
                  Remover
                </button>
              )}
              <button type="submit" className="button button--green" disabled={busy}>
                {busy ? 'Salvando…' : 'Salvar'}
              </button>
            </div>
          </div>

          {error && (
            <p className="form-error" role="alert">
              {error}
            </p>
          )}
        </div>
      </form>
    </Modal>
  )
}

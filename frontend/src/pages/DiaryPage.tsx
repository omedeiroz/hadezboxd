import { useState } from 'react'
import { Link } from 'react-router'
import { api } from '../api'
import { HeartIcon, PencilIcon, ReviewIcon } from '../components/icons'
import { LogModal } from '../components/LogModal'
import { Poster } from '../components/Poster'
import { Empty, ErrorBox, Loading } from '../components/Status'
import { filmFromEntry, sortDiary } from '../film'
import { dayOf, formatDate, monthShort, starsText } from '../format'
import { useAsync, useDocumentTitle } from '../hooks'
import type { DiaryEntry } from '../types'

export function DiaryPage() {
  useDocumentTitle('Diário')
  const diary = useAsync(() => api.diary(), [])
  const [editing, setEditing] = useState<DiaryEntry | null>(null)
  const entries = diary.data ?? []

  const thisYear = String(new Date().getFullYear())
  const minutes = entries.reduce((sum, e) => sum + (e.runtime ?? 0), 0)
  const stats = [
    { value: entries.length, label: entries.length === 1 ? 'Filme' : 'Filmes' },
    { value: entries.filter((e) => e.watched_at.startsWith(thisYear)).length, label: `Em ${thisYear}` },
    { value: entries.filter((e) => e.liked).length, label: 'Curtidos' },
    { value: Math.round(minutes / 60), label: 'Horas' },
  ]

  function replace(saved: DiaryEntry) {
    diary.setData(sortDiary(entries.map((e) => (e.tmdb_id === saved.tmdb_id ? saved : e))))
    setEditing(null)
  }

  function remove(tmdbId: number) {
    diary.setData(entries.filter((e) => e.tmdb_id !== tmdbId))
    setEditing(null)
  }

  return (
    <div className="container diary-page">
      <header className="diary-header">
        <h1 className="page-title">Diário</h1>
        {entries.length > 0 && (
          <dl className="profile-stats">
            {stats.map((stat) => (
              <div key={stat.label} className="profile-stat">
                <dd>{stat.value.toLocaleString('pt-BR')}</dd>
                <dt>{stat.label}</dt>
              </div>
            ))}
          </dl>
        )}
      </header>

      {diary.loading && <Loading />}
      {diary.error ? <ErrorBox error={diary.error} onRetry={diary.reload} /> : null}

      {!diary.loading && !diary.error && entries.length === 0 && (
        <Empty>
          <p className="empty-title">Seu diário ainda está vazio.</p>
          <p>
            Abra um filme e clique em <strong>Resenhar ou registrar…</strong>, ou use <strong>+ Registrar</strong> no
            topo da página.
          </p>
        </Empty>
      )}

      {entries.length > 0 && (
        <table className="diary-table">
          <thead>
            <tr>
              <th className="col-month">Mês</th>
              <th className="col-day">Dia</th>
              <th className="col-film">Filme</th>
              <th className="col-released">Lançamento</th>
              <th className="col-rating">Nota</th>
              <th className="col-like">Curti</th>
              <th className="col-review">Resenha</th>
              <th className="col-edit">
                <span className="sr-only">Editar</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {entries.map((entry, index) => {
              const month = entry.watched_at.slice(0, 7)
              const newMonth = index === 0 || entries[index - 1].watched_at.slice(0, 7) !== month
              return (
                <tr key={entry.id} className={newMonth ? 'is-new-month' : undefined}>
                  <td className="col-month">
                    {newMonth && (
                      <span className="calendar">
                        <span className="calendar-month">{monthShort(entry.watched_at)}</span>
                        <span className="calendar-year">{entry.watched_at.slice(0, 4)}</span>
                      </span>
                    )}
                  </td>
                  <td className="col-day" title={formatDate(entry.watched_at)}>
                    {dayOf(entry.watched_at)}
                  </td>
                  <td className="col-film">
                    <div className="diary-film">
                      <Poster
                        tmdbId={entry.tmdb_id}
                        title={entry.title}
                        year={entry.year}
                        posterPath={entry.poster_path}
                        size="sm"
                      />
                      <Link to={`/filme/${entry.tmdb_id}`} className="diary-film-title">
                        {entry.title}
                      </Link>
                    </div>
                  </td>
                  <td className="col-released">{entry.year ?? '—'}</td>
                  <td className="col-rating">
                    {entry.rating ? (
                      <span className="rating" title={`${entry.rating.toLocaleString('pt-BR')} de 5`}>
                        {starsText(entry.rating)}
                      </span>
                    ) : null}
                  </td>
                  <td className="col-like">
                    {entry.liked && <HeartIcon size={16} className="like-icon" />}
                    {entry.liked && <span className="sr-only">Curtido</span>}
                  </td>
                  <td className="col-review">
                    {entry.review && (
                      <Link to={`/filme/${entry.tmdb_id}`} className="icon-link" title={entry.review.slice(0, 200)}>
                        <ReviewIcon size={16} />
                        <span className="sr-only">Ver resenha</span>
                      </Link>
                    )}
                  </td>
                  <td className="col-edit">
                    <button
                      type="button"
                      className="icon-button"
                      onClick={() => setEditing(entry)}
                      aria-label={`Editar registro de ${entry.title}`}
                      title="Editar"
                    >
                      <PencilIcon size={16} />
                    </button>
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
      )}

      {editing && (
        <LogModal
          film={filmFromEntry(editing)}
          entry={editing}
          onClose={() => setEditing(null)}
          onSaved={replace}
          onDeleted={() => remove(editing.tmdb_id)}
        />
      )}
    </div>
  )
}

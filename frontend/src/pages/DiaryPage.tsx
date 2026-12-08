import { useMemo, useState } from 'react'
import { Link } from 'react-router'
import { api } from '../api'
import { DiaryControls } from '../components/DiaryControls'
import { applyQuery } from '../diaryView'
import { useDiaryQuery } from '../useDiaryQuery'
import { PencilIcon, ReviewIcon } from '../components/icons'
import { LikeButton } from '../components/LikeButton'
import { LogModal } from '../components/LogModal'
import { Poster } from '../components/Poster'
import { ProfileHeader } from '../components/ProfileHeader'
import { Empty, ErrorBox, Loading } from '../components/Status'
import { filmFromEntry, sortDiary } from '../film'
import { dayOf, formatDate, monthShort, starsText } from '../format'
import { useAsync, useDocumentTitle } from '../hooks'
import type { DiaryEntry } from '../types'
import { useLikeToggle } from '../useLikeToggle'

export function DiaryPage() {
  useDocumentTitle('Diário')
  const diary = useAsync(() => api.diary(), [])
  const [editing, setEditing] = useState<DiaryEntry | null>(null)
  const likes = useLikeToggle(diary.setData)
  const profile = useAsync(() => api.profile(), [])
  const [query, setQuery, clearQuery] = useDiaryQuery()
  const entries = useMemo(() => diary.data ?? [], [diary.data])
  const favoriteIds = useMemo(() => new Set(profile.data?.favorites.map((f) => f.tmdb_id)), [profile.data])
  const visible = useMemo(() => applyQuery(entries, query, favoriteIds), [entries, query, favoriteIds])
  const groupByMonth = query.sort.startsWith('watched')

  function replace(saved: DiaryEntry) {
    diary.setData(sortDiary(entries.map((e) => (e.tmdb_id === saved.tmdb_id ? saved : e))))
    setEditing(null)
  }

  function remove(tmdbId: number) {
    diary.setData(entries.filter((e) => e.tmdb_id !== tmdbId))
    setEditing(null)
  }

  return (
    <div className="container profile-page diary-page">
      <ProfileHeader entries={entries} />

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

      {likes.error && (
        <p className="form-error" role="alert">
          {likes.error}
        </p>
      )}

      {entries.length > 0 && (
        <DiaryControls
          entries={entries}
          visible={visible}
          query={query}
          onChange={setQuery}
          onClear={clearQuery}
          hasFavorites={favoriteIds.size > 0}
        />
      )}

      {entries.length > 0 && visible.length === 0 && (
        <Empty>
          <p className="empty-title">Nenhum filme com esses filtros.</p>
          <button type="button" className="button" onClick={clearQuery}>
            Limpar filtros
          </button>
        </Empty>
      )}

      {visible.length > 0 && (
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
            {visible.map((entry, index) => {
              // Agrupa por mês só quando a lista está em ordem de data; nas outras ordens cada linha mostra a sua.
              const month = entry.watched_at.slice(0, 7)
              const newMonth = !groupByMonth || index === 0 || visible[index - 1].watched_at.slice(0, 7) !== month
              return (
                <tr key={entry.id} className={newMonth ? 'is-new-month' : undefined}>
                  <td className="col-month">
                    {newMonth &&
                      (entry.watched_at ? (
                        <span className="calendar">
                          <span className="calendar-month">{monthShort(entry.watched_at)}</span>
                          <span className="calendar-year">{entry.watched_at.slice(0, 4)}</span>
                        </span>
                      ) : (
                        <span className="calendar calendar--undated" title="Assistidos sem data registrada">
                          Sem data
                        </span>
                      ))}
                  </td>
                  <td className="col-day" title={entry.watched_at ? formatDate(entry.watched_at) : undefined}>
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
                    <LikeButton
                      liked={entry.liked}
                      onChange={(liked) => likes.toggle(entry, liked)}
                      disabled={likes.isPending(entry.tmdb_id)}
                      size={18}
                      label={`Curtir ${entry.title}`}
                      className="diary-like"
                    />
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

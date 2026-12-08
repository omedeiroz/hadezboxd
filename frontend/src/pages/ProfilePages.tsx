import { useMemo } from 'react'
import { Link } from 'react-router'
import { api } from '../api'
import { useAuth } from '../auth'
import { DiaryControls } from '../components/DiaryControls'
import { applyQuery, ratingStats } from '../diaryView'
import { useDiaryQuery } from '../useDiaryQuery'
import { HeartIcon } from '../components/icons'
import { Poster, PosterCard } from '../components/Poster'
import { ProfileHeader } from '../components/ProfileHeader'
import { Empty, ErrorBox, Loading } from '../components/Status'
import { dayOf, monthShort, starsText, watchedText } from '../format'
import { useAsync, useDocumentTitle } from '../hooks'
import type { DiaryEntry } from '../types'
import { useLikeToggle } from '../useLikeToggle'
import { FAVORITE_SLOTS } from '../film'

const FAVORITE_POSITIONS = Array.from({ length: FAVORITE_SLOTS }, (_, i) => i + 1)

function useMyDiary() {
  const { user } = useAuth()
  return useAsync(() => api.diary(), [user?.id])
}

function ProfileShell({
  diary,
  children,
}: {
  diary: ReturnType<typeof useMyDiary>
  children: (entries: DiaryEntry[]) => React.ReactNode
}) {
  const entries = diary.data ?? []
  return (
    <div className="container profile-page">
      <ProfileHeader entries={entries} />
      {diary.loading ? (
        <Loading />
      ) : diary.error ? (
        <ErrorBox error={diary.error} onRetry={diary.reload} />
      ) : (
        children(entries)
      )}
    </div>
  )
}

/** A página principal do perfil: favoritos, atividade recente, diário e avaliações. */
export function ProfilePage() {
  const { user } = useAuth()
  useDocumentTitle(user ? user.display_name || user.username : 'Perfil')
  const diary = useMyDiary()
  const profile = useAsync(() => api.profile(), [user?.id])
  const entries = diary.data ?? []
  const favorites = profile.data?.favorites ?? []

  return (
    <div className="container profile-page">
      <ProfileHeader entries={entries} large />

      {diary.loading || profile.loading ? (
        <Loading />
      ) : diary.error || profile.error ? (
        <ErrorBox
          error={diary.error ?? profile.error}
          onRetry={() => {
            diary.reload()
            profile.reload()
          }}
        />
      ) : (
        <div className="profile-columns">
          <div className="profile-main">
            <section className="profile-section">
              <h2 className="section-heading">
                <span>Filmes favoritos</span>
              </h2>
              <div className="favorite-grid">
                {FAVORITE_POSITIONS.map((position) => {
                  const fav = favorites.find((f) => f.position === position)
                  return fav ? (
                    <Poster
                      key={position}
                      tmdbId={fav.tmdb_id}
                      title={fav.title}
                      year={fav.year}
                      posterPath={fav.poster_path}
                      size="lg"
                    />
                  ) : (
                    <Link
                      key={position}
                      to="/configuracoes"
                      className="poster poster-slot"
                      aria-label="Escolher filme favorito"
                      title="Escolher filme favorito"
                    />
                  )
                })}
              </div>
              {favorites.length === 0 && (
                <p className="profile-hint">
                  Escolha seus {FAVORITE_SLOTS} filmes favoritos em <Link to="/configuracoes">Editar perfil</Link>.
                </p>
              )}
            </section>

            <section className="profile-section">
              <h2 className="section-heading">
                <span>Atividade recente</span>
                <Link to="/diario">Tudo</Link>
              </h2>
              {entries.length === 0 ? (
                <p className="profile-hint">Nenhum filme registrado ainda.</p>
              ) : (
                <div className="favorite-grid">
                  {entries.slice(0, FAVORITE_SLOTS).map((entry) => (
                    <PosterCard
                      key={entry.id}
                      tmdbId={entry.tmdb_id}
                      title={entry.title}
                      year={entry.year}
                      posterPath={entry.poster_path}
                      rating={entry.rating}
                      liked={entry.liked}
                      size="lg"
                    />
                  ))}
                </div>
              )}
            </section>
          </div>

          <aside className="profile-sidebar">
            <DiarySummary entries={entries} />
            <RatingsChart entries={entries} />
          </aside>
        </div>
      )}
    </div>
  )
}

/** Lateral "Diário": últimos registros agrupados por mês. */
function DiarySummary({ entries }: { entries: DiaryEntry[] }) {
  const recent = entries.slice(0, 8)
  const groups: { month: string; items: DiaryEntry[] }[] = []
  for (const entry of recent) {
    const month = entry.watched_at.slice(0, 7)
    const last = groups[groups.length - 1]
    if (last && last.month === month) last.items.push(entry)
    else groups.push({ month, items: [entry] })
  }

  return (
    <section className="profile-section">
      <h2 className="section-heading">
        <Link to="/diario">Diário</Link>
        <span className="section-count">{entries.length.toLocaleString('pt-BR')}</span>
      </h2>
      {groups.length === 0 ? (
        <p className="profile-hint">Vazio por enquanto.</p>
      ) : (
        <ul className="diary-summary">
          {groups.map((group) => (
            <li key={group.month} className="diary-summary-month">
              <span className="mini-calendar" title={group.month || 'Sem data'}>
                {monthShort(group.items[0].watched_at) || 's/d'}
              </span>
              <ul>
                {group.items.map((entry) => (
                  <li key={entry.id}>
                    <span className="diary-summary-day">{dayOf(entry.watched_at) ?? '–'}</span>
                    <Link to={`/filme/${entry.tmdb_id}`}>{entry.title}</Link>
                  </li>
                ))}
              </ul>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

/** Lateral "Avaliações": quantos filmes em cada nota, de ½ a 5 estrelas. */
function RatingsChart({ entries }: { entries: DiaryEntry[] }) {
  const rated = entries.filter((e) => e.rating)
  const buckets = Array.from({ length: 10 }, (_, i) => {
    const value = (i + 1) / 2
    return { value, count: rated.filter((e) => e.rating === value).length }
  })
  const max = Math.max(1, ...buckets.map((b) => b.count))
  const { average } = ratingStats(entries)
  const unrated = entries.length - rated.length

  return (
    <section className="profile-section">
      <h2 className="section-heading">
        <span>Avaliações</span>
        <span className="section-count">{rated.length.toLocaleString('pt-BR')}</span>
      </h2>
      {average !== null && (
        <p className="ratings-average">
          Média <strong>{average.toLocaleString('pt-BR', { maximumFractionDigits: 2 })} ★</strong>
          {unrated > 0 && <span> · {countLabel(unrated, 'filme sem nota fica', 'filmes sem nota ficam')} de fora</span>}
        </p>
      )}
      <div className="ratings-chart">
        <span className="rating ratings-chart-end" aria-hidden="true">
          ★
        </span>
        <ol className="ratings-bars" aria-label="Distribuição das suas notas">
          {buckets.map((b) => (
            <li
              key={b.value}
              title={`${b.count} ${b.count === 1 ? 'filme' : 'filmes'} com ${starsText(b.value)}`}
            >
              <span className="ratings-bar" style={{ height: `${Math.max(2, (b.count / max) * 100)}%` }} />
              <span className="sr-only">
                {starsText(b.value)}: {b.count}
              </span>
            </li>
          ))}
        </ol>
        <span className="rating ratings-chart-end" aria-hidden="true">
          ★★★★★
        </span>
      </div>
    </section>
  )
}

function countLabel(n: number, one: string, many: string) {
  return `${n.toLocaleString('pt-BR')} ${n === 1 ? one : many}`
}

function FilmGrid({ entries, likes }: { entries: DiaryEntry[]; likes: ReturnType<typeof useLikeToggle> }) {
  return (
    <>
      {likes.error && (
        <p className="form-error" role="alert">
          {likes.error}
        </p>
      )}
      <div className="poster-grid poster-grid--8">
        {entries.map((entry) => (
          <PosterCard
            key={entry.id}
            tmdbId={entry.tmdb_id}
            title={entry.title}
            year={entry.year}
            posterPath={entry.poster_path}
            rating={entry.rating}
            liked={entry.liked}
            onLikeChange={(liked) => likes.toggle(entry, liked)}
            likeBusy={likes.isPending(entry.tmdb_id)}
          />
        ))}
      </div>
    </>
  )
}

export function WatchedFilmsPage() {
  useDocumentTitle('Seus filmes')
  const { user } = useAuth()
  const diary = useMyDiary()
  const likes = useLikeToggle(diary.setData)
  const profile = useAsync(() => api.profile(), [user?.id])
  const [query, setQuery, clearQuery] = useDiaryQuery()
  const favoriteIds = useMemo(() => new Set(profile.data?.favorites.map((f) => f.tmdb_id)), [profile.data])

  return (
    <ProfileShell diary={diary}>
      {(entries) => {
        const visible = applyQuery(entries, query, favoriteIds)
        return (
          <>
            <h2 className="section-heading">
              <span>Assistidos</span>
              <span className="section-count">{countLabel(entries.length, 'filme', 'filmes')}</span>
            </h2>
            {entries.length === 0 ? (
              <Empty>
                <p className="empty-title">Você ainda não registrou nenhum filme.</p>
              </Empty>
            ) : (
              <>
                <DiaryControls
                  entries={entries}
                  visible={visible}
                  query={query}
                  onChange={setQuery}
                  onClear={clearQuery}
                  hasFavorites={favoriteIds.size > 0}
                />
                {visible.length === 0 ? (
                  <Empty>
                    <p className="empty-title">Nenhum filme com esses filtros.</p>
                    <button type="button" className="button" onClick={clearQuery}>
                      Limpar filtros
                    </button>
                  </Empty>
                ) : (
                  <FilmGrid entries={visible} likes={likes} />
                )}
              </>
            )}
          </>
        )
      }}
    </ProfileShell>
  )
}

export function LikesPage() {
  useDocumentTitle('Curtidos')
  const diary = useMyDiary()
  const likes = useLikeToggle(diary.setData)
  return (
    <ProfileShell diary={diary}>
      {(entries) => {
        // Quem acabou de ser descurtido continua na tela até sair da página, para dar para desfazer.
        const liked = entries.filter((e) => e.liked || likes.wasUnliked(e.tmdb_id))
        return (
          <>
            <h2 className="section-heading">
              <span>Filmes curtidos</span>
              <span className="section-count">{countLabel(liked.length, 'filme', 'filmes')}</span>
            </h2>
            {liked.length === 0 ? (
              <Empty>
                <p className="empty-title">Nenhum filme curtido ainda.</p>
                <p>Toque no coração de um filme para ele aparecer aqui.</p>
              </Empty>
            ) : (
              <FilmGrid entries={liked} likes={likes} />
            )}
          </>
        )
      }}
    </ProfileShell>
  )
}

export function ReviewsPage() {
  useDocumentTitle('Resenhas')
  const diary = useMyDiary()
  return (
    <ProfileShell diary={diary}>
      {(entries) => {
        const reviewed = entries.filter((e) => e.review)
        return (
          <>
            <h2 className="section-heading">
              <span>Resenhas</span>
              <span className="section-count">{countLabel(reviewed.length, 'resenha', 'resenhas')}</span>
            </h2>
            {reviewed.length === 0 ? (
              <Empty>
                <p className="empty-title">Você ainda não escreveu nenhuma resenha.</p>
              </Empty>
            ) : (
              <div className="review-list">
                {reviewed.map((entry) => (
                  <article key={entry.id} className="review-item">
                    <div className="review-item-poster">
                      <Poster
                        tmdbId={entry.tmdb_id}
                        title={entry.title}
                        year={entry.year}
                        posterPath={entry.poster_path}
                        size="sm"
                      />
                    </div>
                    <div className="review-item-body">
                      <h3 className="review-item-title">
                        <Link to={`/filme/${entry.tmdb_id}`}>{entry.title}</Link>
                        {entry.year && <span className="result-year">{entry.year}</span>}
                      </h3>
                      <p className="review-item-meta">
                        {entry.rating ? <span className="rating">{starsText(entry.rating)}</span> : null}
                        {entry.liked && <HeartIcon size={12} className="like-icon" />}
                        <span>{watchedText(entry.watched_at)}</span>
                      </p>
                      <div className="review-text">{entry.review}</div>
                    </div>
                  </article>
                ))}
              </div>
            )}
          </>
        )
      }}
    </ProfileShell>
  )
}

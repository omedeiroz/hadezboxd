import type { DiaryEntry } from './types'

/** Filtros e ordenação das listas pessoais (Diário e Filmes). Tudo é calculado no navegador. */
export interface DiaryQuery {
  /** Pesquisa por título, título original ou direção. */
  q: string
  /** '' = qualquer nota; 'none' = sem nota; '0.5'…'5' = nota exata. */
  rating: string
  genre: string
  /** '' = qualquer; '1990s' = década; '1994' = ano de lançamento. */
  year: string
  /** '' = todos; 'liked' = curtidos; 'favorites' = favoritos do perfil; 'reviewed' = com resenha. */
  show: string
  sort: SortKey
}

export type SortKey = 'watched-desc' | 'watched-asc' | 'title' | 'rating-desc' | 'rating-asc'

export const SORTS: { value: SortKey; label: string }[] = [
  { value: 'watched-desc', label: 'Data assistida (mais recentes)' },
  { value: 'watched-asc', label: 'Data assistida (mais antigas)' },
  { value: 'title', label: 'Título (A–Z)' },
  { value: 'rating-desc', label: 'Nota (maior primeiro)' },
  { value: 'rating-asc', label: 'Nota (menor primeiro)' },
]

export const DEFAULT_QUERY: DiaryQuery = { q: '', rating: '', genre: '', year: '', show: '', sort: 'watched-desc' }

export const RATING_VALUES = [5, 4.5, 4, 3.5, 3, 2.5, 2, 1.5, 1, 0.5]

export function isSortKey(value: string | null): value is SortKey {
  return SORTS.some((s) => s.value === value)
}

/** Minúsculas e sem acento: "Câmara" encontra "camara". */
export function normalize(text: string): string {
  return text.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase().trim()
}

function matchesYear(entry: DiaryEntry, year: string): boolean {
  if (!year) return true
  if (!entry.year) return false
  const decade = /^(\d{4})s$/.exec(year)
  if (decade) return Math.floor(entry.year / 10) * 10 === Number(decade[1])
  return entry.year === Number(year)
}

function matchesRating(entry: DiaryEntry, rating: string): boolean {
  if (!rating) return true
  if (rating === 'none') return !entry.rating
  return entry.rating === Number(rating)
}

function matchesShow(entry: DiaryEntry, show: string, favoriteIds: ReadonlySet<number>): boolean {
  switch (show) {
    case 'liked':
      return entry.liked
    case 'favorites':
      return favoriteIds.has(entry.tmdb_id)
    case 'reviewed':
      return Boolean(entry.review)
    default:
      return true
  }
}

const byTitle = (a: DiaryEntry, b: DiaryEntry) =>
  a.title.localeCompare(b.title, 'pt-BR', { sensitivity: 'base', numeric: true })

/** Filmes sem data ficam sempre no fim, em qualquer direção; empates pelo registro mais novo. */
function byWatched(direction: 1 | -1) {
  return (a: DiaryEntry, b: DiaryEntry) => {
    if (!a.watched_at !== !b.watched_at) return a.watched_at ? -1 : 1
    return direction * a.watched_at.localeCompare(b.watched_at) || b.created_at.localeCompare(a.created_at)
  }
}

/** Filmes sem nota ficam sempre no fim; empates em ordem alfabética. */
function byRating(direction: 1 | -1) {
  return (a: DiaryEntry, b: DiaryEntry) => {
    if (!a.rating !== !b.rating) return a.rating ? -1 : 1
    return direction * ((a.rating ?? 0) - (b.rating ?? 0)) || byTitle(a, b)
  }
}

const SORTERS: Record<SortKey, (a: DiaryEntry, b: DiaryEntry) => number> = {
  'watched-desc': byWatched(-1),
  'watched-asc': byWatched(1),
  title: byTitle,
  'rating-desc': byRating(-1),
  'rating-asc': byRating(1),
}

export function applyQuery(
  entries: DiaryEntry[],
  query: DiaryQuery,
  favoriteIds: ReadonlySet<number> = new Set(),
): DiaryEntry[] {
  const q = normalize(query.q)
  return entries
    .filter(
      (e) =>
        (!q || [e.title, e.original_title, e.director].some((text) => normalize(text ?? '').includes(q))) &&
        matchesRating(e, query.rating) &&
        (!query.genre || e.genres.includes(query.genre)) &&
        matchesYear(e, query.year) &&
        matchesShow(e, query.show, favoriteIds),
    )
    .sort(SORTERS[query.sort])
}

/** Média só entre os filmes com nota: quem não deu nota não entra na conta como zero. */
export function ratingStats(entries: DiaryEntry[]): { rated: number; average: number | null } {
  const ratings = entries.map((e) => e.rating).filter((r): r is number => typeof r === 'number' && r > 0)
  if (ratings.length === 0) return { rated: 0, average: null }
  return { rated: ratings.length, average: ratings.reduce((sum, r) => sum + r, 0) / ratings.length }
}

/** Opções de gênero e de ano a partir do que existe nas entradas. */
export function filterOptions(entries: DiaryEntry[]) {
  const genres = [...new Set(entries.flatMap((e) => e.genres))].sort((a, b) => a.localeCompare(b, 'pt-BR'))
  const years = [...new Set(entries.map((e) => e.year).filter((y): y is number => Boolean(y)))].sort((a, b) => b - a)
  const decades = [...new Set(years.map((y) => Math.floor(y / 10) * 10))]
  return { genres, years, decades }
}

export function isFiltered(query: DiaryQuery): boolean {
  return Boolean(query.q || query.rating || query.genre || query.year || query.show)
}

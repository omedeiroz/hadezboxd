import type { DirectedFilm } from './types'

export type DirectorFilter = 'all' | 'missing' | 'watched'

export const DIRECTOR_FILTERS: { value: DirectorFilter; label: string }[] = [
  { value: 'all', label: 'Todos' },
  { value: 'missing', label: 'Só os que faltam' },
  { value: 'watched', label: 'Só os que vi' },
]

export function isDirectorFilter(value: string | null): value is DirectorFilter {
  return DIRECTOR_FILTERS.some((f) => f.value === value)
}

/** Ainda não estreou: sem data, ou com data depois de hoje (AAAA-MM-DD). */
export function isUpcoming(film: DirectedFilm, today: string): boolean {
  return !film.release_date || film.release_date > today
}

/** Filmes visíveis: sem curtas (a não ser que peça) e pelo filtro escolhido. */
export function filterFilmography(films: DirectedFilm[], filter: DirectorFilter, showShorts: boolean): DirectedFilm[] {
  return films.filter(
    (f) =>
      (showShorts || !f.short) &&
      (filter === 'all' || (filter === 'watched' ? f.watched : !f.watched)),
  )
}

export interface DirectorStats {
  /** Filmes já lançados (curtas só contam se estiverem visíveis). */
  total: number
  watched: number
  /** Média das notas dadas, ou null se nenhum visto tem nota. */
  average: number | null
  rated: number
}

/**
 * "Você viu X de Y": Y são os filmes já lançados; o que ainda não estreou não conta, a não ser
 * que já esteja no diário. Um curta visto conta mesmo com os curtas ocultos.
 */
export function directorStats(films: DirectedFilm[], showShorts: boolean, today: string): DirectorStats {
  let total = 0
  let watched = 0
  let sum = 0
  let rated = 0
  for (const f of films) {
    const counts = f.watched || ((showShorts || !f.short) && !isUpcoming(f, today))
    if (!counts) continue
    total++
    if (!f.watched) continue
    watched++
    if (f.rating) {
      sum += f.rating
      rated++
    }
  }
  return { total, watched, rated, average: rated ? Math.round((sum / rated) * 10) / 10 : null }
}


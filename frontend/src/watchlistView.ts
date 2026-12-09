import type { WatchlistItem } from './types'

export type WatchlistSort = 'added' | 'oldest' | 'title' | 'year-desc' | 'year-asc'

export const WATCHLIST_SORTS: { value: WatchlistSort; label: string }[] = [
  { value: 'added', label: 'Adicionados recentemente' },
  { value: 'oldest', label: 'Há mais tempo na lista' },
  { value: 'title', label: 'Título (A–Z)' },
  { value: 'year-desc', label: 'Lançamento (mais novos)' },
  { value: 'year-asc', label: 'Lançamento (mais antigos)' },
]

export function isWatchlistSort(value: string | null): value is WatchlistSort {
  return WATCHLIST_SORTS.some((s) => s.value === value)
}

const byTitle = (a: WatchlistItem, b: WatchlistItem) => a.title.localeCompare(b.title, 'pt-BR', { sensitivity: 'base' })

/** Ordena sem mudar a lista original. Filmes sem ano vão para o fim nas ordens por lançamento. */
export function sortWatchlist(items: WatchlistItem[], sort: WatchlistSort): WatchlistItem[] {
  const list = [...items]
  switch (sort) {
    case 'added':
      return list.sort((a, b) => b.added_at.localeCompare(a.added_at) || byTitle(a, b))
    case 'oldest':
      return list.sort((a, b) => a.added_at.localeCompare(b.added_at) || byTitle(a, b))
    case 'title':
      return list.sort(byTitle)
    case 'year-desc':
    case 'year-asc': {
      const dir = sort === 'year-desc' ? -1 : 1
      return list.sort((a, b) => {
        if (a.year === null || b.year === null) return (a.year === null ? 1 : 0) - (b.year === null ? 1 : 0) || byTitle(a, b)
        return dir * (a.year - b.year) || byTitle(a, b)
      })
    }
  }
}

/** Sorteia um filme da lista, evitando repetir o último sorteado quando há outra opção. */
export function pickFromWatchlist(items: WatchlistItem[], lastId: number | null, random = Math.random): WatchlistItem | null {
  if (items.length === 0) return null
  const pool = items.length > 1 && lastId !== null ? items.filter((i) => i.tmdb_id !== lastId) : items
  return pool[Math.min(pool.length - 1, Math.floor(random() * pool.length))]
}

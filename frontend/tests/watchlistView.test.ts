// Testes da ordenação e do sorteio da lista "Quero assistir". Rode com: npm test.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import type { WatchlistItem } from '../src/types.ts'
import { isWatchlistSort, pickFromWatchlist, sortWatchlist } from '../src/watchlistView.ts'

const item = (tmdb_id: number, title: string, year: number | null, added_at: string): WatchlistItem => ({
  tmdb_id,
  title,
  original_title: '',
  release_date: '',
  year,
  poster_path: '',
  added_at,
})

const list = [
  item(1, 'Ônibus 174', 2002, '2026-12-01T10:00:00Z'),
  item(2, 'amélie', 2001, '2026-12-03T10:00:00Z'),
  item(3, 'Zodíaco', 2007, '2026-12-02T10:00:00Z'),
  item(4, 'Sem Ano', null, '2026-12-04T10:00:00Z'),
]
const ids = (l: WatchlistItem[]) => l.map((i) => i.tmdb_id)

test('ordena por data de entrada, título e lançamento', () => {
  assert.deepEqual(ids(sortWatchlist(list, 'added')), [4, 2, 3, 1])
  assert.deepEqual(ids(sortWatchlist(list, 'oldest')), [1, 3, 2, 4])
  assert.deepEqual(ids(sortWatchlist(list, 'title')), [2, 1, 4, 3], 'ignora maiúsculas e acentos')
  assert.deepEqual(ids(sortWatchlist(list, 'year-desc')), [3, 1, 2, 4], 'sem ano vai para o fim')
  assert.deepEqual(ids(sortWatchlist(list, 'year-asc')), [2, 1, 3, 4], 'sem ano vai para o fim')
  assert.deepEqual(ids(list), [1, 2, 3, 4], 'não altera a lista original')
})

test('só aceita ordens conhecidas vindas da URL', () => {
  assert.ok(isWatchlistSort('title'))
  assert.ok(!isWatchlistSort('qualquer'))
  assert.ok(!isWatchlistSort(null))
})

test('o sorteio não repete o último quando há outra opção', () => {
  assert.equal(pickFromWatchlist([], null), null)
  assert.equal(pickFromWatchlist([list[0]], 1)?.tmdb_id, 1, 'com um só filme, repete')
  for (const r of [0, 0.3, 0.6, 0.999]) {
    assert.notEqual(pickFromWatchlist(list, 2, () => r)?.tmdb_id, 2)
  }
  assert.equal(pickFromWatchlist(list, null, () => 0.999)?.tmdb_id, 4)
  assert.equal(pickFromWatchlist(list, null, () => 0.99999999999)?.tmdb_id, 4, 'nunca passa do fim')
})

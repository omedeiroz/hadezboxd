// Testes do filtro e da contagem da página do diretor. Rode com: npm test.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { directorStats, filterFilmography, isDirectorFilter, isUpcoming } from '../src/directorView.ts'
import type { DirectedFilm } from '../src/types.ts'

const film = (id: number, release_date: string, extra: Partial<DirectedFilm> = {}): DirectedFilm => ({
  id,
  title: `Filme ${id}`,
  original_title: '',
  original_language: 'en',
  release_date,
  year: release_date ? Number(release_date.slice(0, 4)) : null,
  poster_path: '',
  backdrop_path: '',
  overview: '',
  short: false,
  watched: false,
  rating: null,
  liked: false,
  in_watchlist: false,
  ...extra,
})

const TODAY = '2026-12-09'
const films = [
  film(1, ''), // anunciado, sem data
  film(2, '2027-03-01'), // estreia futura
  film(3, '2023-07-19', { watched: true, rating: 4.5 }),
  film(4, '2010-07-16', { watched: true, rating: 3 }),
  film(5, '2000-10-11', { watched: true }), // visto sem nota
  film(6, '1998-04-24'),
  film(7, '1997-01-01', { short: true }),
  film(8, '1996-01-01', { short: true, watched: true, rating: 5 }),
]

test('filtra curtas e por visto / faltando', () => {
  const ids = (list: DirectedFilm[]) => list.map((f) => f.id)
  assert.deepEqual(ids(filterFilmography(films, 'all', false)), [1, 2, 3, 4, 5, 6])
  assert.deepEqual(ids(filterFilmography(films, 'all', true)), [1, 2, 3, 4, 5, 6, 7, 8])
  assert.deepEqual(ids(filterFilmography(films, 'missing', false)), [1, 2, 6])
  assert.deepEqual(ids(filterFilmography(films, 'watched', true)), [3, 4, 5, 8])
})

test('conta só o que já estreou; curta visto sempre conta', () => {
  // Curtas ocultos: 3, 4, 5, 6 lançados + 8 (curta visto) = 5; vistos 3, 4, 5, 8.
  assert.deepEqual(directorStats(films, false, TODAY), { total: 5, watched: 4, rated: 3, average: 4.2 })
  // Com curtas: entra o 7.
  assert.deepEqual(directorStats(films, true, TODAY), { total: 6, watched: 4, rated: 3, average: 4.2 })
  assert.deepEqual(directorStats([film(1, '')], false, TODAY), { total: 0, watched: 0, rated: 0, average: null })
})

test('estreia futura e filtro válido', () => {
  assert.equal(isUpcoming(film(1, ''), TODAY), true)
  assert.equal(isUpcoming(film(1, '2026-12-10'), TODAY), true)
  assert.equal(isUpcoming(film(1, TODAY), TODAY), false)
  assert.equal(isDirectorFilter('missing'), true)
  assert.equal(isDirectorFilter('x'), false)
  assert.equal(isDirectorFilter(null), false)
})

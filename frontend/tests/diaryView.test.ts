// Testes da lógica de filtros, ordenação e média do diário. Rode com: npm test (Node 22.6+ roda TypeScript direto).
import assert from 'node:assert/strict'
import { test } from 'node:test'
import type { DiaryQuery } from '../src/diaryView.ts'
import type { DiaryEntry } from '../src/types.ts'
import { applyQuery, DEFAULT_QUERY, filterOptions, normalize, ratingStats } from '../src/diaryView.ts'

let id = 0
function entry(p: Partial<DiaryEntry>): DiaryEntry {
  id++
  return {
    id, tmdb_id: id, title: `Filme ${id}`, original_title: '', release_date: '', year: null,
    poster_path: '', backdrop_path: '', overview: '', director: '', genres: [], runtime: null,
    rating: null, liked: false, review: '', watched_at: '', created_at: `2026-01-01T00:00:${String(id).padStart(2, '0')}Z`,
    updated_at: '', ...p,
  }
}

const E = [
  entry({ title: 'Harry Potter e a Câmara Secreta', original_title: 'Harry Potter and the Chamber of Secrets', director: 'Chris Columbus', year: 2002, genres: ['Aventura', 'Fantasia'], rating: 5, liked: true, review: 'ótimo' }),
  entry({ title: 'Seven - Os Sete Crimes Capitais', original_title: 'Se7en', director: 'David Fincher', year: 1995, genres: ['Crime', 'Mistério'], rating: 4.5, liked: true, watched_at: '2025-03-10' }),
  entry({ title: 'Os Suspeitos', original_title: 'The Usual Suspects', director: 'Bryan Singer', year: 1995, genres: ['Crime'], rating: null }),
  entry({ title: 'Toy Story', director: 'John Lasseter', year: 1995, genres: ['Animação'], rating: 3, watched_at: '2024-01-02' }),
  entry({ title: 'Ágata', year: 2010, genres: ['Drama'], rating: 0 }),
]
const q = (p: Partial<DiaryQuery>): DiaryQuery => ({ ...DEFAULT_QUERY, ...p })
const titles = (list: { title: string }[]) => list.map((e) => e.title)

test('pesquisa ignora acento e maiúsculas e olha título original e direção', () => {
  assert.deepEqual(titles(applyQuery(E, q({ q: 'camara' }))), ['Harry Potter e a Câmara Secreta'])
  assert.deepEqual(titles(applyQuery(E, q({ q: 'USUAL' }))), ['Os Suspeitos'])
  assert.deepEqual(titles(applyQuery(E, q({ q: 'fincher' }))), ['Seven - Os Sete Crimes Capitais'])
  assert.equal(normalize('  Ágata '), 'agata')
})

test('filtro de nota: exata e "sem nota" (0 conta como sem nota)', () => {
  assert.deepEqual(titles(applyQuery(E, q({ rating: '4.5' }))), ['Seven - Os Sete Crimes Capitais'])
  assert.deepEqual(titles(applyQuery(E, q({ rating: 'none', sort: 'title' }))), ['Ágata', 'Os Suspeitos'])
})

test('filtro de gênero, ano e década', () => {
  assert.equal(applyQuery(E, q({ genre: 'Crime' })).length, 2)
  assert.equal(applyQuery(E, q({ year: '1995' })).length, 3)
  assert.equal(applyQuery(E, q({ year: '1990s' })).length, 3)
  assert.equal(applyQuery(E, q({ year: '2000s' })).length, 1)
  assert.equal(applyQuery(E, q({ year: '1980s' })).length, 0)
})

test('mostrar: curtidos, favoritos do perfil e com resenha', () => {
  assert.equal(applyQuery(E, q({ show: 'liked' })).length, 2)
  assert.deepEqual(titles(applyQuery(E, q({ show: 'favorites' }), new Set([E[2].tmdb_id]))), ['Os Suspeitos'])
  assert.deepEqual(titles(applyQuery(E, q({ show: 'reviewed' }))), ['Harry Potter e a Câmara Secreta'])
})

test('filtros combinam entre si', () => {
  assert.deepEqual(titles(applyQuery(E, q({ genre: 'Crime', rating: '4.5', year: '1995' }))), ['Seven - Os Sete Crimes Capitais'])
})

test('ordenação por título usa regras do português (acento não joga para o fim)', () => {
  assert.deepEqual(titles(applyQuery(E, q({ sort: 'title' }))), [
    'Ágata', 'Harry Potter e a Câmara Secreta', 'Os Suspeitos', 'Seven - Os Sete Crimes Capitais', 'Toy Story',
  ])
})

test('ordenação por nota: sem nota sempre no fim, nas duas direções', () => {
  const desc = applyQuery(E, q({ sort: 'rating-desc' })).map((e) => e.rating || null)
  assert.deepEqual(desc, [5, 4.5, 3, null, null])
  const asc = applyQuery(E, q({ sort: 'rating-asc' })).map((e) => e.rating || null)
  assert.deepEqual(asc, [3, 4.5, 5, null, null])
})

test('ordenação por data: sem data sempre no fim, nas duas direções', () => {
  assert.deepEqual(applyQuery(E, q({ sort: 'watched-desc' })).slice(0, 2).map((e) => e.watched_at), ['2025-03-10', '2024-01-02'])
  assert.deepEqual(applyQuery(E, q({ sort: 'watched-asc' })).slice(0, 2).map((e) => e.watched_at), ['2024-01-02', '2025-03-10'])
  assert.ok(applyQuery(E, q({ sort: 'watched-asc' })).slice(2).every((e) => e.watched_at === ''))
})

test('applyQuery não altera a lista original', () => {
  const before = titles(E)
  applyQuery(E, q({ sort: 'title' }))
  assert.deepEqual(titles(E), before)
})

test('média ignora filmes sem nota (null e 0)', () => {
  const s = ratingStats(E)
  assert.equal(s.rated, 3)
  assert.equal(s.average, (5 + 4.5 + 3) / 3)
  assert.deepEqual(ratingStats([E[2], E[4]]), { rated: 0, average: null })
  assert.deepEqual(ratingStats([]), { rated: 0, average: null })
})

test('opções de filtro saem das entradas', () => {
  const o = filterOptions(E)
  assert.deepEqual(o.genres, ['Animação', 'Aventura', 'Crime', 'Drama', 'Fantasia', 'Mistério'])
  assert.deepEqual(o.years, [2010, 2002, 1995])
  assert.deepEqual(o.decades, [2010, 2000, 1990])
})


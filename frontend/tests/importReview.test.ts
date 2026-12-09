// Testes da leitura do arquivo de importação e da montagem do envio. Rode com: npm test.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import type { ImportCandidate, ImportItem } from '../src/types.ts'
import { buildCommit, conflictingLines, defaultSelection, parseImportFile } from '../src/importReview.ts'

const cand = (tmdb_id: number, extra: Partial<ImportCandidate> = {}): ImportCandidate => ({
  tmdb_id,
  title: `Filme ${tmdb_id}`,
  original_title: '',
  year: 2000,
  poster_path: null,
  overview: '',
  exact_title: true,
  in_diary: false,
  ...extra,
})

const item = (line: number, extra: Partial<ImportItem>): ImportItem =>
  ({ line, title: `Linha ${line}`, year: 2000, status: 'found', message: '', ...extra }) as ImportItem

test('lê o JSON do catálogo e mostra o que ele declara, sem completar nada', () => {
  const text = JSON.stringify({
    claimed_total_watched: 207,
    records_included: 3,
    missing_records: { count: 59, description: 'Filmes de super-herói não listados' },
    movies: [
      { title: 'Interestelar', year: 2014, watched: true },
      { title: '  Toy Story ', year: '1995', watched: true },
      { title: '', year: 2000 },
    ],
  })
  const { rows, info, errors } = parseImportFile(text)
  assert.deepEqual(rows, [
    { title: 'Interestelar', year: 2014, watched: true },
    { title: 'Toy Story', year: 1995, watched: true },
  ])
  assert.equal(info.declaredTotal, 207)
  assert.equal(info.missingCount, 59)
  assert.equal(info.missingDescription, 'Filmes de super-herói não listados')
  assert.equal(errors.length, 1, 'o item sem título vira aviso, não filme')
})

test('avisa quando o arquivo diz ter mais filmes do que a lista traz', () => {
  const { errors } = parseImportFile(JSON.stringify({ records_included: 146, movies: [{ title: 'A', year: 2001 }] }))
  assert.ok(errors.some((e) => e.includes('146')))
})

test('aceita lista JSON e texto com um filme por linha', () => {
  assert.equal(parseImportFile('[{"title":"Matrix","year":1999}]').rows[0].title, 'Matrix')
  const { rows, errors } = parseImportFile('Matrix (1999)\nAmélie;2001\n\nSem Ano')
  assert.deepEqual(rows, [
    { title: 'Matrix', year: 1999 },
    { title: 'Amélie', year: 2001 },
    { title: 'Sem Ano', year: 0 },
  ])
  assert.equal(errors.length, 1)
})

test('JSON quebrado ou sem lista dá erro claro e nenhuma linha', () => {
  assert.equal(parseImportFile('{"movies": [').rows.length, 0)
  assert.equal(parseImportFile('{"movies": [').errors.length, 1)
  assert.equal(parseImportFile('{"filmes": []}').errors.length, 1)
  assert.deepEqual(parseImportFile('   '), { rows: [], info: parseImportFile('').info, errors: [] })
})

test('só os encontrados começam marcados', () => {
  const items = [
    item(1, { match: cand(10) }),
    item(2, { status: 'ambiguous', candidates: [cand(20), cand(21)] }),
    item(3, { status: 'in_diary', match: cand(30) }),
  ]
  assert.deepEqual(defaultSelection(items), { 1: 10 })
})

test('o envio leva nota e curtida da lista, sem repetir filme nem incluir o que já está no diário', () => {
  const items = [
    item(1, { match: cand(10), rating: 4.5, liked: true }),
    item(2, { status: 'ambiguous', candidates: [cand(20), cand(21, { in_diary: true })] }),
    item(3, { status: 'ambiguous', candidates: [cand(10)] }),
    item(4, { status: 'in_diary', match: cand(40) }),
  ]
  const commit = buildCommit(items, { 1: 10, 2: 21, 3: 10, 4: 40 })
  assert.deepEqual(commit, [{ tmdb_id: 10, rating: 4.5, liked: true }])
  assert.deepEqual(buildCommit(items, { 2: 20 }), [{ tmdb_id: 20 }])
  assert.deepEqual(buildCommit(items, { 2: 999 }), [], 'ID fora dos candidatos é ignorado')
})

test('aponta linhas que escolheram o mesmo filme', () => {
  assert.deepEqual(conflictingLines({ 1: 10, 3: 10, 4: 11 }), [[1, 3]])
  assert.deepEqual(conflictingLines({ 1: 10 }), [])
})

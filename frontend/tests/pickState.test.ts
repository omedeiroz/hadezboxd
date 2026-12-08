import assert from 'node:assert/strict'
import { test } from 'node:test'
import { pickQuery } from '../src/api.ts'
import {
  activeAnswerCount,
  cleanAnswers,
  parsePickState,
  PICK_EMPTY,
  pushRecent,
  RECENT_LIMIT,
  shortOverview,
} from '../src/pickState.ts'

const result = {
  movie: { id: 680, title: 'Pulp Fiction', genres: ['Crime'], runtime: 154 },
  summary: 'Escolhemos este filme porque…',
  reasons: ['Nota 8,5 no TMDB.'],
  relaxed: null,
  mode: 'answers',
}

test('respostas vão para a URL; "tanto faz" não', () => {
  const q = new URLSearchParams(pickQuery({ mood: 'terror', time: '', avoid: [35, 10749] }, [5, 6]))
  assert.equal(q.get('mood'), 'terror')
  assert.equal(q.has('time'), false)
  assert.equal(q.get('avoid'), '35,10749')
  assert.equal(q.get('recent'), '5,6')
  assert.equal(q.has('surprise'), false)
})

test('Surpreenda-me ignora as respostas mas mantém os recentes', () => {
  const q = new URLSearchParams(pickQuery('surprise', [9]))
  assert.equal(q.get('surprise'), '1')
  assert.equal(q.get('recent'), '9')
  assert.deepEqual([...q.keys()].sort(), ['recent', 'surprise'])
})

test('sem respostas, a consulta fica vazia', () => {
  assert.equal(pickQuery({}, []), '')
})

test('recentes: o novo vai para o topo, sem repetir, até o limite', () => {
  assert.deepEqual(pushRecent([3, 2, 1], 2), [2, 3, 1])
  const many = Array.from({ length: RECENT_LIMIT }, (_, i) => i + 1)
  const next = pushRecent(many, 999)
  assert.equal(next.length, RECENT_LIMIT)
  assert.equal(next[0], 999)
})

test('respostas guardadas com valores desconhecidos são descartadas', () => {
  assert.deepEqual(cleanAnswers({ mood: 'xyz', time: 'short', avoid: [27, -1, 'a', 27], era: 'classic' }), {
    time: 'short',
    era: 'classic',
    avoid: [27],
  })
  assert.deepEqual(cleanAnswers(null), {})
  assert.equal(activeAnswerCount({ time: 'short', avoid: [27], mood: '' }), 2)
})

test('estado salvo sobrevive ao recarregar', () => {
  const raw = JSON.stringify({ current: result, recent: [680, 1], answers: { mood: 'leve' }, mode: 'surprise' })
  const state = parsePickState(raw)
  assert.equal(state.current?.movie.id, 680)
  assert.deepEqual(state.recent, [680, 1])
  assert.deepEqual(state.answers, { mood: 'leve' })
  assert.equal(state.mode, 'surprise')
})

test('formato antigo (filme direto) e lixo não quebram a página', () => {
  const old = parsePickState(JSON.stringify({ current: { id: 680, title: 'Pulp Fiction' }, recent: [680] }))
  assert.equal(old.current, null)
  assert.deepEqual(old.recent, [680])
  assert.deepEqual(parsePickState('{não é json'), PICK_EMPTY)
  assert.deepEqual(parsePickState(null), PICK_EMPTY)
})

test('sinopse curta corta numa palavra e marca o corte', () => {
  assert.equal(shortOverview('  Curta.  '), 'Curta.')
  const long = 'Uma frase. '.repeat(60)
  const short = shortOverview(long, 100)
  assert.ok(short.length <= 101)
  assert.ok(short.endsWith('…'))
})

import type { PickAnswers, PickResult } from './types'

/** Quantos sorteios recentes lembrar para não repetir logo em seguida. */
export const RECENT_LIMIT = 30
/** Tamanho da sinopse no resultado (o resto fica na página do filme). */
export const OVERVIEW_LIMIT = 320

export type PickMode = 'answers' | 'surprise'

/**
 * Estado do sorteio guardado no navegador (localStorage): o filme sorteado, os últimos IDs e as
 * respostas de hoje. É temporário por definição: nada disso vai para o perfil nem para o diário.
 */
export interface PickState {
  current: PickResult | null
  /** IDs dos últimos sorteios, o mais novo primeiro. */
  recent: number[]
  answers: PickAnswers
  /** Como o último sorteio foi feito, para "Sortear outro" repetir do mesmo jeito. */
  mode: PickMode
}

export const ANSWERS_EMPTY: PickAnswers = {}
export const PICK_EMPTY: PickState = { current: null, recent: [], answers: ANSWERS_EMPTY, mode: 'answers' }

export interface Option {
  value: string
  label: string
}

// O valor '' é "tanto faz": a pergunta fica sem resposta.
export const MOOD_OPTIONS: Option[] = [
  { value: 'suspense', label: 'Suspense e mistério' },
  { value: 'reflexao', label: 'Reflexão e histórias complexas' },
  { value: 'leve', label: 'Diversão e leveza' },
  { value: 'acao', label: 'Ação e aventura' },
  { value: 'drama', label: 'Drama e emoção' },
  { value: 'terror', label: 'Terror e tensão' },
  { value: 'romance', label: 'Romance' },
  { value: 'diferente', label: 'Algo diferente' },
  { value: '', label: 'Tanto faz' },
]

export const TIME_OPTIONS: Option[] = [
  { value: 'short', label: 'Até 90 min' },
  { value: 'medium', label: '90 a 120 min' },
  { value: 'long', label: 'Mais de 120 min' },
  { value: '', label: 'Sem limite' },
]

export const DISCOVER_OPTIONS: Option[] = [
  { value: 'similar', label: 'Parecido com o que eu gosto' },
  { value: 'acclaimed', label: 'Um aclamado' },
  { value: 'obscure', label: 'Uma obra pouco conhecida' },
  { value: 'foreign', label: 'De outro país ou cultura' },
  { value: 'outside', label: 'Fora da minha zona de conforto' },
  { value: '', label: 'Tanto faz' },
]

export const INTENSITY_OPTIONS: Option[] = [
  { value: 'light', label: 'Leve' },
  { value: 'moderate', label: 'Moderado' },
  { value: 'heavy', label: 'Pesado' },
  { value: '', label: 'Tanto faz' },
]

export const ERA_OPTIONS: Option[] = [
  { value: 'modern', label: 'Algo mais moderno' },
  { value: 'classic', label: 'Um clássico' },
  { value: 'any', label: 'Qualquer época' },
  { value: 'surprise', label: 'Me surpreenda' },
  { value: '', label: 'Como no meu perfil' },
]

const VALID: Record<keyof Omit<PickAnswers, 'avoid'>, Set<string>> = {
  mood: new Set(MOOD_OPTIONS.map((o) => o.value)),
  time: new Set(TIME_OPTIONS.map((o) => o.value)),
  discover: new Set(DISCOVER_OPTIONS.map((o) => o.value)),
  intensity: new Set(INTENSITY_OPTIONS.map((o) => o.value)),
  era: new Set(ERA_OPTIONS.map((o) => o.value)),
}

/** Quantas perguntas têm resposta (gêneros evitados contam como uma). */
export function activeAnswerCount(a: PickAnswers): number {
  let n = 0
  for (const key of Object.keys(VALID) as (keyof typeof VALID)[]) if (a[key]) n++
  if (a.avoid?.length) n++
  return n
}

/** Lê respostas guardadas, descartando valores que não existem mais. */
export function cleanAnswers(raw: unknown): PickAnswers {
  if (!raw || typeof raw !== 'object') return ANSWERS_EMPTY
  const data = raw as Record<string, unknown>
  const out: PickAnswers = {}
  for (const key of Object.keys(VALID) as (keyof typeof VALID)[]) {
    const v = data[key]
    if (typeof v === 'string' && v && VALID[key].has(v)) out[key] = v
  }
  if (Array.isArray(data.avoid)) {
    const ids = data.avoid.filter((id): id is number => Number.isInteger(id) && id > 0)
    if (ids.length) out.avoid = [...new Set(ids)]
  }
  return out
}

/** Coloca o sorteado no topo dos recentes, sem repetir e sem passar do limite. */
export function pushRecent(recent: number[], id: number): number[] {
  return [id, ...recent.filter((x) => x !== id)].slice(0, RECENT_LIMIT)
}

export function shortOverview(text: string, limit = OVERVIEW_LIMIT): string {
  const t = text.trim()
  if (t.length <= limit) return t
  const cut = t.slice(0, limit)
  const end = Math.max(cut.lastIndexOf('. '), cut.lastIndexOf(' '))
  return cut.slice(0, end > limit / 2 ? end + (cut[end] === '.' ? 1 : 0) : limit).trimEnd() + '…'
}

/** Aceita só um resultado com o formato atual (versões antigas guardavam o filme direto). */
function cleanResult(raw: unknown): PickResult | null {
  if (!raw || typeof raw !== 'object') return null
  const r = raw as Partial<PickResult>
  if (!r.movie || typeof r.movie.id !== 'number' || typeof r.summary !== 'string') return null
  return {
    movie: { ...r.movie, genres: Array.isArray(r.movie.genres) ? r.movie.genres : [] },
    summary: r.summary,
    reasons: Array.isArray(r.reasons) ? r.reasons.filter((x) => typeof x === 'string') : [],
    relaxed: Array.isArray(r.relaxed) ? r.relaxed : null,
    mode: r.mode === 'surprise' || r.mode === 'profile' ? r.mode : 'answers',
  }
}

export function parsePickState(raw: string | null): PickState {
  if (!raw) return PICK_EMPTY
  try {
    const data = JSON.parse(raw) as Record<string, unknown>
    const recent = Array.isArray(data.recent)
      ? data.recent.filter((id): id is number => Number.isInteger(id) && id > 0).slice(0, RECENT_LIMIT)
      : []
    return {
      current: cleanResult(data.current),
      recent,
      answers: cleanAnswers(data.answers),
      mode: data.mode === 'surprise' ? 'surprise' : 'answers',
    }
  } catch {
    return PICK_EMPTY
  }
}

const storageKey = (userId: number) => `hadezbox:sorteio:${userId}`

/** O sorteio fica no navegador: sobrevive a recarregar a página e não grava nada no diário. */
export function loadPickState(userId: number): PickState {
  try {
    return parsePickState(localStorage.getItem(storageKey(userId)))
  } catch {
    return PICK_EMPTY
  }
}

export function savePickState(userId: number, state: PickState) {
  try {
    localStorage.setItem(storageKey(userId), JSON.stringify(state))
  } catch {
    // Sem armazenamento (modo privado, cota cheia): o sorteio só não sobrevive ao recarregar.
  }
}

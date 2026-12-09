import type { ImportCommitItem, ImportItem, ImportRow, ImportStatus } from './types'

/** O que o próprio arquivo declara sobre si (quando é o JSON de catálogo). Só é exibido, nunca presumido. */
export interface FileInfo {
  declaredTotal: number | null
  declaredIncluded: number | null
  missingCount: number | null
  missingDescription: string
  notes: string[]
}

export interface ParsedFile {
  rows: ImportRow[]
  info: FileInfo
  errors: string[]
}

const EMPTY_INFO: FileInfo = {
  declaredTotal: null,
  declaredIncluded: null,
  missingCount: null,
  missingDescription: '',
  notes: [],
}

const num = (v: unknown): number | null => (typeof v === 'number' && Number.isFinite(v) ? v : null)

function toRow(raw: unknown, index: number, errors: string[]): ImportRow | null {
  if (!raw || typeof raw !== 'object') {
    errors.push(`Item ${index + 1}: não é um filme (esperado título e ano).`)
    return null
  }
  const r = raw as Record<string, unknown>
  const title = typeof r.title === 'string' ? r.title.trim() : ''
  if (!title) {
    errors.push(`Item ${index + 1}: sem título.`)
    return null
  }
  const year = num(r.year) ?? (typeof r.year === 'string' && /^\d{4}$/.test(r.year.trim()) ? Number(r.year) : 0)
  const row: ImportRow = { title, year }
  if (typeof r.watched === 'boolean') row.watched = r.watched
  const rating = num(r.rating)
  if (rating !== null) row.rating = rating
  if (typeof r.liked === 'boolean') row.liked = r.liked
  return row
}

// Texto simples: um filme por linha, "Título (1999)" ou "Título;1999".
function parseLines(text: string, errors: string[]): ImportRow[] {
  const rows: ImportRow[] = []
  text.split(/\r?\n/).forEach((line, i) => {
    const t = line.trim()
    if (!t) return
    const m = t.match(/^(.*?)\s*(?:\((\d{4})\)|;\s*(\d{4}))\s*$/)
    if (m && m[1].trim()) rows.push({ title: m[1].trim(), year: Number(m[2] ?? m[3]) })
    else if (t) {
      rows.push({ title: t, year: 0 })
      errors.push(`Linha ${i + 1}: sem ano; a busca no TMDB fica menos precisa.`)
    }
  })
  return rows
}

/** Lê o JSON do catálogo ({ movies: [...] }), uma lista JSON ou texto com um filme por linha. */
export function parseImportFile(text: string): ParsedFile {
  const errors: string[] = []
  const trimmed = text.trim()
  if (!trimmed) return { rows: [], info: EMPTY_INFO, errors: [] }
  if (!trimmed.startsWith('{') && !trimmed.startsWith('[')) {
    return { rows: parseLines(trimmed, errors), info: EMPTY_INFO, errors }
  }
  let data: unknown
  try {
    data = JSON.parse(trimmed)
  } catch {
    return { rows: [], info: EMPTY_INFO, errors: ['O arquivo parece JSON, mas não pôde ser lido. Confira vírgulas e aspas.'] }
  }
  const obj = !Array.isArray(data) && data && typeof data === 'object' ? (data as Record<string, unknown>) : null
  const list = Array.isArray(data) ? data : obj && Array.isArray(obj.movies) ? obj.movies : null
  if (!list) return { rows: [], info: EMPTY_INFO, errors: ['Não encontrei a lista de filmes ("movies") no arquivo.'] }

  const rows = list.flatMap((raw, i) => {
    const row = toRow(raw, i, errors)
    return row ? [row] : []
  })
  const missing = obj?.missing_records && typeof obj.missing_records === 'object' ? (obj.missing_records as Record<string, unknown>) : null
  const info: FileInfo = obj
    ? {
        declaredTotal: num(obj.claimed_total_watched),
        declaredIncluded: num(obj.records_included),
        missingCount: missing ? num(missing.count) : null,
        missingDescription: missing && typeof missing.description === 'string' ? missing.description : '',
        notes: Array.isArray(obj.notes) ? obj.notes.filter((n): n is string => typeof n === 'string') : [],
      }
    : EMPTY_INFO
  if (info.declaredIncluded !== null && info.declaredIncluded !== list.length) {
    errors.push(`O arquivo diz ter ${info.declaredIncluded} filmes, mas a lista tem ${list.length}.`)
  }
  return { rows, info, errors }
}

export const STATUS_ORDER: ImportStatus[] = [
  'found',
  'ambiguous',
  'not_found',
  'error',
  'in_diary',
  'duplicate',
  'not_watched',
  'invalid',
]

export const STATUS_LABELS: Record<ImportStatus, string> = {
  found: 'Encontrados',
  ambiguous: 'Para confirmar',
  not_found: 'Não encontrados no TMDB',
  error: 'Falha ao consultar o TMDB',
  in_diary: 'Já estão no diário',
  duplicate: 'Repetidos na lista',
  not_watched: 'Não assistidos',
  invalid: 'Inválidos',
}

/** Seleção: linha → ID do TMDB escolhido (ausente = não importar). */
export type Selection = Record<number, number>

/** Começa com os encontrados marcados; os que precisam de confirmação começam sem escolha. */
export function defaultSelection(items: ImportItem[]): Selection {
  const sel: Selection = {}
  for (const it of items) if (it.status === 'found' && it.match) sel[it.line] = it.match.tmdb_id
  return sel
}

/** Monta o envio: um item por filme, sem os que já estão no diário. */
export function buildCommit(items: ImportItem[], selection: Selection): ImportCommitItem[] {
  const byLine = new Map(items.map((it) => [it.line, it]))
  const out: ImportCommitItem[] = []
  const seen = new Set<number>()
  for (const [lineText, tmdbId] of Object.entries(selection)) {
    const it = byLine.get(Number(lineText))
    if (!it || !tmdbId || seen.has(tmdbId)) continue
    const options = it.status === 'found' ? [it.match] : it.status === 'ambiguous' ? (it.candidates ?? []) : []
    const chosen = options.find((c) => c?.tmdb_id === tmdbId)
    if (!chosen || chosen.in_diary) continue
    seen.add(tmdbId)
    const item: ImportCommitItem = { tmdb_id: tmdbId }
    if (it.rating) item.rating = it.rating
    if (it.liked) item.liked = true
    out.push(item)
  }
  return out
}

/** Linhas que escolheram o mesmo filme (o envio só leva uma; a tela avisa). */
export function conflictingLines(selection: Selection): number[][] {
  const byId = new Map<number, number[]>()
  for (const [line, id] of Object.entries(selection)) {
    if (!id) continue
    byId.set(id, [...(byId.get(id) ?? []), Number(line)])
  }
  return [...byId.values()].filter((lines) => lines.length > 1)
}

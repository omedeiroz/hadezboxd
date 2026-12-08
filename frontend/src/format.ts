const MONTHS = [
  'janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho',
  'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro',
]
const MONTHS_SHORT = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']

const pad = (n: number) => String(n).padStart(2, '0')

/** Data de hoje no fuso local, no formato AAAA-MM-DD. */
export function today(): string {
  const d = new Date()
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

function parts(date: string) {
  const [y, m, d] = date.split('-').map(Number)
  return { y, m, d }
}

/** "8 de dezembro de 2026" */
export function formatDate(date: string): string {
  if (!date) return ''
  const { y, m, d } = parts(date)
  return `${d} de ${MONTHS[m - 1]} de ${y}`
}

export function monthShort(date: string): string {
  return date ? MONTHS_SHORT[parts(date).m - 1] : ''
}

export function dayOf(date: string): number | null {
  return date ? parts(date).d : null
}

/** "Assistido em 8 de dezembro de 2026", ou sem data quando ela não foi informada. */
export function watchedText(date: string): string {
  return date ? `Assistido em ${formatDate(date)}` : 'Assistido (sem data)'
}

export function yearOf(date: string | null | undefined): number | null {
  if (!date || date.length < 4) return null
  const year = Number(date.slice(0, 4))
  return year > 0 ? year : null
}

/** 3.5 → "★★★½" */
export function starsText(rating: number | null | undefined): string {
  if (!rating) return ''
  const full = Math.floor(rating)
  return '★'.repeat(full) + (rating - full >= 0.5 ? '½' : '')
}

export function ratingLabel(rating: number): string {
  return `${rating.toLocaleString('pt-BR')} ${rating === 1 ? 'estrela' : 'estrelas'}`
}

export function errorMessage(error: unknown): string {
  return error instanceof Error && error.message ? error.message : 'Algo deu errado. Tente de novo.'
}

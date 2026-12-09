import type {
  Credits,
  DiaryEntry,
  DiaryInput,
  DirectorDetails,
  DirectorSummary,
  Genre,
  Health,
  ImportCommitItem,
  ImportCommitResult,
  ImportPreview,
  ImportRow,
  MovieDetails,
  MoviePage,
  PickAnswers,
  PickPreferences,
  PickResult,
  Profile,
  ProfileInput,
  SignUpInput,
  User,
  WatchlistInput,
  WatchlistItem,
} from './types'

const IMAGE_BASE_URL = 'https://image.tmdb.org/t/p/'
/** Disparado quando a sessão expira no meio do uso. */
export const UNAUTHORIZED_EVENT = 'hadezbox:unauthorized'
const BACKEND_OFFLINE =
  'Não foi possível falar com o backend. Confira se ele está rodando (go run . na pasta backend).'

export class ApiError extends Error {
  status: number
  code: string
  /** O corpo de erro completo, para respostas com campos extras (ex.: sugestões do sorteio). */
  details: Record<string, unknown> | null

  constructor(message: string, status: number, code: string, details: Record<string, unknown> | null = null) {
    super(message)
    this.status = status
    this.code = code
    this.details = details
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  let response: Response
  try {
    response = await fetch('/api' + path, {
      ...init,
      headers: {
        Accept: 'application/json',
        ...(init.body ? { 'Content-Type': 'application/json' } : {}),
      },
    })
  } catch {
    throw new ApiError(BACKEND_OFFLINE, 0, 'network_error')
  }

  if (response.status === 204) return undefined as T

  let data: unknown = null
  try {
    data = await response.json()
  } catch {
    data = null
  }

  if (!response.ok) {
    const body = data as { error?: string; code?: string } | null
    if (response.status === 401 && body?.code === 'unauthorized' && !path.startsWith('/auth/')) {
      window.dispatchEvent(new Event(UNAUTHORIZED_EVENT))
    }
    if (body?.error) {
      throw new ApiError(body.error, response.status, body.code ?? 'http_error', body as Record<string, unknown>)
    }
    // Sem JSON de erro: o proxy do Vite não alcançou o backend.
    if (response.status >= 500) throw new ApiError(BACKEND_OFFLINE, response.status, 'backend_offline')
    throw new ApiError(`Erro inesperado (${response.status}).`, response.status, 'http_error')
  }
  return data as T
}

export const api = {
  health: () => request<Health>('/health'),

  me: async (): Promise<User | null> => {
    try {
      return await request<User>('/auth/me')
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) return null
      throw error
    }
  },
  signIn: (login: string, password: string) =>
    request<User>('/auth/signin', { method: 'POST', body: JSON.stringify({ login, password }) }),
  signUp: (input: SignUpInput) =>
    request<User>('/auth/signup', { method: 'POST', body: JSON.stringify(input) }),
  signOut: () => request<void>('/auth/signout', { method: 'POST' }),

  profile: () => request<Profile>('/profile'),
  updateProfile: (input: ProfileInput) =>
    request<Profile>('/profile', { method: 'PUT', body: JSON.stringify(input) }),

  popular: (page = 1) => request<MoviePage>(`/movies/popular?page=${page}`),
  search: (query: string, page = 1) =>
    request<MoviePage>(`/movies/search?query=${encodeURIComponent(query)}&page=${page}`),
  movie: (id: number) => request<MovieDetails>(`/movies/${id}`),
  credits: (id: number) => request<Credits>(`/movies/${id}/credits`),
  genres: () => request<Genre[]>('/movies/genres'),
  searchDirectors: (query: string) =>
    request<DirectorSummary[]>(`/people/search?query=${encodeURIComponent(query)}`),
  director: (id: number) => request<DirectorDetails>(`/people/${id}`),
  /**
   * Sorteia um filme fora do diário. As respostas valem só para este sorteio (vão na URL, nada
   * é gravado); `recent` são os últimos sorteios, o mais novo primeiro.
   */
  pick: (answers: PickAnswers | 'surprise', recent: number[]) =>
    request<PickResult>(`/pick?${pickQuery(answers, recent)}`),
  pickPreferences: () => request<PickPreferences>('/preferences'),
  updatePickPreferences: (input: PickPreferences) =>
    request<PickPreferences>('/preferences', { method: 'PUT', body: JSON.stringify(input) }),

  /** Confere uma lista de filmes sem gravar nada. */
  importPreview: (movies: ImportRow[]) =>
    request<ImportPreview>('/import/preview', { method: 'POST', body: JSON.stringify({ movies }) }),
  /** Grava no diário só os filmes confirmados; nunca altera registros existentes. */
  importCommit: (items: ImportCommitItem[]) =>
    request<ImportCommitResult>('/import/commit', { method: 'POST', body: JSON.stringify({ items }) }),

  diary: () => request<DiaryEntry[]>('/diary'),
  diaryEntry: async (tmdbId: number): Promise<DiaryEntry | null> => {
    try {
      return await request<DiaryEntry>(`/diary/${tmdbId}`)
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) return null
      throw error
    }
  },
  saveEntry: (input: DiaryInput) =>
    request<DiaryEntry>('/diary', { method: 'POST', body: JSON.stringify(input) }),
  deleteEntry: (tmdbId: number) => request<void>(`/diary/${tmdbId}`, { method: 'DELETE' }),

  /** Lista "Quero assistir", a adição mais recente primeiro. */
  watchlist: () => request<WatchlistItem[]>('/watchlist'),
  watchlistItem: async (tmdbId: number): Promise<WatchlistItem | null> => {
    try {
      return await request<WatchlistItem>(`/watchlist/${tmdbId}`)
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) return null
      throw error
    }
  },
  addToWatchlist: (input: WatchlistInput) =>
    request<WatchlistItem>('/watchlist', { method: 'POST', body: JSON.stringify(input) }),
  removeFromWatchlist: (tmdbId: number) => request<void>(`/watchlist/${tmdbId}`, { method: 'DELETE' }),
}

export function pickQuery(answers: PickAnswers | 'surprise', recent: number[]): string {
  const params = new URLSearchParams()
  if (answers === 'surprise') {
    params.set('surprise', '1')
  } else {
    for (const key of ['mood', 'time', 'discover', 'intensity', 'era'] as const) {
      const value = answers[key]
      if (value) params.set(key, value)
    }
    if (answers.avoid?.length) params.set('avoid', answers.avoid.join(','))
  }
  if (recent.length) params.set('recent', recent.join(','))
  return params.toString()
}

export function imageUrl(path: string | null | undefined, size: string): string | null {
  return path ? IMAGE_BASE_URL + size + path : null
}

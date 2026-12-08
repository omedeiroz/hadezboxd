import type {
  Credits,
  DiaryEntry,
  DiaryInput,
  Health,
  MovieDetails,
  MoviePage,
  Profile,
  ProfileInput,
  SignUpInput,
  User,
} from './types'

const IMAGE_BASE_URL = 'https://image.tmdb.org/t/p/'
/** Disparado quando a sessão expira no meio do uso. */
export const UNAUTHORIZED_EVENT = 'hadezbox:unauthorized'
const BACKEND_OFFLINE =
  'Não foi possível falar com o backend. Confira se ele está rodando (go run . na pasta backend).'

export class ApiError extends Error {
  status: number
  code: string

  constructor(message: string, status: number, code: string) {
    super(message)
    this.status = status
    this.code = code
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
    if (body?.error) throw new ApiError(body.error, response.status, body.code ?? 'http_error')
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
}

export function imageUrl(path: string | null | undefined, size: string): string | null {
  return path ? IMAGE_BASE_URL + size + path : null
}

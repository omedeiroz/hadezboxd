export interface MovieSummary {
  id: number
  title: string
  original_title: string
  original_language: string
  release_date: string
  year: number | null
  poster_path: string
  backdrop_path: string
  overview: string
}

export interface MoviePage {
  page: number
  total_pages: number
  total_results: number
  results: MovieSummary[]
}

export interface MovieDetails extends MovieSummary {
  genres: string[]
  runtime: number | null
  director: string
  director_people?: Person[]
  tagline: string
}

export interface Genre {
  id: number
  name: string
}

/** Respostas do questionário do sorteio. Valem só para os sorteios de agora; nunca vão para o perfil. */
export interface PickAnswers {
  mood?: string
  time?: string
  discover?: string
  intensity?: string
  era?: string
  /** IDs de gêneros (TMDB) a evitar hoje. */
  avoid?: number[]
}

export interface PickResult {
  movie: MovieDetails
  summary: string
  reasons: string[]
  /** Preferências do momento que precisaram ser flexibilizadas. */
  relaxed: string[] | null
  mode: 'answers' | 'profile' | 'surprise'
}

export type EraMode = 'modern' | 'modern_open' | 'all' | 'classics' | 'custom'

/** Preferência permanente de época, guardada no perfil. */
export interface PickPreferences {
  era: EraMode
  year_from: number | null
  year_to: number | null
  year_strict: boolean
}

export interface CastMember {
  name: string
  character: string
}

export interface Credits {
  directors: string[]
  director_people?: Person[]
  cast: CastMember[]
}

export interface User {
  id: number
  username: string
  email: string
  display_name: string
  bio: string
  created_at: string
}

export interface FavoriteFilm {
  position: number
  tmdb_id: number
  title: string
  release_date: string
  year: number | null
  poster_path: string
}

export interface Profile {
  user: User
  favorites: FavoriteFilm[]
}

export interface ProfileInput {
  display_name: string
  bio: string
  favorites: Omit<FavoriteFilm, 'year'>[]
}

export interface SignUpInput {
  username: string
  email: string
  password: string
}

export interface Health {
  status: string
  tmdb_configured: boolean
  image_base_url: string
}

/** Dados do filme guardados junto de cada registro do diário. */
export interface FilmInfo {
  tmdb_id: number
  title: string
  original_title: string
  release_date: string
  poster_path: string
  backdrop_path: string
  overview: string
  director: string
  genres: string[]
  runtime: number | null
}

/** O que a pessoa preenche ao registrar um filme. */
export interface LogFields {
  watched_at: string
  review: string
  rating: number | null
  liked: boolean
}

export type DiaryInput = FilmInfo & LogFields

export interface DiaryEntry extends DiaryInput {
  id: number
  year: number | null
  created_at: string
  updated_at: string
}

export interface ImportRow {
  title: string
  year: number
  watched?: boolean
  rating?: number | null
  liked?: boolean
}

export type ImportStatus =
  | 'found'
  | 'ambiguous'
  | 'not_found'
  | 'in_diary'
  | 'duplicate'
  | 'invalid'
  | 'not_watched'
  | 'error'

export interface ImportCandidate {
  tmdb_id: number
  title: string
  original_title: string
  year: number
  poster_path: string
  overview: string
  exact_title: boolean
  in_diary: boolean
}

export interface ImportItem {
  line: number
  title: string
  year: number
  rating: number | null
  liked: boolean
  status: ImportStatus
  message: string
  match?: ImportCandidate
  candidates?: ImportCandidate[]
  same_as_line?: number
}

export interface ImportPreview {
  items: ImportItem[]
  summary: { total: number; counts: Partial<Record<ImportStatus, number>> }
}

export interface ImportCommitItem {
  tmdb_id: number
  rating?: number | null
  liked?: boolean
}

export interface ImportCommitEntry {
  tmdb_id: number
  title?: string
  reason?: string
}

export interface ImportCommitResult {
  created: ImportCommitEntry[]
  skipped: ImportCommitEntry[]
  failed: ImportCommitEntry[]
}

/** Um filme na lista "Quero assistir". Sai da lista quando entra no diário. */
export interface WatchlistItem {
  tmdb_id: number
  title: string
  original_title: string
  release_date: string
  year: number | null
  poster_path: string
  added_at: string
}

export interface WatchlistInput {
  tmdb_id: number
  title: string
  original_title: string
  release_date: string
  poster_path: string | null
}

export interface Person {
  id: number
  name: string
}

/** Um resultado da busca de diretores. */
export interface DirectorSummary extends Person {
  profile_path: string
  known_for: string[]
}

/** Um filme da filmografia, com a situação dele no diário e na lista de quem está logado. */
export interface DirectedFilm extends MovieSummary {
  short: boolean
  watched: boolean
  rating: number | null
  liked: boolean
  in_watchlist: boolean
}

export interface DirectorDetails extends Person {
  profile_path: string
  biography: string
  birthday: string
  deathday: string
  place_of_birth: string
  known_for_department: string
  films: DirectedFilm[]
}
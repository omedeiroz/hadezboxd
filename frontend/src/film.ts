import { today } from './format'
import type { DiaryEntry, DiaryInput, FilmInfo, LogFields, MovieDetails } from './types'

/** Quantos filmes favoritos o perfil mostra; o mesmo limite do backend (maxFavorites). */
export const FAVORITE_SLOTS = 5

export function filmFromDetails(movie: MovieDetails): FilmInfo {
  return {
    tmdb_id: movie.id,
    title: movie.title,
    original_title: movie.original_title,
    release_date: movie.release_date,
    poster_path: movie.poster_path,
    backdrop_path: movie.backdrop_path,
    overview: movie.overview,
    director: movie.director,
    genres: movie.genres,
    runtime: movie.runtime,
  }
}

export function filmFromEntry(entry: DiaryEntry): FilmInfo {
  return {
    tmdb_id: entry.tmdb_id,
    title: entry.title,
    original_title: entry.original_title,
    release_date: entry.release_date,
    poster_path: entry.poster_path,
    backdrop_path: entry.backdrop_path,
    overview: entry.overview,
    director: entry.director,
    genres: entry.genres,
    runtime: entry.runtime,
  }
}

/** Monta o corpo do POST /diary mantendo o que já estava registrado. */
export function buildInput(film: FilmInfo, entry: DiaryEntry | null, patch: Partial<LogFields> = {}): DiaryInput {
  return {
    ...film,
    watched_at: entry?.watched_at ?? today(),
    review: entry?.review ?? '',
    rating: entry?.rating ?? null,
    liked: entry?.liked ?? false,
    ...patch,
  }
}

/** Mais recentes primeiro, como o backend devolve. */
export function sortDiary(entries: DiaryEntry[]): DiaryEntry[] {
  return [...entries].sort(
    (a, b) => b.watched_at.localeCompare(a.watched_at) || b.created_at.localeCompare(a.created_at),
  )
}

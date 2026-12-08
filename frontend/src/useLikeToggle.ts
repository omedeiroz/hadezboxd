import { useState } from 'react'
import { api } from './api'
import { buildInput, filmFromEntry } from './film'
import { errorMessage } from './format'
import type { DiaryEntry } from './types'

type SetEntries = (next: (prev: DiaryEntry[] | null) => DiaryEntry[] | null) => void

/**
 * Curtir/descurtir direto de uma lista do diário, sem abrir o filme.
 * Atualiza na hora e desfaz se o servidor recusar; nota, resenha e data ficam como estão.
 */
export function useLikeToggle(setEntries: SetEntries) {
  const [pending, setPending] = useState<ReadonlySet<number>>(new Set())
  const [error, setError] = useState<string | null>(null)
  const [unliked, setUnliked] = useState<ReadonlySet<number>>(new Set())

  function setLiked(tmdbId: number, liked: boolean) {
    setEntries((list) => list && list.map((e) => (e.tmdb_id === tmdbId ? { ...e, liked } : e)))
    setUnliked((u) => {
      const next = new Set(u)
      if (liked) next.delete(tmdbId)
      else next.add(tmdbId)
      return next
    })
  }

  async function toggle(entry: DiaryEntry, liked: boolean) {
    setError(null)
    setPending((p) => new Set(p).add(entry.tmdb_id))
    setLiked(entry.tmdb_id, liked)
    try {
      const saved = await api.saveEntry(buildInput(filmFromEntry(entry), entry, { liked }))
      setEntries((list) => list && list.map((e) => (e.tmdb_id === saved.tmdb_id ? saved : e)))
    } catch (err) {
      setLiked(entry.tmdb_id, !liked)
      setError(errorMessage(err))
    } finally {
      setPending((p) => {
        const next = new Set(p)
        next.delete(entry.tmdb_id)
        return next
      })
    }
  }

  return {
    toggle,
    isPending: (tmdbId: number) => pending.has(tmdbId),
    /** Descurtido nesta visita: listas de curtidos o mantêm à vista para dar para desfazer. */
    wasUnliked: (tmdbId: number) => unliked.has(tmdbId),
    error,
  }
}

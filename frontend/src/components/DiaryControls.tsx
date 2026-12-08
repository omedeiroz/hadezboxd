import { useMemo } from 'react'
import { filterOptions, isFiltered, RATING_VALUES, ratingStats, SORTS, type DiaryQuery } from '../diaryView'
import { starsText } from '../format'
import type { DiaryEntry } from '../types'

const ratingText = (value: number) => (value === 0.5 ? '½' : starsText(value))

interface DiaryControlsProps {
  entries: DiaryEntry[]
  visible: DiaryEntry[]
  query: DiaryQuery
  onChange: (patch: Partial<DiaryQuery>) => void
  onClear: () => void
  hasFavorites: boolean
}

export function DiaryControls({ entries, visible, query, onChange, onClear, hasFavorites }: DiaryControlsProps) {
  const options = useMemo(() => filterOptions(entries), [entries])
  const stats = ratingStats(visible)
  const filtered = isFiltered(query)

  return (
    <section className="diary-controls" aria-label="Filtrar e ordenar">
      <div className="diary-controls-row">
        <input
          type="search"
          className="field field--dark diary-search"
          placeholder="Pesquisar nos meus filmes…"
          aria-label="Pesquisar nos meus filmes"
          value={query.q}
          onChange={(e) => onChange({ q: e.target.value })}
        />

        <label className="diary-filter">
          <span>Nota</span>
          <select value={query.rating} onChange={(e) => onChange({ rating: e.target.value })}>
            <option value="">Qualquer</option>
            <option value="none">Sem nota</option>
            {RATING_VALUES.map((value) => (
              <option key={value} value={String(value)}>
                {ratingText(value)}
              </option>
            ))}
          </select>
        </label>

        <label className="diary-filter">
          <span>Gênero</span>
          <select value={query.genre} onChange={(e) => onChange({ genre: e.target.value })}>
            <option value="">Todos</option>
            {options.genres.map((genre) => (
              <option key={genre} value={genre}>
                {genre}
              </option>
            ))}
          </select>
        </label>

        <label className="diary-filter">
          <span>Lançamento</span>
          <select value={query.year} onChange={(e) => onChange({ year: e.target.value })}>
            <option value="">Qualquer ano</option>
            <optgroup label="Décadas">
              {options.decades.map((decade) => (
                <option key={decade} value={`${decade}s`}>
                  Anos {decade}
                </option>
              ))}
            </optgroup>
            <optgroup label="Anos">
              {options.years.map((year) => (
                <option key={year} value={String(year)}>
                  {year}
                </option>
              ))}
            </optgroup>
          </select>
        </label>

        <label className="diary-filter">
          <span>Mostrar</span>
          <select value={query.show} onChange={(e) => onChange({ show: e.target.value })}>
            <option value="">Todos</option>
            <option value="liked">Curtidos</option>
            <option value="favorites" disabled={!hasFavorites}>
              Favoritos do perfil
            </option>
            <option value="reviewed">Com resenha</option>
          </select>
        </label>

        <label className="diary-filter">
          <span>Ordenar por</span>
          <select value={query.sort} onChange={(e) => onChange({ sort: e.target.value as DiaryQuery['sort'] })}>
            {SORTS.map((sort) => (
              <option key={sort.value} value={sort.value}>
                {sort.label}
              </option>
            ))}
          </select>
        </label>
      </div>

      <p className="diary-summary-line" aria-live="polite">
        <span>
          {filtered
            ? `${visible.length.toLocaleString('pt-BR')} de ${entries.length.toLocaleString('pt-BR')} filmes`
            : `${entries.length.toLocaleString('pt-BR')} ${entries.length === 1 ? 'filme' : 'filmes'}`}
        </span>
        <span>
          {stats.average === null
            ? 'Nenhum com nota'
            : `Média ${stats.average.toLocaleString('pt-BR', { maximumFractionDigits: 2 })} ★ · ${stats.rated.toLocaleString('pt-BR')} com nota`}
        </span>
        {filtered && (
          <button type="button" className="link-button" onClick={onClear}>
            Limpar filtros
          </button>
        )}
      </p>
    </section>
  )
}

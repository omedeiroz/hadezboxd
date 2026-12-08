import { useSearchParams } from 'react-router'
import { DEFAULT_QUERY, isSortKey, type DiaryQuery } from './diaryView'

const PARAMS: Record<keyof DiaryQuery, string> = {
  q: 'q',
  rating: 'nota',
  genre: 'genero',
  year: 'ano',
  show: 'mostrar',
  sort: 'ordem',
}

function readQuery(params: URLSearchParams): DiaryQuery {
  const sort = params.get(PARAMS.sort)
  return {
    q: params.get(PARAMS.q) ?? '',
    rating: params.get(PARAMS.rating) ?? '',
    genre: params.get(PARAMS.genre) ?? '',
    year: params.get(PARAMS.year) ?? '',
    show: params.get(PARAMS.show) ?? '',
    sort: isSortKey(sort) ? sort : DEFAULT_QUERY.sort,
  }
}

function writeQuery(query: DiaryQuery): URLSearchParams {
  const out = new URLSearchParams()
  for (const key of Object.keys(PARAMS) as (keyof DiaryQuery)[]) {
    if (query[key] && query[key] !== DEFAULT_QUERY[key]) out.set(PARAMS[key], query[key])
  }
  return out
}

/** Filtros e ordenação guardados na URL: sobrevivem a recarregar a página e dá para compartilhar. */
export function useDiaryQuery(): [DiaryQuery, (patch: Partial<DiaryQuery>) => void, () => void] {
  const [params, setParams] = useSearchParams()
  const query = readQuery(params)

  // Cada mudança parte da URL atual do navegador, não da última renderização: duas mudanças
  // seguidas (ex.: "Limpar filtros" e logo depois trocar a ordem) não desfazem uma à outra.
  // (O setSearchParams(fn) do react-router recebe os parâmetros da última renderização.)
  const latest = () => readQuery(new URLSearchParams(window.location.search))
  const update = (patch: Partial<DiaryQuery>) => setParams(writeQuery({ ...latest(), ...patch }), { replace: true })

  // Limpa os filtros, mas mantém a ordenação escolhida.
  const clear = () => setParams(writeQuery({ ...DEFAULT_QUERY, sort: latest().sort }), { replace: true })

  return [query, update, clear]
}

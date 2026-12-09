import { useMemo, useState, type ChangeEvent } from 'react'
import { Link } from 'react-router'
import { api } from '../api'
import { Poster } from '../components/Poster'
import { ErrorBox, Loading } from '../components/Status'
import { useDocumentTitle } from '../hooks'
import {
  buildCommit,
  conflictingLines,
  defaultSelection,
  parseImportFile,
  STATUS_LABELS,
  STATUS_ORDER,
  type Selection,
} from '../importReview'
import type { ImportCandidate, ImportCommitResult, ImportItem, ImportPreview, ImportStatus } from '../types'

/** Status que ficam abertos por padrão: os que pedem alguma ação. */
const OPEN_BY_DEFAULT = new Set<ImportStatus>(['ambiguous', 'not_found', 'error'])

export function ImportPage() {
  useDocumentTitle('Importar filmes')
  const [text, setText] = useState('')
  const [preview, setPreview] = useState<ImportPreview | null>(null)
  const [selection, setSelection] = useState<Selection>({})
  const [busy, setBusy] = useState<'preview' | 'commit' | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [result, setResult] = useState<ImportCommitResult | null>(null)

  const parsed = useMemo(() => parseImportFile(text), [text])
  const commit = useMemo(() => (preview ? buildCommit(preview.items, selection) : []), [preview, selection])
  const conflicts = useMemo(() => conflictingLines(selection), [selection])

  function load(value: string) {
    setText(value)
    setPreview(null)
    setResult(null)
    setError(null)
  }

  async function readFile(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0]
    if (file) load(await file.text())
  }

  async function analyze() {
    setBusy('preview')
    setError(null)
    setResult(null)
    try {
      const data = await api.importPreview(parsed.rows)
      setPreview(data)
      setSelection(defaultSelection(data.items))
    } catch (err) {
      setError(err)
    } finally {
      setBusy(null)
    }
  }

  async function save() {
    setBusy('commit')
    setError(null)
    try {
      setResult(await api.importCommit(commit))
    } catch (err) {
      setError(err)
    } finally {
      setBusy(null)
    }
  }

  const choose = (line: number, tmdbId: number | null) =>
    setSelection((prev) => {
      const next = { ...prev }
      if (tmdbId) next[line] = tmdbId
      else delete next[line]
      return next
    })

  const groups = useMemo(() => {
    const map = new Map<ImportStatus, ImportItem[]>()
    for (const it of preview?.items ?? []) map.set(it.status, [...(map.get(it.status) ?? []), it])
    return STATUS_ORDER.filter((s) => map.has(s)).map((s) => [s, map.get(s)!] as const)
  }, [preview])

  const info = parsed.info
  return (
    <div className="container import-page">
      <h1 className="page-title">Importar filmes assistidos</h1>
      <p className="import-lead">
        Envie uma lista de filmes. Primeiro conferimos cada um no TMDB e no seu diário, sem gravar nada; você revisa e
        só o que confirmar entra no diário. Filmes que já estão no diário nunca são alterados, e nenhuma data, nota ou
        curtida é inventada.
      </p>

      {!result && (
        <section className="import-input" aria-label="Lista a importar">
          <label className="button import-file">
            Escolher arquivo…
            <input type="file" accept=".json,.txt,.csv,application/json,text/plain" onChange={readFile} hidden />
          </label>
          <span className="field-hint">
            JSON do catálogo (com “movies”), lista JSON ou texto com um filme por linha: “Título (1999)”.
          </span>
          <textarea
            className="field field--dark import-text"
            value={text}
            onChange={(e) => load(e.target.value)}
            placeholder={'Interestelar (2014)\nToy Story (1995)'}
            spellCheck={false}
          />

          {text.trim() && (
            <div className="import-fileinfo">
              <p>
                <strong>{parsed.rows.length}</strong> filmes na lista.
                {info.declaredTotal !== null && (
                  <>
                    {' '}
                    O arquivo declara <strong>{info.declaredTotal}</strong> assistidos no total
                    {info.missingCount ? (
                      <>
                        {' '}
                        e informa que faltam <strong>{info.missingCount}</strong>, que não estão aqui e não serão
                        inventados
                      </>
                    ) : null}
                    .
                  </>
                )}
              </p>
              {info.missingDescription && <p className="field-hint">{info.missingDescription}</p>}
              {parsed.errors.length > 0 && (
                <ul className="import-warnings">
                  {parsed.errors.map((e) => (
                    <li key={e}>{e}</li>
                  ))}
                </ul>
              )}
            </div>
          )}

          <div className="import-actions">
            <button
              type="button"
              className="button button--green"
              disabled={!parsed.rows.length || busy !== null || parsed.rows.length > 500}
              onClick={analyze}
            >
              {busy === 'preview' ? 'Conferindo…' : preview ? 'Conferir de novo' : `Conferir ${parsed.rows.length} filmes`}
            </button>
            {parsed.rows.length > 500 && <span className="form-error">Envie até 500 filmes por vez.</span>}
          </div>
        </section>
      )}

      {busy === 'preview' && <Loading label="Consultando o TMDB… pode levar alguns segundos." />}
      {error ? <ErrorBox error={error} /> : null}

      {preview && !result && (
        <section className="import-review" aria-label="Revisão">
          <div className="import-counts">
            {groups.map(([status, list]) => (
              <span key={status} className={`import-count import-count--${status}`}>
                {STATUS_LABELS[status]}: <strong>{list.length}</strong>
              </span>
            ))}
          </div>

          {groups.map(([status, list]) => (
            <details key={status} className="import-group" open={OPEN_BY_DEFAULT.has(status) || status === 'found'}>
              <summary>
                {STATUS_LABELS[status]} ({list.length})
              </summary>
              {status === 'found' && (
                <div className="import-bulk">
                  <button
                    type="button"
                    className="link-button"
                    onClick={() => setSelection((prev) => ({ ...prev, ...defaultSelection(list) }))}
                  >
                    Marcar todos
                  </button>
                  <button
                    type="button"
                    className="link-button"
                    onClick={() =>
                      setSelection((prev) => {
                        const next = { ...prev }
                        for (const it of list) delete next[it.line]
                        return next
                      })
                    }
                  >
                    Desmarcar todos
                  </button>
                </div>
              )}
              <ul className="import-list">
                {list.map((it) => (
                  <ImportRowView key={it.line} item={it} chosen={selection[it.line] ?? null} onChoose={choose} />
                ))}
              </ul>
            </details>
          ))}

          {conflicts.length > 0 && (
            <p className="form-error">
              Linhas {conflicts.map((c) => c.join(' e ')).join('; ')} escolheram o mesmo filme; ele será importado uma vez.
            </p>
          )}
          <div className="import-actions import-actions--sticky">
            <button type="button" className="button button--green" disabled={!commit.length || busy !== null} onClick={save}>
              {busy === 'commit' ? 'Importando…' : `Importar ${commit.length} filmes para o diário`}
            </button>
            <span className="field-hint">Os outros ficam de fora; você pode conferir a lista de novo depois.</span>
          </div>
        </section>
      )}

      {result && (
        <section className="import-result" aria-live="polite">
          <h2 className="section-heading">Importação concluída</h2>
          <p>
            <strong>{result.created.length}</strong> filmes entraram no diário.
            {result.skipped.length > 0 && <> {result.skipped.length} já estavam lá e não foram alterados.</>}
            {result.failed.length > 0 && <> {result.failed.length} falharam.</>}
          </p>
          {result.failed.length > 0 && (
            <ul className="import-warnings">
              {result.failed.map((f) => (
                <li key={f.tmdb_id}>
                  {f.title ?? `TMDB ${f.tmdb_id}`}: {f.reason}
                </li>
              ))}
            </ul>
          )}
          <div className="import-actions">
            <Link className="button button--green" to="/meus-filmes">
              Ver meus filmes
            </Link>
            <button type="button" className="button" onClick={() => load('')}>
              Importar outra lista
            </button>
          </div>
        </section>
      )}
    </div>
  )
}

function ImportRowView({
  item,
  chosen,
  onChoose,
}: {
  item: ImportItem
  chosen: number | null
  onChoose: (line: number, tmdbId: number | null) => void
}) {
  const head = (
    <span className="import-row-head">
      <span className="import-line">#{item.line}</span> {item.title}
      {item.year ? <span className="film-year"> {item.year}</span> : null}
    </span>
  )

  if (item.status === 'found' && item.match) {
    return (
      <li className="import-row">
        <label className="import-pick">
          <input
            type="checkbox"
            checked={chosen === item.match.tmdb_id}
            onChange={(e) => onChoose(item.line, e.target.checked ? item.match!.tmdb_id : null)}
          />
          <CandidateView c={item.match} />
        </label>
      </li>
    )
  }

  if (item.status === 'ambiguous') {
    return (
      <li className="import-row">
        {head}
        <p className="import-message">{item.message}</p>
        <div className="import-candidates" role="radiogroup" aria-label={`Escolha para a linha ${item.line}`}>
          {(item.candidates ?? []).map((c) => (
            <label key={c.tmdb_id} className={`import-pick${c.in_diary ? ' is-disabled' : ''}`}>
              <input
                type="radio"
                name={`line-${item.line}`}
                disabled={c.in_diary}
                checked={chosen === c.tmdb_id}
                onChange={() => onChoose(item.line, c.tmdb_id)}
              />
              <CandidateView c={c} />
            </label>
          ))}
          <label className="import-pick import-pick--none">
            <input type="radio" name={`line-${item.line}`} checked={chosen === null} onChange={() => onChoose(item.line, null)} />
            Nenhum destes (não importar)
          </label>
        </div>
      </li>
    )
  }

  return (
    <li className="import-row">
      {head}
      <p className="import-message">
        {item.message}
        {item.match && item.status === 'in_diary' && (
          <>
            {' '}
            <Link to={`/filme/${item.match.tmdb_id}`}>Ver no diário</Link>
          </>
        )}
      </p>
    </li>
  )
}

function CandidateView({ c }: { c: ImportCandidate }) {
  return (
    <span className="import-candidate">
      <Poster tmdbId={c.tmdb_id} title={c.title} year={c.year || null} posterPath={c.poster_path} size="sm" link={false} />
      <span>
        <strong>{c.title}</strong>
        {c.year ? <span className="film-year"> {c.year}</span> : null}
        {c.original_title && c.original_title !== c.title && <span className="import-original"> · {c.original_title}</span>}
        {c.in_diary && <span className="import-badge">já no diário</span>}
        {c.overview && <small className="import-overview">{c.overview}</small>}
      </span>
    </span>
  )
}

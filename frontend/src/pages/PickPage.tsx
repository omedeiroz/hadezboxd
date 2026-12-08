import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router'
import { api, ApiError } from '../api'
import { useAuth } from '../auth'
import { HeartIcon } from '../components/icons'
import { LogModal } from '../components/LogModal'
import { Poster } from '../components/Poster'
import { ErrorBox, Loading } from '../components/Status'
import { filmFromDetails } from '../film'
import { starsText, watchedText } from '../format'
import { useDocumentTitle } from '../hooks'
import {
  activeAnswerCount,
  ANSWERS_EMPTY,
  DISCOVER_OPTIONS,
  ERA_OPTIONS,
  INTENSITY_OPTIONS,
  loadPickState,
  MOOD_OPTIONS,
  type PickMode,
  type PickState,
  pushRecent,
  savePickState,
  shortOverview,
  TIME_OPTIONS,
  type Option,
} from '../pickState'
import type { DiaryEntry, Genre, PickAnswers } from '../types'

/** Gênero "Cinema TV" não entra no sorteio; não faz sentido oferecê-lo para evitar. */
const HIDDEN_GENRES = new Set([10770])

export function PickPage() {
  useDocumentTitle('Sortear meu próximo filme')
  const { user } = useAuth()
  const userId = user?.id ?? 0
  const [state, setState] = useState<PickState>(() => loadPickState(userId))
  // Mostra o questionário quando não há sorteio ou a pessoa pediu para alterar as respostas.
  const [editing, setEditing] = useState(() => !state.current)
  const [drawing, setDrawing] = useState(false)
  const [error, setError] = useState<unknown>(null)
  // undefined = ainda conferindo; null = fora do diário.
  const [entry, setEntry] = useState<DiaryEntry | null | undefined>(undefined)
  const [logOpen, setLogOpen] = useState(false)
  const current = state.current

  const update = useCallback(
    (next: PickState) => {
      setState(next)
      savePickState(userId, next)
    },
    [userId],
  )

  // O filme sorteado já foi registrado (aqui ou em outra aba)? Confere no diário.
  const currentId = current?.movie.id
  useEffect(() => {
    if (!currentId) return
    let alive = true
    setEntry(undefined)
    api.diaryEntry(currentId).then(
      (found) => alive && setEntry(found),
      () => alive && setEntry(null),
    )
    return () => {
      alive = false
    }
  }, [currentId])

  async function draw(mode: PickMode, answers: PickAnswers = state.answers) {
    setDrawing(true)
    setError(null)
    try {
      const result = await api.pick(mode === 'surprise' ? 'surprise' : answers, state.recent)
      update({ current: result, recent: pushRecent(state.recent, result.movie.id), answers, mode })
      setEditing(false)
    } catch (err) {
      // As respostas ficam guardadas mesmo sem resultado, para a pessoa ajustar.
      update({ ...state, answers, mode })
      setError(err)
    } finally {
      setDrawing(false)
    }
  }

  // Atualização funcional: cliques seguidos (antes de a página redesenhar) não se perdem.
  function changeAnswers(change: (answers: PickAnswers) => PickAnswers) {
    setState((prev) => {
      const next = { ...prev, answers: change(prev.answers) }
      savePickState(userId, next)
      return next
    })
  }

  const noCandidates = error instanceof ApiError && error.code === 'no_candidates' ? error : null

  return (
    <div className="container pick-page">
      <header className="pick-header">
        <h1 className="page-title">Sortear meu próximo filme</h1>
        <p className="pick-lead">
          O sorteio usa o seu diário (notas, curtidas, favoritos e resenhas) para escolher um filme que você ainda não
          viu. As perguntas são opcionais e valem só para agora. Sortear não registra nada.
        </p>
      </header>

      {noCandidates && (
        <NoCandidates
          error={noCandidates}
          answers={state.answers}
          drawing={drawing}
          onRelax={(answers) => draw(state.mode, answers)}
          onEdit={() => {
            setError(null)
            setEditing(true)
          }}
        />
      )}
      {error && !noCandidates ? <ErrorBox error={error} onRetry={() => draw(state.mode)} /> : null}

      {editing || !current ? (
        <Questionnaire
          answers={state.answers}
          drawing={drawing}
          onChange={changeAnswers}
          onDraw={() => draw('answers')}
          onSurprise={() => draw('surprise')}
          onCancel={current ? () => setEditing(false) : undefined}
        />
      ) : (
        <article className={`pick-card${drawing ? ' is-drawing' : ''}`} aria-busy={drawing} aria-live="polite">
          <div className="pick-poster">
            <Poster
              tmdbId={current.movie.id}
              title={current.movie.title}
              year={current.movie.year}
              posterPath={current.movie.poster_path}
              size="lg"
            />
          </div>

          <div className="pick-info">
            <p className="kicker">{current.mode === 'surprise' ? 'Surpresa!' : 'O sorteado é…'}</p>
            <h2 className="pick-title">
              <Link to={`/filme/${current.movie.id}`}>{current.movie.title}</Link>
              {current.movie.year && <span className="film-year">{current.movie.year}</span>}
            </h2>
            {current.movie.original_title && current.movie.original_title !== current.movie.title && (
              <p className="film-original">‘{current.movie.original_title}’</p>
            )}
            <p className="pick-meta">
              {[
                current.movie.director && `Dirigido por ${current.movie.director}`,
                current.movie.runtime && `${current.movie.runtime} min`,
              ]
                .filter(Boolean)
                .join(' · ')}
            </p>
            {current.movie.genres.length > 0 && (
              <p className="slugs">
                {current.movie.genres.map((genre) => (
                  <span key={genre} className="slug">
                    {genre}
                  </span>
                ))}
              </p>
            )}
            <p className="pick-overview">
              {shortOverview(current.movie.overview) || 'Sinopse ainda não disponível em português.'}
            </p>

            <section className="pick-why" aria-label="Por que este filme">
              <h3 className="section-heading">Por que este filme</h3>
              <p className="pick-summary">{current.summary}</p>
              {current.reasons.length > 0 && (
                <ul className="pick-reasons">
                  {current.reasons.map((reason) => (
                    <li key={reason}>{reason}</li>
                  ))}
                </ul>
              )}
              {current.relaxed && current.relaxed.length > 0 && (
                <p className="pick-relaxed" role="note">
                  Não havia filme que atendesse a tudo, então flexibilizamos: {current.relaxed.join('; ')}.
                </p>
              )}
            </section>

            {entry && (
              <p className="pick-registered" role="status">
                ✓ No seu diário · {watchedText(entry.watched_at)}
                {entry.rating ? <span className="rating"> {starsText(entry.rating)}</span> : null}
                {entry.liked && <HeartIcon size={12} className="like-icon" />}
              </p>
            )}

            <div className="pick-actions">
              <Link className="button button--green" to={`/filme/${current.movie.id}`}>
                Quero assistir
              </Link>
              <button type="button" className="button" onClick={() => draw(state.mode)} disabled={drawing}>
                {drawing ? 'Sorteando…' : 'Sortear outro'}
              </button>
              <button type="button" className="button" onClick={() => setEditing(true)} disabled={drawing}>
                Alterar preferências
              </button>
              <button
                type="button"
                className="link-button pick-link"
                onClick={() => setLogOpen(true)}
                disabled={drawing || entry === undefined}
              >
                {entry ? 'Editar registro…' : 'Já assisti: registrar…'}
              </button>
            </div>
          </div>
        </article>
      )}

      {logOpen && current && entry !== undefined && (
        <LogModal
          film={filmFromDetails(current.movie)}
          entry={entry}
          onClose={() => setLogOpen(false)}
          onSaved={(saved) => {
            setEntry(saved)
            setLogOpen(false)
          }}
          onDeleted={() => {
            setEntry(null)
            setLogOpen(false)
          }}
        />
      )}
    </div>
  )
}

// ---------- Questionário ----------

function Questionnaire({
  answers,
  drawing,
  onChange,
  onDraw,
  onSurprise,
  onCancel,
}: {
  answers: PickAnswers
  drawing: boolean
  onChange: (change: (answers: PickAnswers) => PickAnswers) => void
  onDraw: () => void
  onSurprise: () => void
  onCancel?: () => void
}) {
  const [genres, setGenres] = useState<Genre[] | null>(null)
  const [genresError, setGenresError] = useState(false)

  useEffect(() => {
    let alive = true
    api.genres().then(
      (list) => alive && setGenres(list.filter((g) => !HIDDEN_GENRES.has(g.id))),
      () => alive && setGenresError(true),
    )
    return () => {
      alive = false
    }
  }, [])

  const set = (key: keyof Omit<PickAnswers, 'avoid'>) => (value: string) => onChange((a) => ({ ...a, [key]: value }))
  const avoid = answers.avoid ?? []
  const toggleAvoid = (id: number) =>
    onChange((a) => {
      const list = a.avoid ?? []
      return { ...a, avoid: list.includes(id) ? list.filter((x) => x !== id) : [...list, id] }
    })
  const count = activeAnswerCount(answers)

  return (
    <section className="pick-quiz" aria-label="Perguntas do sorteio">
      <div className="pick-quiz-top">
        <button type="button" className="button button--green pick-surprise" onClick={onSurprise} disabled={drawing}>
          {drawing ? 'Sorteando…' : '✨ Surpreenda-me'}
        </button>
        <p className="pick-quiz-hint">
          Sem perguntas: usa só o seu perfil e dá mais espaço a descobertas. Ou responda o que quiser abaixo.
        </p>
      </div>

      <ChoiceGroup legend="Qual é o clima de hoje?" options={MOOD_OPTIONS} value={answers.mood ?? ''} onChange={set('mood')} />
      <ChoiceGroup legend="Quanto tempo você tem?" options={TIME_OPTIONS} value={answers.time ?? ''} onChange={set('time')} />
      <ChoiceGroup legend="Quer descobrir algo?" options={DISCOVER_OPTIONS} value={answers.discover ?? ''} onChange={set('discover')} />
      <ChoiceGroup legend="Que intensidade?" options={INTENSITY_OPTIONS} value={answers.intensity ?? ''} onChange={set('intensity')} />
      <ChoiceGroup legend="De que época, hoje?" options={ERA_OPTIONS} value={answers.era ?? ''} onChange={set('era')} />

      <fieldset className="pick-question">
        <legend>Algum gênero para evitar hoje?</legend>
        {genresError ? (
          <p className="pick-quiz-hint">Não foi possível carregar os gêneros agora.</p>
        ) : !genres ? (
          <p className="pick-quiz-hint">Carregando gêneros…</p>
        ) : (
          <div className="pick-chips">
            {genres.map((g) => (
              <button
                key={g.id}
                type="button"
                className={`pick-chip pick-chip--avoid${avoid.includes(g.id) ? ' is-on' : ''}`}
                aria-pressed={avoid.includes(g.id)}
                onClick={() => toggleAvoid(g.id)}
              >
                {g.name}
              </button>
            ))}
          </div>
        )}
      </fieldset>

      <div className="pick-quiz-actions">
        <button type="button" className="button button--green" onClick={onDraw} disabled={drawing}>
          {drawing ? 'Sorteando…' : count ? 'Sortear com estas respostas' : 'Sortear pelo meu perfil'}
        </button>
        {count > 0 && (
          <button type="button" className="link-button" onClick={() => onChange(() => ANSWERS_EMPTY)} disabled={drawing}>
            Limpar respostas
          </button>
        )}
        {onCancel && (
          <button type="button" className="link-button" onClick={onCancel} disabled={drawing}>
            Voltar ao sorteado
          </button>
        )}
      </div>
      {drawing && <Loading label="Sorteando…" />}
    </section>
  )
}

function ChoiceGroup({
  legend,
  options,
  value,
  onChange,
}: {
  legend: string
  options: Option[]
  value: string
  onChange: (value: string) => void
}) {
  return (
    <fieldset className="pick-question">
      <legend>{legend}</legend>
      <div className="pick-chips" role="radiogroup">
        {options.map((o) => (
          <button
            key={o.value || 'none'}
            type="button"
            role="radio"
            aria-checked={value === o.value}
            className={`pick-chip${value === o.value ? ' is-on' : ''}`}
            onClick={() => onChange(o.value)}
          >
            {o.label}
          </button>
        ))}
      </div>
    </fieldset>
  )
}

// ---------- Nenhum candidato ----------

function NoCandidates({
  error,
  answers,
  drawing,
  onRelax,
  onEdit,
}: {
  error: ApiError
  answers: PickAnswers
  drawing: boolean
  onRelax: (answers: PickAnswers) => void
  onEdit: () => void
}) {
  const suggestions = Array.isArray(error.details?.suggestions) ? (error.details.suggestions as string[]) : []
  return (
    <div className="pick-none" role="alert">
      <p className="empty-title">Nenhum filme encontrado.</p>
      <p>{error.message}</p>
      <div className="pick-quiz-actions">
        {suggestions.includes('time') && (
          <button type="button" className="button" disabled={drawing} onClick={() => onRelax({ ...answers, time: '' })}>
            Sortear sem limite de duração
          </button>
        )}
        {suggestions.includes('avoid') && (
          <button type="button" className="button" disabled={drawing} onClick={() => onRelax({ ...answers, avoid: [] })}>
            Sortear sem evitar gêneros
          </button>
        )}
        {suggestions.includes('era_strict') && (
          <Link className="button" to="/configuracoes#sorteio">
            Ajustar o intervalo de anos no perfil
          </Link>
        )}
        <button type="button" className="link-button" onClick={onEdit}>
          Alterar respostas
        </button>
      </div>
    </div>
  )
}

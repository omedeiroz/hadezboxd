import { useEffect, useState, type FormEvent } from 'react'
import { api } from '../api'
import { errorMessage } from '../format'
import { useAsync } from '../hooks'
import type { EraMode, PickPreferences } from '../types'
import { ErrorBox, Loading } from './Status'

const ERA_CHOICES: { value: EraMode; label: string; hint: string }[] = [
  { value: 'all', label: 'Todas as épocas', hint: 'Nenhuma época tem vantagem.' },
  { value: 'modern', label: 'Priorizar filmes modernos', hint: 'Dos últimos 15 anos. Antigos ainda podem aparecer, com menos chance.' },
  {
    value: 'modern_open',
    label: 'Modernos, mas aberto a clássicos',
    hint: 'Modernos primeiro; clássicos reconhecidos quase empatam com eles.',
  },
  {
    value: 'classics',
    label: 'Priorizar clássicos',
    hint: 'Clássico = lançado há 25 anos ou mais e bem avaliado por muita gente, não apenas antigo.',
  },
  { value: 'custom', label: 'Intervalo de anos personalizado', hint: 'Prioriza os anos que você escolher.' },
]

const MIN_YEAR = 1874
const MAX_YEAR = new Date().getFullYear() + 1

/** Preferência permanente de época do sorteio (fica no perfil). */
export function PickPreferencesForm() {
  const prefs = useAsync(() => api.pickPreferences(), [])
  const [form, setForm] = useState<PickPreferences | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    if (prefs.data) setForm(prefs.data)
  }, [prefs.data])

  if (prefs.loading || (!form && !prefs.error)) return <Loading />
  if (prefs.error || !form) return <ErrorBox error={prefs.error} onRetry={prefs.reload} />

  // Atualização funcional: mudanças seguidas antes de redesenhar não se sobrescrevem.
  const change = (patch: Partial<PickPreferences>) => {
    setSaved(false)
    setForm((prev) => (prev ? { ...prev, ...patch } : prev))
  }
  const yearInput = (value: string) => (value.trim() === '' ? null : Number(value))

  async function save(event: FormEvent) {
    event.preventDefault()
    if (!form) return
    if (form.era === 'custom' && form.year_from === null && form.year_to === null) {
      setError('Informe ao menos um dos anos do intervalo.')
      return
    }
    setBusy(true)
    setError(null)
    try {
      setForm(await api.updatePickPreferences(form))
      setSaved(true)
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="settings-form pick-prefs" onSubmit={save} id="sorteio">
      <div>
        <h2 className="field-label">Sorteio — épocas do cinema</h2>
        <p className="field-hint">
          Vale para todos os sorteios. No questionário você ainda pode pedir outra época só para aquele momento.
        </p>
      </div>
      <div className="pick-prefs-options" role="radiogroup" aria-label="Época preferida">
        {ERA_CHOICES.map((choice) => (
          <label key={choice.value} className="pick-prefs-option">
            <input
              type="radio"
              name="era"
              value={choice.value}
              checked={form.era === choice.value}
              onChange={() => change({ era: choice.value })}
            />
            <span>
              <strong>{choice.label}</strong>
              <small>{choice.hint}</small>
            </span>
          </label>
        ))}
      </div>

      {form.era === 'custom' && (
        <div className="pick-prefs-range">
          <label className="auth-field">
            <span className="field-label">De</span>
            <input
              className="field field--dark"
              type="number"
              min={MIN_YEAR}
              max={MAX_YEAR}
              placeholder="1970"
              value={form.year_from ?? ''}
              onChange={(e) => change({ year_from: yearInput(e.target.value) })}
            />
          </label>
          <label className="auth-field">
            <span className="field-label">Até</span>
            <input
              className="field field--dark"
              type="number"
              min={MIN_YEAR}
              max={MAX_YEAR}
              placeholder="1999"
              value={form.year_to ?? ''}
              onChange={(e) => change({ year_to: yearInput(e.target.value) })}
            />
          </label>
          <label className="pick-prefs-strict">
            <input
              type="checkbox"
              checked={form.year_strict}
              onChange={(e) => change({ year_strict: e.target.checked })}
            />
            <span>
              Obrigatório: nunca sortear fora desse intervalo
              <small>Sem marcar, o intervalo só ganha prioridade.</small>
            </span>
          </label>
        </div>
      )}

      {error && (
        <p className="form-error settings-error" role="alert">
          {error}
        </p>
      )}
      <div className="settings-actions">
        <button type="submit" className="button button--green" disabled={busy}>
          {busy ? 'Salvando…' : 'Salvar preferência de época'}
        </button>
        {saved && (
          <span className="pick-prefs-saved" role="status">
            ✓ Salvo
          </span>
        )}
      </div>
    </form>
  )
}

import { useState, type FormEvent, type ReactNode } from 'react'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router'
import { api, imageUrl } from '../api'
import { safeNext, useAuth } from '../auth'
import { Logo } from '../components/Logo'
import { errorMessage } from '../format'
import { useAsync, useDocumentTitle } from '../hooks'

/** Fundo com o backdrop de um filme popular e o painel no centro. */
function AuthLayout({ title, children }: { title: string; children: ReactNode }) {
  const popular = useAsync(() => api.popular(1), [])
  const film = popular.data?.results.find((m) => m.backdrop_path)
  const backdrop = imageUrl(film?.backdrop_path, 'w1280')

  return (
    <div className="auth-page">
      {backdrop && <div className="auth-backdrop" style={{ backgroundImage: `url(${backdrop})` }} aria-hidden="true" />}
      <div className="auth-panel">
        <div className="auth-logo">
          <Logo size={34} tagline />
        </div>
        <h1 className="kicker auth-title">{title}</h1>
        {children}
      </div>
      {film && (
        <p className="auth-credit">
          {film.title}
          {film.year ? ` (${film.year})` : ''}
        </p>
      )}
    </div>
  )
}

function withNext(path: string, next: string) {
  return next === '/' ? path : `${path}?next=${encodeURIComponent(next)}`
}

export function SignInPage() {
  useDocumentTitle('Entrar')
  const { user, signIn } = useAuth()
  const [params] = useSearchParams()
  const next = safeNext(params.get('next'))
  const navigate = useNavigate()
  const [login, setLogin] = useState('')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  if (user && !busy) return <Navigate to={next} replace />

  async function submit(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await signIn(login, password)
      navigate(next, { replace: true })
    } catch (err) {
      setError(errorMessage(err))
      setBusy(false)
    }
  }

  return (
    <AuthLayout title="Entrar no Hadezbox">
      <form className="auth-form" onSubmit={submit}>
        <label className="auth-field">
          <span className="field-label">Usuário ou e-mail</span>
          <input
            className="field"
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            required
            autoFocus
            value={login}
            onChange={(e) => setLogin(e.target.value)}
          />
        </label>
        <label className="auth-field">
          <span className="field-label">Senha</span>
          <input
            className="field"
            type="password"
            autoComplete="current-password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </label>

        {error && (
          <p className="form-error" role="alert">
            {error}
          </p>
        )}

        <button type="submit" className="button button--green auth-submit" disabled={busy}>
          {busy ? 'Entrando…' : 'Entrar'}
        </button>
      </form>

      <p className="auth-switch">
        Ainda não tem conta? <Link to={withNext('/criar-conta', next)}>Crie uma agora</Link>
      </p>
    </AuthLayout>
  )
}

export function SignUpPage() {
  useDocumentTitle('Criar conta')
  const { user, signUp } = useAuth()
  const [params] = useSearchParams()
  const next = safeNext(params.get('next'))
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  if (user && !busy) return <Navigate to={next} replace />

  async function submit(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await signUp({ email, username, password })
      navigate(next, { replace: true })
    } catch (err) {
      setError(errorMessage(err))
      setBusy(false)
    }
  }

  return (
    <AuthLayout title="Junte-se ao Hadezbox">
      <form className="auth-form" onSubmit={submit}>
        <label className="auth-field">
          <span className="field-label">E-mail</span>
          <input
            className="field"
            type="email"
            autoComplete="email"
            required
            autoFocus
            maxLength={254}
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </label>
        <label className="auth-field">
          <span className="field-label">Nome de usuário</span>
          <input
            className="field"
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            required
            minLength={3}
            maxLength={20}
            pattern="[A-Za-z0-9_]{3,20}"
            title="De 3 a 20 caracteres: letras sem acento, números ou _"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            aria-describedby="username-hint"
          />
          <span id="username-hint" className="field-hint">
            3 a 20 caracteres: letras sem acento, números ou _
          </span>
        </label>
        <label className="auth-field">
          <span className="field-label">Senha</span>
          <input
            className="field"
            type="password"
            autoComplete="new-password"
            required
            minLength={8}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            aria-describedby="password-hint"
          />
          <span id="password-hint" className="field-hint">
            Pelo menos 8 caracteres
          </span>
        </label>

        {error && (
          <p className="form-error" role="alert">
            {error}
          </p>
        )}

        <button type="submit" className="button button--green auth-submit" disabled={busy}>
          {busy ? 'Criando conta…' : 'Criar conta'}
        </button>
      </form>

      <p className="auth-switch">
        Já tem conta? <Link to={withNext('/entrar', next)}>Entrar</Link>
      </p>
    </AuthLayout>
  )
}

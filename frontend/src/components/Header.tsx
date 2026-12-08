import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, NavLink, useNavigate } from 'react-router'
import { useAuth } from '../auth'
import { ChevronIcon, PlusIcon, SearchIcon } from './icons'
import { Logo } from './Logo'

interface HeaderProps {
  overlay: boolean
  onLog: () => void
}

export function Header({ overlay, onLog }: HeaderProps) {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [query, setQuery] = useState('')

  function search(event: FormEvent) {
    event.preventDefault()
    const term = query.trim()
    if (term) navigate(`/busca?q=${encodeURIComponent(term)}`)
  }

  return (
    <header className={`site-header${overlay ? ' site-header--overlay' : ''}`}>
      <div className="container header-inner">
        <Link to="/" className="logo" aria-label="Hadezbox, página inicial">
          <Logo size={30} />
        </Link>

        <nav className="main-nav" aria-label="Principal">
          {user ? (
            <UserMenu />
          ) : (
            <>
              <NavLink to="/entrar">Entrar</NavLink>
              <NavLink to="/criar-conta">Criar conta</NavLink>
            </>
          )}
          <NavLink to="/" end>
            Filmes
          </NavLink>
          {user && <NavLink to="/diario">Diário</NavLink>}
        </nav>

        <form className="nav-search" role="search" onSubmit={search}>
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            aria-label="Buscar filmes"
          />
          <button type="submit" aria-label="Buscar">
            <SearchIcon size={15} />
          </button>
        </form>

        {user && (
          <button type="button" className="button button--green log-button" onClick={onLog}>
            <PlusIcon size={12} />
            Registrar
          </button>
        )}
      </div>
    </header>
  )
}

function UserMenu() {
  const { user, signOut } = useAuth()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const onClick = (e: MouseEvent) => {
      if (!ref.current?.contains(e.target as Node)) setOpen(false)
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onClick)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onClick)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  if (!user) return null

  async function leave() {
    setOpen(false)
    await signOut()
    navigate('/')
  }

  return (
    <div className="user-menu" ref={ref}>
      <button
        type="button"
        className={`user-menu-button${open ? ' is-open' : ''}`}
        aria-expanded={open}
        aria-haspopup="true"
        onClick={() => setOpen((v) => !v)}
      >
        <span className="avatar" aria-hidden="true">
          {user.username.charAt(0).toUpperCase()}
        </span>
        <span className="user-menu-name">{user.username}</span>
        <ChevronIcon size={12} />
      </button>
      {open && (
        <div className="user-menu-list">
          <Link to="/" onClick={() => setOpen(false)}>
            Início
          </Link>
          <Link to="/diario" onClick={() => setOpen(false)}>
            Diário
          </Link>
          <button type="button" onClick={leave}>
            Sair
          </button>
        </div>
      )}
    </div>
  )
}

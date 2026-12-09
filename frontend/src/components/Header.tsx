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
          {user && <NavLink to="/sortear">Sortear</NavLink>}
        </nav>

        <HeaderSearch />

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

/** Só a lupa; ao clicar, abre o campo de busca. */
function HeaderSearch() {
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')

  function submit(event: FormEvent) {
    event.preventDefault()
    const term = query.trim()
    if (!term) return
    navigate(`/busca?q=${encodeURIComponent(term)}`)
    setQuery('')
    setOpen(false)
  }

  return (
    <form className={`nav-search${open ? ' is-open' : ''}`} role="search" onSubmit={submit}>
      {open && (
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Escape') setOpen(false)
          }}
          onBlur={() => {
            if (!query.trim()) setOpen(false)
          }}
          aria-label="Buscar filmes e diretores"
          autoFocus
        />
      )}
      {open ? (
        <button type="submit" aria-label="Buscar">
          <SearchIcon size={16} />
        </button>
      ) : (
        <button type="button" onClick={() => setOpen(true)} aria-label="Abrir busca">
          <SearchIcon size={20} />
        </button>
      )}
    </form>
  )
}

const MENU_GROUPS = [
  [
    { to: '/', label: 'Início' },
    { to: '/perfil', label: 'Perfil' },
    { to: '/meus-filmes', label: 'Filmes' },
    { to: '/diario', label: 'Diário' },
    { to: '/resenhas', label: 'Resenhas' },
    { to: '/curtidos', label: 'Curtidos' },
    { to: '/quero-assistir', label: 'Quero assistir' },
  ],
  [{ to: '/sortear', label: 'Sortear meu próximo filme' }, { to: '/importar', label: 'Importar filmes' }],
  [{ to: '/configuracoes', label: 'Configurações' }],
]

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
    <div className={`user-menu${open ? ' is-open' : ''}`} ref={ref}>
      <button
        type="button"
        className="user-menu-button"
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
          {MENU_GROUPS.map((group, i) => (
            <div key={i} className="user-menu-group">
              {group.map((item) => (
                <Link key={item.to} to={item.to} onClick={() => setOpen(false)}>
                  {item.label}
                </Link>
              ))}
            </div>
          ))}
          <div className="user-menu-group">
            <button type="button" onClick={leave}>
              Sair
            </button>
          </div>
        </div>
      )}
    </div>
  )
}

import { Link, NavLink } from 'react-router'
import { useAuth } from '../auth'
import type { DiaryEntry } from '../types'

const TABS = [
  { to: '/perfil', label: 'Perfil' },
  { to: '/meus-filmes', label: 'Filmes' },
  { to: '/diario', label: 'Diário' },
  { to: '/resenhas', label: 'Resenhas' },
  { to: '/curtidos', label: 'Curtidos' },
  { to: '/quero-assistir', label: 'Quero assistir' },
]

/** Topo das páginas pessoais: avatar, nome, "Editar perfil", números e as abas. */
export function ProfileHeader({ entries, large = false }: { entries: DiaryEntry[]; large?: boolean }) {
  const { user } = useAuth()
  if (!user) return null

  const name = user.display_name || user.username
  const thisYear = String(new Date().getFullYear())
  const stats = [
    { value: entries.length, label: entries.length === 1 ? 'Filme' : 'Filmes', to: '/meus-filmes' },
    { value: entries.filter((e) => e.watched_at.startsWith(thisYear)).length, label: 'Este ano', to: '/diario' },
    { value: entries.filter((e) => e.review).length, label: 'Resenhas', to: '/resenhas' },
    { value: entries.filter((e) => e.liked).length, label: 'Curtidos', to: '/curtidos' },
  ]

  return (
    <>
      <header className={`profile-header${large ? ' profile-header--large' : ''}`}>
        <div className="profile-identity">
          <span className={`avatar ${large ? 'avatar--xl' : 'avatar--large'}`} aria-hidden="true">
            {name.charAt(0).toUpperCase()}
          </span>
          <div className="profile-name-block">
            <div className="profile-name-row">
              <h1 className="profile-name">{name}</h1>
              <Link to="/configuracoes" className="button button--small">
                Editar perfil
              </Link>
            </div>
            {large && user.display_name && <p className="profile-username">@{user.username}</p>}
            {large && user.bio && <p className="profile-bio">{user.bio}</p>}
          </div>
        </div>
        <dl className="profile-stats">
          {stats.map((stat) => (
            <div key={stat.label} className="profile-stat">
              <dd>
                <Link to={stat.to}>{stat.value.toLocaleString('pt-BR')}</Link>
              </dd>
              <dt>{stat.label}</dt>
            </div>
          ))}
        </dl>
      </header>

      <nav className="profile-nav" aria-label="Seu perfil">
        {TABS.map((tab) => (
          <NavLink key={tab.to} to={tab.to} end>
            {tab.label}
          </NavLink>
        ))}
      </nav>
    </>
  )
}

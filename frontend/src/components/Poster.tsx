import { Link } from 'react-router'
import { imageUrl } from '../api'
import { starsText } from '../format'
import { HeartIcon } from './icons'

const SIZES = { sm: 'w92', md: 'w342', lg: 'w500' } as const

interface PosterProps {
  tmdbId: number
  title: string
  year?: number | null
  posterPath?: string | null
  size?: keyof typeof SIZES
  link?: boolean
}

export function Poster({ tmdbId, title, year, posterPath, size = 'md', link = true }: PosterProps) {
  const src = imageUrl(posterPath, SIZES[size])
  const label = year ? `${title} (${year})` : title
  const content = src ? (
    <img src={src} alt={label} loading="lazy" />
  ) : (
    <span className="poster-empty">{title}</span>
  )

  if (!link) return <div className={`poster poster--${size}`}>{content}</div>
  return (
    <Link to={`/filme/${tmdbId}`} className={`poster poster--${size}`} title={label}>
      {content}
    </Link>
  )
}

interface PosterCardProps extends PosterProps {
  rating?: number | null
  liked?: boolean
}

/** Pôster com a nota e o coração logo abaixo, como nas grades de atividade. */
export function PosterCard({ rating, liked, ...poster }: PosterCardProps) {
  const hasMeta = Boolean(rating) || liked
  return (
    <div className="poster-card">
      <Poster {...poster} />
      {hasMeta && (
        <p className="poster-meta">
          {rating ? <span className="rating rating--muted">{starsText(rating)}</span> : null}
          {liked && <HeartIcon size={11} className="like-icon" />}
        </p>
      )}
    </div>
  )
}

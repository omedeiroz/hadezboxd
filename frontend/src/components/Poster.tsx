import { Link } from 'react-router'
import { imageUrl } from '../api'
import { starsText } from '../format'
import { HeartIcon } from './icons'
import { LikeButton } from './LikeButton'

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
  /** Quando presente, mostra um coração sobre o pôster para curtir sem abrir o filme. */
  onLikeChange?: (liked: boolean) => void
  likeBusy?: boolean
}

/** Pôster com a nota e o coração logo abaixo, como nas grades de atividade. */
export function PosterCard({ rating, liked, onLikeChange, likeBusy, ...poster }: PosterCardProps) {
  const hasMeta = Boolean(rating) || liked
  return (
    <div className="poster-card">
      <div className="poster-card-frame">
        <Poster {...poster} />
        {onLikeChange && (
          <div className="poster-actions">
            <LikeButton
              liked={Boolean(liked)}
              onChange={onLikeChange}
              disabled={likeBusy}
              size={18}
              label={`Curtir ${poster.title}`}
            />
          </div>
        )}
      </div>
      {hasMeta && (
        <p className="poster-meta">
          {rating ? <span className="rating rating--muted">{starsText(rating)}</span> : null}
          {liked && <HeartIcon size={11} className="like-icon" />}
        </p>
      )}
    </div>
  )
}

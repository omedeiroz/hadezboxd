import { HeartIcon } from './icons'

interface LikeButtonProps {
  liked: boolean
  onChange: (liked: boolean) => void
  disabled?: boolean
  size?: number
  /** Nome acessível; útil em listas, onde "Curtir" sozinho não diz qual filme. */
  label?: string
  className?: string
}

export function LikeButton({ liked, onChange, disabled = false, size = 28, label, className }: LikeButtonProps) {
  return (
    <button
      type="button"
      className={`like-button${liked ? ' is-liked' : ''}${className ? ` ${className}` : ''}`}
      aria-pressed={liked}
      aria-label={label ?? 'Curtir'}
      title={liked ? 'Descurtir' : 'Curtir'}
      onClick={() => onChange(!liked)}
      disabled={disabled}
    >
      <HeartIcon size={size} />
    </button>
  )
}

import { HeartIcon } from './icons'

interface LikeButtonProps {
  liked: boolean
  onChange: (liked: boolean) => void
  disabled?: boolean
  size?: number
}

export function LikeButton({ liked, onChange, disabled = false, size = 28 }: LikeButtonProps) {
  return (
    <button
      type="button"
      className={`like-button${liked ? ' is-liked' : ''}`}
      aria-pressed={liked}
      aria-label="Curtir"
      title={liked ? 'Descurtir' : 'Curtir'}
      onClick={() => onChange(!liked)}
      disabled={disabled}
    >
      <HeartIcon size={size} />
    </button>
  )
}

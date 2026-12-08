import { useRef, useState, type KeyboardEvent } from 'react'
import { ratingLabel } from '../format'

interface StarInputProps {
  value: number | null
  onChange: (value: number | null) => void
  label?: string
  disabled?: boolean
}

/** Cinco estrelas com meia estrela: clique na metade esquerda vale ½. */
export function StarInput({ value, onChange, label = 'Nota', disabled = false }: StarInputProps) {
  const trackRef = useRef<HTMLDivElement>(null)
  const [hover, setHover] = useState<number | null>(null)
  const shown = hover ?? value ?? 0

  function valueAt(clientX: number): number {
    const rect = trackRef.current!.getBoundingClientRect()
    const halves = Math.floor(((clientX - rect.left) / rect.width) * 10) + 1
    return Math.min(10, Math.max(1, halves)) / 2
  }

  function change(next: number | null) {
    if (!disabled) onChange(next)
  }

  function onKeyDown(event: KeyboardEvent) {
    const current = value ?? 0
    let next: number | null | undefined
    switch (event.key) {
      case 'ArrowRight':
      case 'ArrowUp':
        next = Math.min(5, current + 0.5)
        break
      case 'ArrowLeft':
      case 'ArrowDown':
        next = current - 0.5 <= 0 ? null : current - 0.5
        break
      case 'Home':
        next = 0.5
        break
      case 'End':
        next = 5
        break
      case 'Delete':
      case 'Backspace':
      case '0':
        next = null
        break
      default: {
        const digit = Number(event.key)
        if (digit >= 1 && digit <= 5) next = digit
      }
    }
    if (next !== undefined) {
      event.preventDefault()
      change(next)
    }
  }

  return (
    <div className={`star-input${disabled ? ' is-disabled' : ''}`}>
      {value ? (
        <button
          type="button"
          className="star-clear"
          onClick={() => change(null)}
          disabled={disabled}
          aria-label="Remover nota"
          title="Remover nota"
        >
          ×
        </button>
      ) : null}
      <div
        ref={trackRef}
        className={`stars-track${hover !== null ? ' is-hovering' : ''}`}
        role="slider"
        tabIndex={disabled ? -1 : 0}
        aria-label={label}
        aria-valuemin={0}
        aria-valuemax={5}
        aria-valuenow={value ?? 0}
        aria-valuetext={value ? ratingLabel(value) : 'Sem nota'}
        aria-disabled={disabled || undefined}
        onMouseMove={(e) => !disabled && setHover(valueAt(e.clientX))}
        onMouseLeave={() => setHover(null)}
        onClick={(e) => {
          const clicked = valueAt(e.clientX)
          setHover(null)
          change(clicked === value ? null : clicked)
        }}
        onKeyDown={onKeyDown}
      >
        {[1, 2, 3, 4, 5].map((i) => {
          const fill = shown >= i ? 100 : shown >= i - 0.5 ? 50 : 0
          return (
            <span key={i} className="star" aria-hidden="true">
              ★
              <span className="star-fill" style={{ width: `${fill}%` }}>
                <span>★</span>
              </span>
            </span>
          )
        })}
      </div>
    </div>
  )
}

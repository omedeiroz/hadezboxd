/** Logo do Hadezbox: três círculos (laranja, verde, azul) com um rolo de filme. */
export function LogoMark({ size = 40, className }: { size?: number; className?: string }) {
  const holes = [-90, -18, 54, 126, 198].map((deg) => {
    const rad = (deg * Math.PI) / 180
    return { cx: 30 + 12.5 * Math.cos(rad), cy: 52 + 12.5 * Math.sin(rad) }
  })
  return (
    <svg
      width={size * 1.5}
      height={size}
      viewBox="0 0 120 80"
      className={className}
      aria-hidden="true"
      focusable="false"
    >
      <circle cx="32" cy="29" r="23" fill="#f26b21" />
      <circle cx="56" cy="27" r="23" fill="#4cbb47" opacity="0.88" />
      <circle cx="80" cy="29" r="23" fill="#2f9fe0" opacity="0.88" />
      {/* Fita de filme saindo do rolo */}
      <path d="M34 74 Q72 78 104 54" fill="none" stroke="#5d6166" strokeWidth="11" strokeLinecap="round" />
      <path
        d="M40 74.5 Q72 77.5 100 57"
        fill="none"
        stroke="#1c1f22"
        strokeWidth="5"
        strokeDasharray="4 3"
      />
      {/* Rolo */}
      <circle cx="30" cy="52" r="22" fill="#efe9dc" />
      {holes.map((h, i) => (
        <circle key={i} cx={h.cx} cy={h.cy} r="5.2" fill="#14181c" />
      ))}
      <circle cx="30" cy="52" r="2.6" fill="#14181c" />
    </svg>
  )
}

export function Logo({ size = 34, tagline = false }: { size?: number; tagline?: boolean }) {
  return (
    <span className="brand">
      <LogoMark size={size} className="brand-mark" />
      <span className="brand-text">
        <span className="brand-word" style={{ fontSize: size * 0.82 }}>
          hadez<span className="brand-box">box</span>
        </span>
        {tagline && <span className="brand-tagline">Registre • Descubra • Assista</span>}
      </span>
    </span>
  )
}

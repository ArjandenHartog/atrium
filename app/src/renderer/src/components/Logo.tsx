/** Two nested arches: the open hall that every conversation enters. */
export function Logo({ size = 32 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
      <rect width="64" height="64" rx="17" fill="#4F46E5" />
      <path
        d="M16 49V31a16 16 0 0 1 32 0v18M27 49V33a5 5 0 0 1 10 0v16"
        fill="none"
        stroke="#fff"
        strokeWidth="5"
        strokeLinecap="round"
      />
    </svg>
  )
}

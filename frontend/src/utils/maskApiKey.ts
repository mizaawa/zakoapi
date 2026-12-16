// Mask an API key for display: reveals first 6 + last 4; short keys (≤12) show `first 4 + ***`.
export function maskApiKey(key: string): string {
  if (!key) return ''
  if (key.length <= 12) return `${key.slice(0, 4)}***`
  return `${key.slice(0, 6)}...${key.slice(-4)}`
}

// New servers return a masked suffix; never reveal more on a rolling upgrade.
export function adminApiKeyLabel(key: string, id: number): string {
  if (key && (/^\*{4}.{4}$/.test(key) || key.length >= 12)) return `****${key.slice(-4)}`
  return `#${id}`
}

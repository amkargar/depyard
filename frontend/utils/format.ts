export function formatBytes(bytes: number | undefined | null): string {
  if (!bytes || bytes <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let v = bytes
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v < 10 && i > 0 ? v.toFixed(1) : Math.round(v)} ${units[i]}`
}

export function formatPercent(ratio: number | undefined | null): string {
  if (!ratio || ratio <= 0) return '0%'
  return `${(ratio * 100).toFixed(1)}%`
}

export function formatDate(iso: string | undefined | null): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

export function formatDateTime(iso: string | undefined | null): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function formatRelative(iso: string | undefined | null): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  const diffSec = Math.floor((Date.now() - d.getTime()) / 1000)
  if (diffSec < 60) return 'just now'
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)}m ago`
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)}h ago`
  if (diffSec < 86400 * 30) return `${Math.floor(diffSec / 86400)}d ago`
  return formatDate(iso)
}

export async function copyText(text: string): Promise<boolean> {
  if (typeof window === 'undefined' || typeof document === 'undefined') return false

  try {
    if (window.navigator.clipboard?.writeText) {
      await window.navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // Plain HTTP deployments and denied Clipboard API permissions still need
    // the synchronous copy path, invoked from the user's original click.
  }

  const focused = document.activeElement
  const selection = window.getSelection()
  const ranges = selection
    ? Array.from({ length: selection.rangeCount }, (_, i) => selection.getRangeAt(i).cloneRange())
    : []
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.readOnly = true
  textarea.tabIndex = -1
  textarea.setAttribute('aria-hidden', 'true')
  textarea.className = 'fixed start-0 top-0 opacity-0 pointer-events-none'
  let copied = false
  try {
    document.body.append(textarea)
    textarea.select()
    textarea.setSelectionRange(0, text.length)
    copied = document.execCommand('copy')
  } catch {
    copied = false
  } finally {
    textarea.remove()
    if (focused instanceof HTMLElement) focused.focus({ preventScroll: true })
    if (selection) {
      selection.removeAllRanges()
      for (const range of ranges) selection.addRange(range)
    }
  }

  if (!copied) {
    window.dispatchEvent(new CustomEvent('depyard:copy-failed', { detail: { text } }))
  }
  return copied
}

/**
 * Encodes an artifact path for use inside a URL path segment while keeping the
 * "/" separators literal.
 *
 * encodeURIComponent() encodes "/" as "%2F", which browsers decode back into a
 * real slash before the router sees it. That turns a single logical segment
 * into several and breaks routing for hierarchical identifiers such as Go
 * module paths ("github.com/pkg/errors"). Encoding each segment separately
 * keeps the hierarchy intact while still escaping characters that are unsafe
 * in a path (spaces, "#", "?", "%", ...).
 */
export function encodePathSegments(path: string): string {
  return String(path)
    .split('/')
    .map((segment) => encodeURIComponent(segment))
    .join('/')
}

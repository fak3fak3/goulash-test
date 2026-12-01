export function sortLists<T extends { id: number }>(lists: T[], counts: Record<number, number>) {
  return lists.toSorted((a, b) => Number(!!counts[b.id]) - Number(!!counts[a.id]))
}

export function readSince(id: number) {
  try {
    const saved = localStorage.getItem(`goulash:list-updates:v1:${id}`)
    if (saved && Number.isFinite(Date.parse(saved))) return saved
  } catch { /* Storage can be disabled. */ }
  return new Date(Date.now() - 7 * 86400_000).toISOString()
}

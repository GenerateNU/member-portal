import { useEffect, useRef, type RefObject } from 'react'

const DEFAULT_PRELOAD_MARGIN = '400px 0px'

export function useLoadMoreOnScroll<T extends Element>(
  canLoadMore: boolean,
  loadMore: () => unknown,
  preloadMargin: string = DEFAULT_PRELOAD_MARGIN,
): RefObject<T | null> {
  const listEndRef = useRef<T>(null)

  useEffect(() => {
    const listEnd = listEndRef.current
    if (!listEnd || !canLoadMore) return

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) loadMore()
      },
      { rootMargin: preloadMargin },
    )
    observer.observe(listEnd)
    return () => observer.disconnect()
  }, [canLoadMore, loadMore, preloadMargin])

  return listEndRef
}

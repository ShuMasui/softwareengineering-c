import { useCallback, useEffect, useRef, useState } from 'react'

export type Resource<T> =
  | { state: 'loading' }
  | { state: 'error'; error: unknown }
  | { state: 'ready'; data: T }

/**
 * 一覧などの取得。読込中・失敗・成功を区別する。
 * 画面を離れる・条件が変わるときは、前の要求を中止し、遅れて届いた応答は捨てる（別の画面のデータが混ざらない）。
 */
export function useResource<T>(fetcher: (signal: AbortSignal) => Promise<T>, deps: unknown[]): Resource<T> & { reload: () => void; refresh: () => void } {
  const [res, setRes] = useState<Resource<T>>({ state: 'loading' })
  const [tick, setTick] = useState(0)
  const quiet = useRef(false)
  const reload = useCallback(() => setTick((n) => n + 1), [])
  /** 自動更新用。表示中のデータを消さずに取り直す（失敗しても前のデータを残す）。 */
  const refresh = useCallback(() => {
    quiet.current = true
    setTick((n) => n + 1)
  }, [])

  useEffect(() => {
    const ctl = new AbortController()
    const silent = quiet.current
    quiet.current = false
    if (!silent) setRes({ state: 'loading' })
    fetcher(ctl.signal).then(
      (data) => {
        if (!ctl.signal.aborted) setRes({ state: 'ready', data })
      },
      (error) => {
        if (!ctl.signal.aborted && !silent) setRes({ state: 'error', error })
      },
    )
    return () => ctl.abort()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, tick])

  return { ...res, reload, refresh }
}

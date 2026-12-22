import type { ReactNode } from 'react'
import { ApiError, errorText } from '../api/client'
import type { Resource } from '../auth/useResource'
import { ForbiddenView } from './ForbiddenView'

interface Props<T> {
  resource: Resource<T> & { reload: () => void }
  /** 空かどうか。空なら emptyText を出す。 */
  isEmpty?: (data: T) => boolean
  emptyText?: string
  children: (data: T) => ReactNode
}

/**
 * 一覧の4状態（読込中・空・成功・失敗）を区別して描画する。
 * 403 は対象のデータを出さずに権限エラーを表示する。
 */
export function ResourceView<T>({ resource, isEmpty, emptyText = '該当するデータがありません', children }: Props<T>) {
  if (resource.state === 'loading') return <p className="my-4 text-sm text-gray-600" role="status">読み込み中…</p>
  if (resource.state === 'error') {
    if (resource.error instanceof ApiError && resource.error.status === 403) return <ForbiddenView />
    return (
      <div role="alert" className="my-4 rounded border border-red-500 bg-red-50 px-3 py-2 text-sm text-red-900">
        {errorText(resource.error)}{' '}
        <button className="ml-2 rounded border border-gray-500 bg-white px-2 py-0.5" onClick={resource.reload}>
          再読み込み
        </button>
      </div>
    )
  }
  if (isEmpty?.(resource.data)) return <p className="my-4 text-sm text-gray-700">{emptyText}</p>
  return <>{children(resource.data)}</>
}

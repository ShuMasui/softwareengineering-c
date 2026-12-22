import { Navigate, Outlet, useLocation } from 'react-router'
import { useAuth } from '../auth/AuthContext'
import type { Role } from '../api/types'
import { ForbiddenView } from './ForbiddenView'

export function homeOf(role: Role): string {
  return role === 'teacher' ? '/teacher' : '/student'
}

/**
 * 役割ごとの保護。
 * - 初期化中は何も描画しない（保護画面のちらつき・先読みを防ぐ）。
 * - 未サインインならサインインへ。役割が違えば、画面のデータを取る前に権限エラーを出す。
 */
export function RequireRole({ role }: { role: Role }) {
  const { state } = useAuth()
  const location = useLocation()
  if (state.status === 'loading') return <p className="p-6 text-sm text-gray-600" role="status">読み込み中…</p>
  if (state.status === 'anonymous') return <Navigate to="/signin" replace state={{ from: location.pathname }} />
  if (state.me.role !== role) return <ForbiddenView homePath={homeOf(state.me.role)} />
  return <Outlet />
}

import type { ReactNode } from 'react'
import { errorText } from '../api/client'

export const inputCls = 'mt-1 block w-full rounded border border-gray-400 px-2 py-1'

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="mb-3 block text-sm">
      {label}
      {children}
    </label>
  )
}

/** 送信の失敗を出す。台帳のIDがあれば台帳の文言（{0}を含むものはサーバの文言）。 */
export function FormError({ error }: { error: unknown }) {
  if (error == null) return null
  return (
    <div role="alert" className="mb-3 rounded border border-red-500 bg-red-50 px-3 py-2 text-sm text-red-900">
      {errorText(error)}
    </div>
  )
}

export const primaryBtn = 'rounded bg-blue-700 px-4 py-1.5 text-sm text-white disabled:opacity-50'
export const subBtn = 'rounded border border-gray-500 bg-white px-3 py-1 text-sm disabled:opacity-50'

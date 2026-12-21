import type { ReactNode } from 'react'

/** 画面の枠。画面ID・タイトル・説明を出す。中身は画面ごとの実装（W2 以降）で足す。 */
export function ScreenFrame({ id, title, children }: { id: string; title: string; children?: ReactNode }) {
  return (
    <div className="mx-auto max-w-4xl p-4 sm:p-6">
      <h2 className="text-xl font-bold">{title}</h2>
      <div className="mb-3 text-xs text-gray-600">{id}</div>
      {children}
    </div>
  )
}

export function NotImplemented({ phase }: { phase: string }) {
  return (
    <p className="my-4 rounded border border-dashed border-gray-400 bg-white p-4 text-sm text-gray-700">
      この画面は枠だけです（{phase} で実装します）。
    </p>
  )
}

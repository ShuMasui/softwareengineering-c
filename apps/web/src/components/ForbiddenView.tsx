import { Link } from 'react-router'
import { MessageBox } from './MessageBox'

/** 権限のない画面。SYSCOMMON_E000101 を表示する。取得済みのデータは出さない。 */
export function ForbiddenView({ homePath }: { homePath?: string }) {
  return (
    <div className="mx-auto max-w-3xl p-6">
      <h2 className="text-xl font-bold">権限がありません</h2>
      <MessageBox id="SYSCOMMON_E000101" />
      {homePath && (
        <Link className="text-blue-700 underline" to={homePath}>
          ホームへ戻る
        </Link>
      )}
    </div>
  )
}

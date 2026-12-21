import { formatMessage, messageLevel, type MessageId } from '../catalog/messages'

const STYLE = {
  error: 'bg-red-50 border-red-500 text-red-900',
  warning: 'bg-yellow-50 border-yellow-500 text-yellow-900',
  info: 'bg-blue-50 border-blue-500 text-blue-900',
} as const

/** メッセージ台帳のIDで文言を出す。IDも併記する（問い合わせのとき伝えやすい）。 */
export function MessageBox({ id, args = [] }: { id: MessageId; args?: (string | number)[] }) {
  return (
    <div role={messageLevel(id) === 'error' ? 'alert' : 'status'} className={`my-3 rounded border px-3 py-2 text-sm ${STYLE[messageLevel(id)]}`}>
      {formatMessage(id, ...args)} <small className="text-gray-600">（{id}）</small>
    </div>
  )
}

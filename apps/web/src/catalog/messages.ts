// メッセージ台帳（docs/engineering/catalog/messages.md）。文言は ID で参照し、コードに直接書かない。
// {0} {1} は、実行時に値を差し込む場所。

// ID と文言の本体は catalog.gen.ts（tools/catalogen が台帳から作る）。
import { MESSAGES, type MessageId } from './catalog.gen'

export { MESSAGES, type MessageId }

export function isMessageId(id: unknown): id is MessageId {
  return typeof id === 'string' && id in MESSAGES
}

/** 台帳の文言に値を差し込む。 */
export function formatMessage(id: MessageId, ...args: (string | number)[]): string {
  return args.reduce<string>((text, a, i) => text.replaceAll(`{${i}}`, String(a)), MESSAGES[id])
}

/** メッセージIDのレベル（E=エラー、W=警告、I=情報）。 */
export function messageLevel(id: MessageId): 'error' | 'warning' | 'info' {
  const level = id.split('_').at(-1)?.[0]
  return level === 'E' ? 'error' : level === 'W' ? 'warning' : 'info'
}

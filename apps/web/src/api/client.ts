// 通信層。Cookie を送り、更新系には X-CSRF-Token を付ける（N-08）。
// 開発中だけ、仮認証の X-Dev-User を付ける（N-07。本番のビルドでは付けない）。
import { isMessageId, MESSAGES, type MessageId } from '../catalog/messages'

export const DEV_USER_KEY = 'devUser'
/** CSRF トークンを入れる Cookie の名前（仮。backend が発行する名前と合わせる。FE-003）。 */
export const CSRF_COOKIE = 'csrf_token'

/** API のエラー。status は HTTP の状態、messageId は台帳のID（401 にはない）。 */
export class ApiError extends Error {
  readonly status: number
  readonly messageId?: string
  /** エラー応答の本文そのもの（名簿取込の422は、行ごとの結果をここに持つ）。 */
  readonly body?: unknown
  constructor(status: number, messageId?: string, message?: string, body?: unknown) {
    super(message ?? `HTTP ${status}`)
    this.name = 'ApiError'
    this.status = status
    this.messageId = messageId
    this.body = body
  }
}

type Listener = () => void
const unauthorizedListeners = new Set<Listener>()

/** 401（未サインイン・セッション失効）を受けたときに呼ばれる。自動更新を止めてサインインへ戻すのに使う。 */
export function onUnauthorized(fn: Listener): () => void {
  unauthorizedListeners.add(fn)
  return () => unauthorizedListeners.delete(fn)
}

function readCookie(name: string): string | undefined {
  return document.cookie
    .split('; ')
    .find((c) => c.startsWith(name + '='))
    ?.slice(name.length + 1)
}

export interface RequestOptions {
  body?: unknown
  /** ファイルの送信（multipart）。Content-Type はブラウザが境界つきで付ける。 */
  form?: FormData
  signal?: AbortSignal
  /** true のとき、401 でも onUnauthorized を呼ばない（起動時の getMe など、未サインインが普通の呼び出し）。 */
  quiet401?: boolean
}

export async function request<T>(method: string, path: string, opts: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (opts.body !== undefined && !opts.form) headers['Content-Type'] = 'application/json'
  if (method !== 'GET') {
    const csrf = readCookie(CSRF_COOKIE)
    if (csrf) headers['X-CSRF-Token'] = decodeURIComponent(csrf)
  }
  if (import.meta.env.DEV) {
    const dev = sessionStorage.getItem(DEV_USER_KEY)
    if (dev) headers['X-Dev-User'] = dev
  }

  const res = await fetch(path, {
    method,
    headers,
    credentials: 'include',
    body: opts.form ?? (opts.body === undefined ? undefined : JSON.stringify(opts.body)),
    signal: opts.signal,
  })

  if (res.status === 204) return undefined as T
  let json: unknown
  try {
    json = await res.json()
  } catch {
    json = undefined
  }
  if (!res.ok) {
    const e = (json ?? {}) as { messageId?: string; message?: string }
    const err = new ApiError(res.status, e.messageId, e.message, json)
    if (res.status === 401 && !opts.quiet401) unauthorizedListeners.forEach((fn) => fn())
    throw err
  }
  return json as T
}

export const get = <T>(path: string, opts?: RequestOptions) => request<T>('GET', path, opts)
export const post = <T>(path: string, body?: unknown, opts?: RequestOptions) => request<T>('POST', path, { ...opts, body })
export const put = <T>(path: string, body?: unknown, opts?: RequestOptions) => request<T>('PUT', path, { ...opts, body })

/** 利用者に見せるエラーの文言。台帳のIDがあれば台帳の文言（{0} を含むものはサーバの文言）を使う。 */
export function errorText(e: unknown): string {
  if (e instanceof ApiError) {
    if (isMessageId(e.messageId) && !MESSAGES[e.messageId as MessageId].includes('{')) return MESSAGES[e.messageId as MessageId]
    if (e.message && !/^HTTP \d+$/.test(e.message)) return e.message
    if (e.status === 401) return 'サインインしてください'
    return '通信に失敗しました。時間をおいて、もう一度お試しください'
  }
  return '通信に失敗しました。時間をおいて、もう一度お試しください'
}

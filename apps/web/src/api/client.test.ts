import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, CSRF_COOKIE, errorText, get, post } from './client'
import { mockApi } from '../test/helpers'

afterEach(() => {
  vi.unstubAllGlobals()
  document.cookie = `${CSRF_COOKIE}=; max-age=0`
})

describe('通信層', () => {
  it('Cookie を送り、更新系だけ X-CSRF-Token を付ける', async () => {
    document.cookie = `${CSRF_COOKIE}=tok%2B1`
    const api = mockApi({ 'GET /x': { body: {} }, 'POST /x': { status: 204 } })
    await get('/x')
    await post('/x', { a: 1 })
    const [g, p] = api.calls
    expect(g.init.credentials).toBe('include')
    expect((g.init.headers as Record<string, string>)['X-CSRF-Token']).toBeUndefined()
    expect((p.init.headers as Record<string, string>)['X-CSRF-Token']).toBe('tok+1')
    expect(p.init.body).toBe('{"a":1}')
  })

  it('エラー本文から messageId と文言を読む。401 には messageId がない', async () => {
    mockApi({ 'GET /a': { status: 409, body: { messageId: 'A_S0004_E000002', message: 'x' } }, 'GET /b': { status: 401 } })
    const e = await get('/a').catch((x) => x)
    expect(e).toBeInstanceOf(ApiError)
    expect(e).toMatchObject({ status: 409, messageId: 'A_S0004_E000002' })
    const e2 = await get('/b').catch((x) => x)
    expect(e2).toMatchObject({ status: 401, messageId: undefined })
  })

  it('エラー文言は台帳の文言を使い、{0} を含むものはサーバの文言を使う', () => {
    expect(errorText(new ApiError(409, 'A_S0004_E000002', 'サーバの文言'))).toBe('他の人が先に更新しました。画面を開き直してください')
    expect(errorText(new ApiError(422, 'SYSCOMMON_E000102', '入力内容に誤りがあります：氏名を入力してください'))).toBe('入力内容に誤りがあります：氏名を入力してください')
    expect(errorText(new ApiError(500))).toContain('通信に失敗しました')
    expect(errorText(new TypeError('Failed to fetch'))).toContain('通信に失敗しました')
  })
})

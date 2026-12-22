import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { StatusBadge } from '../components/StatusBadge'
import { ATTENDANCE_STATUS_LABEL, attendanceStatusLabel } from './codes'
import { MESSAGES, formatMessage, messageLevel, type MessageId } from './messages'

describe('台帳', () => {
  it('メッセージの {0} {1} に値を差し込む', () => {
    expect(formatMessage('A_S0001_I000001', '青木 一郎', '出席')).toBe('青木 一郎さん　出席')
    expect(formatMessage('A_F0001_E000001', 3, '学籍番号がありません')).toBe('名簿の3行目：学籍番号がありません')
    expect(formatMessage('A_S0004_E000001')).toBe('修正理由を入力してください')
  })

  it('メッセージのレベルは ID から決まる', () => {
    expect(messageLevel('SYSCOMMON_E000101')).toBe('error')
    expect(messageLevel('A_F0002_W000001')).toBe('warning')
    expect(messageLevel('A_S0001_I000002')).toBe('info')
    for (const id of Object.keys(MESSAGES) as MessageId[]) expect(messageLevel(id)).toMatch(/error|warning|info/)
  })

  it('出欠区分の名前は台帳のとおり', () => {
    expect(ATTENDANCE_STATUS_LABEL).toEqual({ 10: '出席', 20: '遅刻', 30: '早退', 40: '欠課', 50: '公欠' })
  })

  it('未申告（null）を欠課として表示しない。色と日本語を併記する', () => {
    expect(attendanceStatusLabel(null)).toBe('未申告')
    render(
      <>
        <StatusBadge status={null} />
        <StatusBadge status={40} />
        <StatusBadge status={50} />
      </>,
    )
    expect(screen.getByText('未申告')).toBeInTheDocument()
    expect(screen.getByText('欠課')).toBeInTheDocument()
    expect(screen.getByText('公欠')).toBeInTheDocument()
  })
})

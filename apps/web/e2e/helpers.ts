import { expect, type Page, type TestInfo } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

/** backend の internal/seed と同じ固定の利用者。 */
export const USER = {
  studentA: '学生A',
  studentB: '学生B',
  teacherA: '教員A（データベースの担当）',
  teacherB: '教員B（データベースの担当）',
  teacherC: '教員C（担当授業なし）',
} as const

export async function signInAs(page: Page, label: string) {
  await page.goto('/signin')
  await page.getByRole('button', { name: label }).click()
}

/** 報告書のエビデンス用に画面を保存する（e2e-results/evidence/<項目ID>.png）。 */
export async function evidence(page: Page, id: string, testInfo: TestInfo) {
  const dir = join('e2e-results', 'evidence')
  mkdirSync(dir, { recursive: true })
  const suffix = testInfo.project.name.startsWith('スマホ') ? '-mobile' : ''
  await page.screenshot({ path: join(dir, `${id}${suffix}.png`), fullPage: true })
}

export { expect }

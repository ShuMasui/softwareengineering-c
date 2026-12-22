import { USER, evidence, expect, signInAs } from './helpers'
import { test } from '@playwright/test'

test('IT-UI-13 スマホ幅でも、学生ホームの表が横にはみ出さず、操作できる', async ({ page }, info) => {
  await signInAs(page, USER.studentA)
  await expect(page.getByRole('heading', { name: '受講授業' })).toBeVisible()
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(0)
  await expect(page.getByRole('button', { name: 'サインアウト' })).toBeVisible()
  await evidence(page, 'IT-UI-13', info)
})

test('IT-UI-14 スマホ幅でも、教員ホームの一覧が横にはみ出さない', async ({ page }, info) => {
  await signInAs(page, USER.teacherA)
  await expect(page.getByRole('heading', { name: '教員ホーム' })).toBeVisible()
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(0)
  await evidence(page, 'IT-UI-14', info)
})

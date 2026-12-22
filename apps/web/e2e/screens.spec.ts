// 画面の結合テスト（フロント＋バック＋DynamoDB Local）。項目ID（IT-UI-xx）は docs/testing/integration-tests.md と対応する。
import { USER, evidence, expect, signInAs } from './helpers'
import { test } from '@playwright/test'

test.describe('サインインと直リンク', () => {
  test('IT-UI-01 未サインインで教員の画面を直接開くと、サインイン画面になる', async ({ page }, info) => {
    await page.goto('/teacher')
    await expect(page.getByRole('heading', { name: 'サインイン', exact: true })).toBeVisible()
    await expect(page).toHaveURL(/\/signin$/)
    await evidence(page, 'IT-UI-01', info)
  })

  test('IT-UI-02 学生Aでサインインすると、学生ホームに受講授業と欠課時数が出る', async ({ page }, info) => {
    await signInAs(page, USER.studentA)
    await expect(page.getByRole('heading', { name: '受講授業' })).toBeVisible()
    const row = page.getByRole('row', { name: /データベース/ })
    await expect(row).toContainText('0') // 欠課時数
    await expect(row).toContainText('10') // 上限
    await expect(row).toContainText('10 時間') // 上限までの残り
    await expect(page.getByText('学生A（学生）')).toBeVisible()
    await evidence(page, 'IT-UI-02', info)
  })

  test('IT-UI-03 学生が教員の画面を直接開くと、権限エラーになる', async ({ page }, info) => {
    await signInAs(page, USER.studentA)
    await expect(page.getByRole('heading', { name: '受講授業' })).toBeVisible()
    await page.goto('/teacher/students')
    await expect(page.getByRole('heading', { name: '権限がありません' })).toBeVisible()
    await expect(page.getByText('この画面を表示する権限がありません')).toBeVisible()
    await expect(page.getByText('SYSCOMMON_E000101')).toBeVisible()
    await evidence(page, 'IT-UI-03', info)
  })

  test('IT-UI-04 教員Aでサインインすると、教員ホームに担当授業が出る', async ({ page }, info) => {
    await signInAs(page, USER.teacherA)
    await expect(page.getByRole('heading', { name: '教員ホーム' })).toBeVisible()
    await expect(page.getByText(/データベース（3-201）/)).toBeVisible()
    await expect(page.getByText('今日の授業回はありません')).toBeVisible()
    await expect(page.getByText('教員A（教員）')).toBeVisible()
    await evidence(page, 'IT-UI-04', info)
  })

  test('IT-UI-05 担当授業のない教員Cは、空の一覧が出る', async ({ page }, info) => {
    await signInAs(page, USER.teacherC)
    await expect(page.getByText('担当している授業がありません')).toBeVisible()
    await expect(page.getByText(/データベース/)).toHaveCount(0)
    await evidence(page, 'IT-UI-05', info)
  })

  test('IT-UI-06 教員が学生の画面を直接開くと、権限エラーになる', async ({ page }, info) => {
    await signInAs(page, USER.teacherA)
    await expect(page.getByRole('heading', { name: '教員ホーム' })).toBeVisible()
    await page.goto('/student')
    await expect(page.getByText('この画面を表示する権限がありません')).toBeVisible()
    await expect(page.getByRole('link', { name: 'ホームへ戻る' })).toHaveAttribute('href', '/teacher')
    await evidence(page, 'IT-UI-06', info)
  })
})

test.describe('サインアウトと再サインイン', () => {
  test('IT-UI-07 学生Aから教員Aに切り替えても、権限エラーを出さず教員ホームへ移る', async ({ page }, info) => {
    await signInAs(page, USER.studentA)
    await expect(page.getByRole('heading', { name: '受講授業' })).toBeVisible()
    await page.getByRole('button', { name: 'サインアウト' }).click()
    await expect(page.getByRole('heading', { name: 'サインイン', exact: true })).toBeVisible()
    await page.getByRole('button', { name: USER.teacherA }).click()
    await expect(page.getByRole('heading', { name: '教員ホーム' })).toBeVisible()
    await expect(page.getByText('この画面を表示する権限がありません')).toHaveCount(0)
    await evidence(page, 'IT-UI-07', info)
  })

  test('IT-UI-08 サインアウトすると、前の利用者の表示が残らず、ページを再読み込みしても戻らない', async ({ page }, info) => {
    await signInAs(page, USER.studentA)
    await expect(page.getByRole('link', { name: 'データベース' })).toBeVisible()
    await page.getByRole('button', { name: 'サインアウト' }).click()
    await expect(page.getByRole('link', { name: 'データベース' })).toHaveCount(0)
    await page.reload()
    await expect(page.getByRole('heading', { name: 'サインイン', exact: true })).toBeVisible()
    await page.goto('/student')
    await expect(page.getByRole('heading', { name: 'サインイン', exact: true })).toBeVisible()
    await evidence(page, 'IT-UI-08', info)
  })

  test('IT-UI-09 学生Bの画面に、学生Aのデータは混ざらない（本人のデータだけ）', async ({ page }, info) => {
    await signInAs(page, USER.studentB)
    await expect(page.getByRole('heading', { name: '受講授業' })).toBeVisible()
    await expect(page.getByText('学生B（学生）')).toBeVisible()
    await expect(page.getByText('学生A（学生）')).toHaveCount(0)
    await evidence(page, 'IT-UI-09', info)
  })
})

test.describe('セッション失効（401）', () => {
  test('IT-UI-10 操作中に API が 401 を返したら、サインイン画面に戻る', async ({ page }, info) => {
    await signInAs(page, USER.studentA)
    await expect(page.getByRole('heading', { name: '受講授業' })).toBeVisible()
    // 30分の失効を模して、以降の学生用 API を 401 にする。
    await page.route('**/api/v1/student/classes', (route) => route.fulfill({ status: 401, body: '{}', contentType: 'application/json' }))
    await page.getByRole('link', { name: '出欠管理' }).click() // ホームを開き直すと、一覧を取り直す
    await page.reload()
    await expect(page.getByRole('heading', { name: 'サインイン', exact: true })).toBeVisible()
    await evidence(page, 'IT-UI-10', info)
  })

  test('IT-UI-11 API が 403 を返したら、データを出さず権限エラーを出す', async ({ page }, info) => {
    await page.route('**/api/v1/student/classes', (route) =>
      route.fulfill({ status: 403, contentType: 'application/json', body: JSON.stringify({ messageId: 'SYSCOMMON_E000101', message: 'この画面を表示する権限がありません' }) }),
    )
    await signInAs(page, USER.studentA)
    await expect(page.getByText('この画面を表示する権限がありません')).toBeVisible()
    await expect(page.getByRole('table')).toHaveCount(0)
    await evidence(page, 'IT-UI-11', info)
  })
})

test.describe('教員のメニュー', () => {
  test('IT-UI-12 教員のメニューから学生・授業登録の画面へ移れる', async ({ page }, info) => {
    await signInAs(page, USER.teacherA)
    await page.getByRole('navigation', { name: '教員メニュー' }).getByRole('link', { name: '学生' }).click()
    await expect(page.getByRole('heading', { name: '学生一覧' })).toBeVisible()
    await page.getByRole('navigation', { name: '教員メニュー' }).getByRole('link', { name: '授業登録' }).click()
    await expect(page.getByRole('heading', { name: '授業登録', exact: true })).toBeVisible()
    await evidence(page, 'IT-UI-12', info)
  })
})

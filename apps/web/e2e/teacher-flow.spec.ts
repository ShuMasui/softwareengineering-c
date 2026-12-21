// 出欠の確認と修正の結合テスト（W4・W5）。ファイル名は、他の試験（学生Aの欠課時数が0であること）の後に動くようにしている。
import { USER, evidence, expect, signInAs } from './helpers'
import { test } from '@playwright/test'

test('IT-UI-15 教員が出欠を修正すると、履歴・欠課時数・学生の画面に反映される', async ({ page }, info) => {
  // 準備: 授業（データベース）に、過去の補講の回を1つ足す。受付はされていないので、出欠は全員「未申告」。
  await signInAs(page, USER.teacherA)
  await expect(page.getByRole('heading', { name: '教員ホーム' })).toBeVisible()
  const classId = (await page.getByRole('link', { name: '欠課時数' }).first().getAttribute('href'))!.split('/')[3]
  const made = await page.evaluate(async (id) => {
    const dev = sessionStorage.getItem('devUser') ?? ''
    const r = await fetch(`/api/v1/classes/${id}/sessions`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-Dev-User': dev },
      body: JSON.stringify({ startDatetime: '2026-12-01T09:00:00+09:00', endDatetime: '2026-12-01T10:30:00+09:00' }),
    })
    return { status: r.status, body: await r.json() }
  }, classId)
  expect(made.status).toBe(201)
  const sessionId: string = made.body.sessionId

  // 授業回別出欠一覧: 全員が出て、未申告は欠課ではなく「未申告」
  await page.goto(`/teacher/sessions/${sessionId}`)
  await expect(page.getByRole('heading', { name: '授業回別出欠一覧' })).toBeVisible()
  const rowA = page.getByRole('row', { name: /学生A/ })
  await expect(rowA).toContainText('未申告')
  await expect(page.getByRole('row', { name: /学生B/ })).toContainText('未申告')
  await evidence(page, 'IT-UI-15-a', info)

  // 修正: 理由なしは台帳のエラー、理由ありで欠課にする
  await rowA.getByRole('link', { name: '修正' }).click()
  await expect(page.getByRole('heading', { name: '出欠修正' })).toBeVisible()
  await page.getByLabel('出欠区分').selectOption({ label: '欠課' })
  await page.getByRole('button', { name: '修正する' }).click()
  await expect(page.getByText('修正理由を入力してください')).toBeVisible()
  await evidence(page, 'IT-UI-15-b', info)
  await page.getByLabel(/修正理由/).fill('無断欠席のため')
  await page.getByRole('button', { name: '修正する' }).click()
  await expect(page.getByRole('heading', { name: '授業回別出欠一覧' })).toBeVisible()
  await expect(page.getByRole('row', { name: /学生A/ })).toContainText('欠課')

  // 履歴が残る
  await page.getByRole('row', { name: /学生A/ }).getByRole('link', { name: '修正' }).click()
  await expect(page.getByText(/無断欠席のため/)).toBeVisible()
  await evidence(page, 'IT-UI-15-c', info)

  // 欠課時数: 欠課1回×2時間=2時間、残り8
  await page.goto(`/teacher/classes/${classId}/summary`)
  const sum = page.getByRole('row', { name: /学生A/ })
  await expect(sum).toContainText('2')
  await expect(sum).toContainText('8 時間')
  await expect(page.getByRole('row', { name: /学生B/ })).toContainText('10 時間')
  await evidence(page, 'IT-UI-15-d', info)

  // 学生Aの画面でも同じ値。学生Bの画面には混ざらない
  await page.getByRole('button', { name: 'サインアウト' }).click()
  await signInAs(page, USER.studentA)
  await page.getByRole('link', { name: 'データベース' }).click()
  await expect(page.getByRole('heading', { name: '授業別出欠記録' })).toBeVisible()
  await expect(page.getByRole('row', { name: /2026-12-01/ })).toContainText('欠課')
  await expect(page.getByText(/残り 8 時間/)).toBeVisible()
  await evidence(page, 'IT-UI-15-e', info)
})

test('IT-UI-16 他の教員が先に修正した後に古い画面から修正すると、競合のメッセージが出る', async ({ page, browser }, info) => {
  await signInAs(page, USER.teacherA)
  const classId = (await page.getByRole('link', { name: '欠課時数' }).first().getAttribute('href'))!.split('/')[3]
  const made = await page.evaluate(async (id) => {
    const dev = sessionStorage.getItem('devUser') ?? ''
    const r = await fetch(`/api/v1/classes/${id}/sessions`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-Dev-User': dev },
      body: JSON.stringify({ startDatetime: '2026-12-02T09:00:00+09:00', endDatetime: '2026-12-02T10:30:00+09:00' }),
    })
    return r.json()
  }, classId)
  const sid: string = made.sessionId
  const studentId = (await page.evaluate(async (s) => {
    const r = await fetch(`/api/v1/sessions/${s}/attendances`, { headers: { 'X-Dev-User': sessionStorage.getItem('devUser') ?? '' } })
    return (await r.json()).attendances[0].studentId
  }, sid)) as string

  // 教員Aの画面を開いたまま、教員Bが先に修正する
  await page.goto(`/teacher/sessions/${sid}/students/${studentId}`)
  await expect(page.getByRole('heading', { name: '出欠修正' })).toBeVisible()
  const other = await browser.newPage({ baseURL: info.project.use.baseURL })
  await signInAs(other, USER.teacherB)
  await other.goto(`/teacher/sessions/${sid}/students/${studentId}`)
  await other.getByLabel(/修正理由/).fill('先に修正')
  await other.getByRole('button', { name: '修正する' }).click()
  await expect(other.getByRole('heading', { name: '授業回別出欠一覧' })).toBeVisible()
  await other.close()

  await page.getByLabel('出欠区分').selectOption({ label: '遅刻' })
  await page.getByLabel(/修正理由/).fill('あとから修正')
  await page.getByRole('button', { name: '修正する' }).click()
  await expect(page.getByText('他の人が先に更新しました。画面を開き直してください')).toBeVisible()
  await evidence(page, 'IT-UI-16', info)
})

test('IT-UI-17 教員が学生を登録し、授業を登録して授業回を休講にできる', async ({ page }, info) => {
  await signInAs(page, USER.teacherA)

  // 学生登録: 重複はエラー、新規は一覧に出る（学生証は未登録）
  await page.getByRole('link', { name: '学生', exact: true }).click()
  await expect(page.getByRole('heading', { name: '学生一覧' })).toBeVisible()
  await page.getByRole('link', { name: '学生を登録する' }).click()
  await page.getByLabel('学籍番号').fill('2301')
  await page.getByLabel('氏名').fill('重複さん')
  await page.getByLabel('メールアドレス').fill('dup@example.ac.jp')
  await page.getByRole('button', { name: '登録する' }).click()
  await expect(page.getByText('この学籍番号は登録済みです')).toBeVisible()
  await evidence(page, 'IT-UI-17-a', info)
  await page.getByLabel('学籍番号').fill('2401')
  await page.getByLabel('氏名').fill('新入生')
  await page.getByLabel('メールアドレス').fill('new@example.ac.jp')
  await page.getByRole('button', { name: '登録する' }).click()
  await expect(page.getByRole('heading', { name: '学生一覧' })).toBeVisible()
  await expect(page.getByRole('row', { name: /2401/ })).toContainText('未登録')

  // 授業登録: 月曜1コマの12/7〜12/21で3回の授業回ができる
  await page.getByRole('link', { name: '授業登録' }).click()
  await page.getByLabel('科目名').fill('数学')
  await page.getByLabel('教室').fill('1-101')
  await page.getByLabel('曜日').selectOption({ label: '月' })
  await page.getByLabel('時限').selectOption({ index: 0 })
  await page.getByLabel('開始日').fill('2026-12-07')
  await page.getByLabel('終了日').fill('2026-12-21')
  await page.getByRole('button', { name: '登録する' }).click()
  await expect(page.getByRole('heading', { name: '授業回編集' })).toBeVisible()
  await expect(page.getByRole('row', { name: /2026-12-07/ })).toContainText('09:00-10:30')
  await expect(page.getByRole('row', { name: /2026-12-14/ })).toBeVisible()
  await expect(page.getByRole('row', { name: /2026-12-21/ })).toBeVisible()

  // 12/14 を休講にする
  await page.getByRole('row', { name: /2026-12-14/ }).getByRole('button', { name: '編集' }).click()
  await page.getByLabel('区分').selectOption({ label: '休講' })
  await page.getByRole('button', { name: '保存' }).click()
  await expect(page.getByRole('row', { name: /2026-12-14/ })).toContainText('休講')
  await evidence(page, 'IT-UI-17-b', info)
})

test('IT-UI-18 教員が名簿（CSV）を取り込むと、誤りは保存されず、直すと受講学生に登録される', async ({ page }, info) => {
  await signInAs(page, USER.teacherA)
  // 授業（データベース）の名簿を取り込む。学生Aは登録済み、2801は新規
  await page.getByRole('row', { name: /データベース/ }).or(page.getByRole('listitem').filter({ hasText: 'データベース' })).getByRole('link', { name: '受講学生' }).first().click()
  await expect(page.getByRole('heading', { name: '受講学生登録' })).toBeVisible()
  const csv = (s: string) => ({ name: 'roster.csv', mimeType: 'text/csv', buffer: Buffer.from(s, 'utf8') })

  // 誤りのある名簿: 保存できない
  await page.getByLabel('名簿ファイル').setInputFiles(csv('学籍番号,氏名,メールアドレス\n2301,,\n2801,名簿さん\n'))
  await page.getByRole('button', { name: '確認する' }).click()
  await expect(page.getByText(/名簿の3行目：/)).toBeVisible()
  await expect(page.getByRole('button', { name: 'この内容で保存する' })).toHaveCount(0)
  await evidence(page, 'IT-UI-18-a', info)

  // 直した名簿: 確認 → 保存
  await page.getByLabel('名簿ファイル').setInputFiles(csv('学籍番号,氏名,メールアドレス\n2301,,\n2801,名簿さん,roster801@example.ac.jp\n'))
  await page.getByRole('button', { name: '確認する' }).click()
  await expect(page.getByText('新規登録（招待メールを送ります）')).toBeVisible()
  await page.getByRole('button', { name: 'この内容で保存する' }).click()
  await expect(page.getByText(/保存しました。.*1 人に招待メールを送りました/)).toBeVisible()
  await evidence(page, 'IT-UI-18-b', info)

  // 新規の学生が一覧に出て、受講学生が増えている（授業回別出欠一覧の行数）
  await page.goto('/teacher/students')
  await expect(page.getByRole('row', { name: /2801/ })).toContainText('未登録')
})

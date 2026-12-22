// 自動生成。docs/engineering/catalog/ の台帳（messages.md・codes.md）から tools/catalogen が作る。手で直さない。台帳を直したら再生成する（cd apps/api && go run ./tools/catalogen）。

export type MessageId =
  | 'A_S0001_I000001'
  | 'A_S0001_I000002'
  | 'A_S0001_W000001'
  | 'A_S0001_E000001'
  | 'A_S0001_E000002'
  | 'A_S0001_E000003'
  | 'A_S0001_E000004'
  | 'A_S0001_E000005'
  | 'A_S0004_E000001'
  | 'A_S0004_E000002'
  | 'A_S0005_E000001'
  | 'A_S0005_E000002'
  | 'A_S0005_E000003'
  | 'A_S0006_E000001'
  | 'A_F0001_E000001'
  | 'A_F0002_W000001'
  | 'SYSCOMMON_E000101'
  | 'SYSCOMMON_E000102'

/** 台帳の文言。{0} {1} は実行時に値を差し込む場所。 */
export const MESSAGES: Record<MessageId, string> = {
  A_S0001_I000001: '{0}さん　{1}',
  A_S0001_I000002: '{0}さんは申告済みです',
  A_S0001_W000001: '読み取れませんでした。もう一度かざしてください',
  A_S0001_E000001: '登録されていない学生証です。担当の先生に申し出てください',
  A_S0001_E000002: 'この授業の受講学生ではありません',
  A_S0001_E000003: '受付が終了しています',
  A_S0001_E000004: '受付を開始できません。開始30分前から終了前までの、休講でない授業回だけ開始できます',
  A_S0001_E000005: '受付中の授業回ではありません',
  A_S0004_E000001: '修正理由を入力してください',
  A_S0004_E000002: '他の人が先に更新しました。画面を開き直してください',
  A_S0005_E000001: 'この学生証は別の学生に登録済みです',
  A_S0005_E000002: 'この学籍番号は登録済みです',
  A_S0005_E000003: 'このメールアドレスは別の利用者が使っています',
  A_S0006_E000001: '受付を開始した授業回は変更できません',
  A_F0001_E000001: '名簿の{0}行目：{1}',
  A_F0002_W000001: '書き出す出欠記録がありません',
  SYSCOMMON_E000101: 'この画面を表示する権限がありません',
  SYSCOMMON_E000102: '入力内容に誤りがあります：{0}',
}

/** ロール（ROLE） */
export type RoleCode = 'ROLE0001' | 'ROLE0002'
export const ROLE_NAMES: Record<RoleCode, string> = {
  'ROLE0001': '学生',
  'ROLE0002': '教員',
}

/** 出欠区分（attendance_status） */
export type AttendanceStatusCode = 10 | 20 | 30 | 40 | 50
export const ATTENDANCE_STATUS_NAMES: Record<AttendanceStatusCode, string> = {
  10: '出席',
  20: '遅刻',
  30: '早退',
  40: '欠課',
  50: '公欠',
}

/** 曜日区分（day_div） */
export type DayDivCode = 1 | 2 | 3 | 4 | 5
export const DAY_DIV_NAMES: Record<DayDivCode, string> = {
  1: '月',
  2: '火',
  3: '水',
  4: '木',
  5: '金',
}

/** 入力区分（input_div） */
export type InputDivCode = 1 | 2 | 3
export const INPUT_DIV_NAMES: Record<InputDivCode, string> = {
  1: 'カード',
  2: '教員修正',
  3: '自動',
}

/** 受付状態（reception_status） */
export type ReceptionStatusCode = 0 | 1 | 2
export const RECEPTION_STATUS_NAMES: Record<ReceptionStatusCode, string> = {
  0: '未開始',
  1: '受付中',
  2: '締切済',
}

/** タッチ結果区分（result_div） */
export type ResultDivCode = 1 | 2 | 7 | 8 | 9
export const RESULT_DIV_NAMES: Record<ResultDivCode, string> = {
  1: '受付',
  2: '申告済み',
  7: '受講対象外',
  8: '未登録',
  9: '締切後',
}

/** 授業回区分（session_div） */
export type SessionDivCode = 1 | 2 | 9
export const SESSION_DIV_NAMES: Record<SessionDivCode, string> = {
  1: '通常',
  2: '補講',
  9: '休講',
}

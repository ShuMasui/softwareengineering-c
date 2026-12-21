// メッセージ台帳（docs/engineering/catalog/messages.md）。文言は ID で参照し、コードに直接書かない。
// {0} {1} は、実行時に値を差し込む場所。

export type MessageId =
  | 'A_S0001_I000001' | 'A_S0001_I000002' | 'A_S0001_W000001'
  | 'A_S0001_E000001' | 'A_S0001_E000002' | 'A_S0001_E000003'
  | 'A_S0001_E000004' | 'A_S0001_E000005'
  | 'A_S0004_E000001' | 'A_S0004_E000002'
  | 'A_S0005_E000001' | 'A_S0005_E000002' | 'A_S0005_E000003'
  | 'A_S0006_E000001'
  | 'A_F0001_E000001' | 'A_F0002_W000001'
  | 'SYSCOMMON_E000101' | 'SYSCOMMON_E000102'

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

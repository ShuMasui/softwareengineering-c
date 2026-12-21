# Web 詳細設計案

対象は apps/web（React、TypeScript、Vite、Tailwind CSS）。[既存モック](../frontend/mocks/README.md) の画面IDを保ち、[API案](../backend/api.yml) と接続する。以下のURLはクライアント側の提案。受付操作は Windows アプリが担う。

## 画面とデータの対応

| 画面ID | URL案 | 表示・操作と operationId |
|---|---|---|
| A_A0001_SD0001 | /signin | 学生・教員の選択から authLogin に pool を渡す。復帰後 getMe でホームを選ぶ |
| A_S0002_SL0001 | /student | listStudentClasses で授業別の欠課時数・残りを表示 |
| A_S0002_SL0002 | /student/classes/:id | listStudentAttendances で授業回順に区分と申告時刻を確認 |
| A_S0003_SL0001 | /teacher | listTeacherClasses と listTodaySessions を別々に読み、担当授業・当日の受付状態・未実施を表示 |
| A_S0003_SL0002 | /teacher/sessions/:id | listSessionAttendances で全受講者を表示。受付中のみ自動更新。行から修正へ |
| A_S0003_SL0003 | /teacher/classes/:id/summary | getAbsenceSummary で学生ごとの欠課・遅刻・時数・残りを表示 |
| A_S0004_SD0001 | /teacher/sessions/:id/students/:studentId | listAttendanceHistory と対象行を表示。理由・区分・取得時の版を fixAttendance に渡す |
| A_S0005_SL0001 | /teacher/students | listStudents で検索。選択行から編集・カード操作・招待再送へ |
| A_S0005_SD0001 | /teacher/students/new または /teacher/students/:id | createStudent、updateStudent、registerCard、invalidateCard、resendInvitation。UIDは表示しない |
| A_S0006_SD0001 | /teacher/classes/new または /teacher/classes/:id | listPeriods、getClass、listClassSessions で初期化。createClass、updateClass で保存 |
| A_S0006_SD0002 | /teacher/classes/:id/sessions | updateSession で変更・休講、createMakeupSession で補講を追加 |
| A_S0006_SD0003 | /teacher/classes/:id/enrollments | importEnrollments で名簿を検証、確認後に保存 |

## 状態管理と画面遷移

- アプリ全体で共有するのは本人・役割・認証状態。初期化中は保護画面を描画しない。直リンクでも getMe を通し、役割外の操作を隠す。authLogout 後は取得済みデータを破棄する。
- 通信層は Cookie を送信し、更新時は X-CSRF-Token を付加。開発時だけ仮認証を使う。401 は自動更新を止めてサインインへ、403 は対象データを消して権限エラーを表示。通信断では入力を保持し、更新を自動再送しない。
- 一覧は読込中・空・取得成功・失敗を区別する。欠課時数はAPIの値を表示し、未申告を欠課に置き換えない。区分は色と日本語の併記。文言は[メッセージ台帳](../engineering/catalog/messages.md)、区分は[コード台帳](../engineering/catalog/codes.md)を参照。未採番のエラーは台帳追加候補として扱う。
- 受付中は前回の取得完了後に次回を予約し、非表示時・離脱時・締切時に停止。復帰時は即時取得する。授業回変更前の遅延応答は破棄する。更新失敗中は最終取得時刻を示す。自動取得で無操作30分の期限を延長しない扱いをAPI側と合意する。間隔は負荷試験で決める。

## 誤操作を防ぐ処理

**出欠修正**　一覧から開いた時点の版を固定し、編集中の自動更新で差し替えない。理由が空なら保存不可。422は入力欄に表示。409は入力理由を保持して最新値・履歴を再取得し、再確認を求める。成功後は一覧と集計を再取得する。

**名簿**　未選択 → ファイル選択 → preview → 件数確認 → commit → 結果表示。両要求とも multipart の file に同じファイルを送る。差し替え時は確認結果を破棄。422では全エラーを行番号とともに表示。送信中は二重操作を禁止し、結果不明時は登録状況を確認してから再試行する。

**授業・学生**　新規授業のみ曜日・期間・時限から生成する回を確認する。既存授業の基本情報保存で回を再生成しない。学生登録と招待再送を別操作にし、カード無効化前には対象学生を確認する。カード入力経路は実機連携前に確認する。

[実装計画](implementation-plan.md)

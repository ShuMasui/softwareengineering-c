# Infra 詳細設計案

[全体のインフラ設計](../engineering/infra.md) と [既存workflow](../../.github/workflows/apply-to-prod.yml) を前提とする。Terraform の実装はユーザー担当。N-16、N-17 に基づく構成案で、AWS リソースは未作成。

## 本番の通信経路

ブラウザ → CloudFront → 非公開 S3 を静的配信の経路とする。/api/* と /auth/* はキャッシュを無効にして HTTP API → Go Lambda へ転送する案。Cookie、認可ヘッダ、CSRFヘッダ、クエリ、名簿ファイルを保持し、Set-Cookie をブラウザへ返す。SPA の直リンクだけ index.html に解決し、API の 403・404 は書き換えない。受付PCは HTTPS で同じAPIを利用する。

Webのログインは API 経由で各 Hosted UI に遷移し、公開URLの /auth/callback に戻る。受付PCは教員用クライアントで認可コード＋PKCEとループバックURLを使う。公開前に戻り先とログアウト先を環境別に確認する。

| modules/ 案 | 入力と出力 | 運用上の境界 |
|---|---|---|
| dynamodb | PK・SK、GSI1・GSI2 → テーブル名とARN | 単一テーブル。復旧用バックアップと削除保護を提案。出欠・履歴・ログの保持期間は要確認 |
| api | Go成果物、テーブル識別子、認証設定 → HTTP APIの接続先 | 実行ロールは必要な表・索引と招待対象プールに限定。署名用秘密値は実行時に取得する案 |
| web | Viteのdist、API接続先 → 配信用バケットと公開URL | S3直接公開を避ける。ハッシュ付き静的ファイルを先に置き、最後にHTMLを更新 |
| batch | 締切用Go成果物、テーブル名 → 関数ARNと毎分の起動設定 | Scheduler は対象関数の起動のみ。関数は対象表の検索と締切更新のみ |
| cognito | Webと受付の戻り先 → 学生・教員プールとクライアントID | 最終フェーズで接続。学生の招待と初期教員の投入を分離 |
| mail | 希望機能の承認後に送信元を決定 | SES案。必須範囲では作らない |

循環依存を避けるため公開ホスト名は事前入力とする案。未決なら配信先確定後に認証設定を追加する。API・バッチの成果物は同じコミットから作り、Webとともに版を記録する。既存workflowの対象はTerraform。アプリ成果物の作成・配置手順は別途必要。

## 変更管理

- bootstrap はローカルで初回のみ適用。state と計画を別バケットに置き、OIDC と plan/apply ロールを作る。state 移行後は bootstrap/terraform.tfstate と prod/terraform.tfstate を分離。use_lockfile を使用する。
- 現行設定は ap-northeast-1、Terraform 1.10.5。GitHub Variables は TF_STATE_BUCKET、TF_PLAN_BUCKET、TF_PLAN_ROLE_ARN、TF_APPLY_ROLE_ARN。production に承認者を設定する。
- PR は fmt・validate・plan まで。main で plans/{SHA}/tfplan を保存し、承認後に同じ計画を適用。手動 plan_sha でも対象コミットと計画の一致を確認する。計画が古い場合は再計画・再承認する。
- PR から承認対象の計画を上書きできないよう権限を分離する案。state・plan は公開禁止、暗号化、版管理、閲覧制限を設ける。計画の保存期間は承認待ち期間を踏まえて決める。

## 監視と復旧

| 観測する事象 | 初動と復旧確認 |
|---|---|
| タッチ応答の遅延 | 受付PCの表示まで0.5秒以内、サーバ処理0.2秒以内を目標に、初回と連続時を分けて測る。Lambda 初期化・DB処理・通信を切り分け、必要時のみ常時起動分の費用を検討 |
| 締切の遅延・関数エラー | Scheduler起動履歴、関数失敗、終了済みで残る対象件数を確認。再実行後に受講者数と出欠件数を照合 |
| 配信後のエラー増加 | 直前のLambda版とHTMLに戻し、旧版の静的ファイルが取得できることを確認。DB変更を含む場合は互換性を先に確認 |
| apply途中失敗 | 実リソースとstateを照合し、差分から新しい計画を作る。DB削除・置換が含まれる場合は復元手順を確認してから承認 |

運用ログには要求ID、処理名、結果、所要時間を記録し、カードUID・氏名・名簿本文・Cookie・トークンを出さない。業務上のタッチログは DynamoDB 側で管理する。

[実装計画](implementation-plan.md)

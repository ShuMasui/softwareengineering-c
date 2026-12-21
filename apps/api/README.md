# apps/api（Web API。Go）

## ローカルで動かす

```bash
cd apps/api
docker compose up -d                     # DynamoDB Local（127.0.0.1:8000）
AUTH_MODE=dev DYNAMODB_ENDPOINT=http://127.0.0.1:8000 go run ./cmd/local
```

### はじめて参加した人へ（手順の流れ）

1. 必要なもの: Go（`go.mod` の版）と Docker。
2. `docker compose up -d` で DynamoDB Local を起動する（メモリ上で動くので、**止めるとデータは消える**）。
3. 上の `go run ./cmd/local` を実行する。テーブルと開発用の固定データは、起動のたびに（なければ）作られる。
4. 動作確認（教員Aとして自分の情報を取る。`200` と `"role":"teacher"` が返れば成功）:

```bash
curl -s -H "X-Dev-User: 00000000-0000-4000-8000-0000000000a1" http://127.0.0.1:3000/api/v1/me
```

- 待ち受けは `127.0.0.1:3000`（`ADDR` で変えられる）。
- 最初からやり直すときは `docker compose down` → `up -d` で、データを空に戻す。

### 開発用の固定データ（`internal/seed`）

`X-Dev-User` には、この表の ID をそのまま使う。

| 人・もの | ID | 役割 |
|---|---|---|
| 学生A（学籍番号 2301） | `00000000-0000-4000-8000-000000000001` | 学生 |
| 学生B（学籍番号 2302） | `00000000-0000-4000-8000-000000000002` | 学生 |
| 教員A | `00000000-0000-4000-8000-0000000000a1` | 教員。授業「データベース」の担当 |
| 教員B | `00000000-0000-4000-8000-0000000000a2` | 教員。授業「データベース」の担当 |
| 教員C | `00000000-0000-4000-8000-0000000000a3` | 教員。担当授業なし（権限エラーの確認用） |
| 授業「データベース」 | `00000000-0000-7000-8000-0000000000c1` | 1回2時間、欠課上限10時間 |

- `X-Dev-User` がない、または知らない ID のときは `401`。`AUTH_MODE=dev` 以外では起動しない（本物の認証は Cognito を最後につなぐ）。

- 受付トークンの署名鍵は `RECEPTION_TOKEN_SECRET`（`AUTH_MODE=dev` のときは省略可）。
- ローカルでは、受付自動締切（A_B0001）を1分ごとに同じプロセスで動かす。
- テーブル（`attendance_app`）と開発用の初期データ（`internal/seed`）は、起動時に作る。
- 本人は `X-Dev-User: <user_id>` で決まる。固定のIDは `internal/seed/seed.go`（教員A `…00a1`、学生A `…0001` など）。
- テスト: `go test ./...`。DynamoDB Local（上の `docker compose up -d`）が動いていないと、DB を使うテストは飛ばされる。
- Wire の再生成: `go install github.com/google/wire/cmd/wire@latest` のあと `wire ./cmd/local`。


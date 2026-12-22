# apps/api（Web API。Go）

## ローカルで動かす

```bash
cd apps/api
docker compose up -d                     # DynamoDB Local（127.0.0.1:8000）
AUTH_MODE=dev DYNAMODB_ENDPOINT=http://127.0.0.1:8000 go run ./cmd/local
```

- 受付トークンの署名鍵は `RECEPTION_TOKEN_SECRET`（`AUTH_MODE=dev` のときは省略可）。
- ローカルでは、受付自動締切（A_B0001）を1分ごとに同じプロセスで動かす。
- テーブル（`attendance_app`）と開発用の初期データ（`internal/seed`）は、起動時に作る。
- 本人は `X-Dev-User: <user_id>` で決まる。固定のIDは `internal/seed/seed.go`（教員A `…00a1`、学生A `…0001` など）。
- テスト: `go test ./...`。DynamoDB Local（上の `docker compose up -d`）が動いていないと、DB を使うテストは飛ばされる。
- Wire の再生成: `go install github.com/google/wire/cmd/wire@latest` のあと `wire ./cmd/local`。

## 台帳から定数を作る（`tools/catalogen`）

メッセージとコード値は、`docs/engineering/catalog/`（`messages.md`・`codes.md`）から Go・TypeScript・C# の定数を作る。**生成物は手で直さない。**

```bash
cd apps/api
go run ./tools/catalogen           # 生成する（台帳を直したら実行して、差分をコミット）
go run ./tools/catalogen -check    # 台帳と生成物がずれていたら失敗する（CI 用）
```

- 生成物: `internal/domain/catalog_gen.go`、`apps/web/src/catalog/catalog.gen.ts`、`apps/reception/src/Reception.Core/CatalogGen.cs`。
- 定数の名前は台帳の ID から決まる（例: `MsgA_S0001_I000001`、`AttendanceStatus10`）。呼び出し側が読みやすい名前（`MsgTouchAccepted` など）は、`internal/domain/messages.go`・`codes.go` で生成物の別名にしている。

## Lambda 用のビルド

```
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap ./cmd/api    # API（API Gateway の HTTP API）
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap ./cmd/batch  # 受付自動締切（EventBridge Scheduler、1分ごと）
```

ランタイムは `provided.al2023`、ハンドラ名は `bootstrap`。環境変数は `DYNAMODB_TABLE`・`RECEPTION_TOKEN_SECRET`（`AUTH_MODE` は B6 までは `dev` のみ）。zip にして Terraform から配る（インフラは別担当）。

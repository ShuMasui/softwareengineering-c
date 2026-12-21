# 受付アプリ（apps/reception）

教室のWindows PCで動く、学生証の受付アプリ。**C# / .NET 8 / WPF**（WIN-001）。学生証のIDを読み、Web API に送り、返ってきた結果を色と音で表示するだけ。**出欠の判定はしない**（サーバがサーバ時刻で行う）。

| 場所 | 内容 |
|---|---|
| `src/Reception.Core` | 画面に依存しない部分。API の呼び出し、受付・学生証登録の状態、結果の色と音、残り時間、読み取りの抽象（`ICardReader`） |
| `src/Reception.App` | WPF の画面（授業選択・受付 A_S0001_SD0001、学生証登録モード A_S0005_SD0002）と、PC/SC で読む `PcscCardReader` |
| `tests/Reception.Core.Tests` | xUnit。API 呼び出し・状態遷移・表示の変換・残り時間。実APIに対する契約テスト（環境変数があるときだけ） |

## 動かす

```
cd apps/api && docker compose up -d
AUTH_MODE=dev DYNAMODB_ENDPOINT=http://127.0.0.1:8000 go run ./cmd/local     # API（cmd では set で環境変数を指定）
cd apps/reception
dotnet run --project src/Reception.App
```

環境変数（すべて省略できる）:

| 名前 | 既定 | 意味 |
|---|---|---|
| `RECEPTION_API_URL` | `http://127.0.0.1:3000` | API の URL |
| `RECEPTION_DEV_USER` | （なし） | 開発用の教員の user_id。指定すると、仮サインイン画面を省く |
| `RECEPTION_FAKE_READER` | （なし） | `1` で、実機のリーダーなしのデモ。画面の「かざす」ボタンで試せる |

サインインは開発用の仮の方式（X-Dev-User。サーバが AUTH_MODE=dev のときだけ）。Cognito の Hosted UI は B6 でつなぐ（認証は `IAuthHeaderProvider` に隔離してある）。

## テスト

```
dotnet test                                                    # API 実機なしで動くもの
RECEPTION_IT_API=http://127.0.0.1:3000 dotnet test            # 実APIに対する契約テストも動かす（AUTH_MODE=dev の API が必要）
```

## まだ確かめていないこと

- **実機（PaSoRi RC-S300）でのカード読み取り**。`PcscCardReader` は、PC/SC の標準の方法（APDU `FF CA 00 00 00`）で識別子を取る。FeliCa の IDm が取れるか・学生証のIDとして使えるかは、実機で確認する（未決 #5）。
- 教室PCの実際のスピーカー・解像度での表示。
- Cognito でのサインイン（B6）。

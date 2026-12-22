# apps/web（Webアプリ。TypeScript、React + Vite + Tailwind CSS）

## 動かす

```bash
# backend（apps/api）を先に起動する。手順は apps/api/README.md
cd apps/web
npm install
npm run dev          # http://localhost:5173 。/api は backend（127.0.0.1:3000）へ中継する
```

- backend の場所を変えるときは、環境変数 `API_ORIGIN`（例 `http://127.0.0.1:4000`）。
- サインイン画面の「開発用の仮サインイン」で、固定の学生・教員になれる（開発ビルドのときだけ。本番のビルドでは出ない）。

## 検査

```bash
npm test             # Vitest + Testing Library
npm run typecheck
npm run build
```

## 構成

| 場所 | 役割 |
|---|---|
| `src/api/` | 通信層（`client.ts`）、operationId ごとの呼び出し（`endpoints.ts`）、型（`types.ts`） |
| `src/auth/` | 本人・役割・認証状態（`AuthContext`）、取得の状態管理（`useResource`） |
| `src/catalog/` | コード台帳・メッセージ台帳（`docs/engineering/catalog/` と同じ内容） |
| `src/components/` | 共通部品（役割別の保護、一覧の4状態、メッセージ表示、出欠区分のバッジ） |
| `src/pages/` | 画面。画面ID・URL は `docs/web/design.md` |

画面の進み具合は `docs/web/implementation-plan.md`（W1〜W6）。

// Command local は Lambda と同じハンドラを動かすローカル用の HTTP サーバ。
//
//	docker compose up -d
//	AUTH_MODE=dev DYNAMODB_ENDPOINT=http://127.0.0.1:8000 go run ./cmd/local
package main

import (
	"context"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/app"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/seed"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:3000"
	}
	cfg := app.LoadConfig()
	a, err := initializeApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if err := dynamo.EnsureTable(ctx, a.DB, a.Table); err != nil {
		log.Fatalf("テーブルを用意できません: %v", err)
	}
	if err := seed.Dev(ctx, a.Store); err != nil { // 開発用の固定データ（AUTH_MODE=dev のときだけ動く）
		log.Fatalf("初期データを入れられません: %v", err)
	}
	if err := seed.DevEnrollments(ctx, a.Store); err != nil {
		log.Fatalf("初期データ（受講）を入れられません: %v", err)
	}
	go runAutoClose(ctx, a) // 本番では EventBridge が1分ごとに呼ぶ受付自動締切（A_B0001）の代わり
	log.Printf("listening on http://%s (AUTH_MODE=%s, table=%s)", addr, cfg.AuthMode, a.Table)
	log.Fatal(http.ListenAndServe(addr, a.Handler))
}

// runAutoClose は1分ごとに受付自動締切を呼ぶ（ローカル用）。
func runAutoClose(ctx context.Context, a *app.App) {
	for range time.Tick(time.Minute) {
		n, err := a.Reception.CloseDue(ctx)
		if err != nil {
			log.Printf("受付自動締切でエラー（次の1分で再開します）: %v", err)
		}
		if n > 0 {
			log.Printf("受付自動締切: %d件", n)
		}
	}
}

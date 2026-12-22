// Command batch は受付自動締切（A_B0001）の Lambda。EventBridge Scheduler が1分ごとに起動する。
package main

import (
	"context"
	"log"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/app"
)

func main() {
	a, err := initializeApp(app.LoadConfig())
	if err != nil {
		log.Fatal(err)
	}
	lambda.Start(func(ctx context.Context) error {
		n, err := a.Reception.CloseDue(ctx)
		if n > 0 {
			log.Printf("受付自動締切: %d件", n)
		}
		// 失敗したら Lambda も失敗にする。次の1分の起動が、締切の続きから再開する（reception-close.md）。
		return err
	})
}

// Command api は Web API の Lambda（API Gateway の HTTP API から呼ばれる）。
// テーブルはインフラ（Terraform）が作る。初期データの投入やテーブル作成はここでは行わない。
package main

import (
	"log"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/app"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/lambdaadapter"
)

func main() {
	a, err := initializeApp(app.LoadConfig())
	if err != nil {
		log.Fatal(err) // 起動に失敗したら Lambda は失敗として記録する（例: AUTH_MODE が未対応）
	}
	lambda.Start(lambdaadapter.Handler(a.Handler))
}

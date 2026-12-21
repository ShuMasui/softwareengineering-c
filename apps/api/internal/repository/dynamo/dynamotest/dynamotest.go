// Package dynamotest はテスト用に DynamoDB Local へ使い捨てのテーブルを作る。
// DynamoDB Local に届かないときはテストを飛ばす（docker compose up -d で起動する）。
package dynamotest

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/google/uuid"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo"
)

func Endpoint() string {
	if e := os.Getenv("DYNAMODB_ENDPOINT"); e != "" {
		return e
	}
	return "http://127.0.0.1:8000"
}

// Client は DynamoDB Local 向けのクライアント。
func Client() *dynamodb.Client {
	return dynamodb.New(dynamodb.Options{
		Region:       "ap-northeast-1",
		BaseEndpoint: aws.String(Endpoint()),
		Credentials:  credentials.NewStaticCredentialsProvider("local", "local", ""),
	})
}

// NewStore は新しいテーブルを作った Store を返す。テスト終了時にテーブルを消す。
func NewStore(t testing.TB) *dynamo.Store {
	t.Helper()
	db := Client()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	table := "test_" + uuid.NewString()
	if err := dynamo.EnsureTable(ctx, db, table); err != nil {
		t.Skipf("DynamoDB Local に接続できません（docker compose up -d）: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.DeleteTable(context.Background(), &dynamodb.DeleteTableInput{TableName: &table})
	})
	return dynamo.New(db, table)
}

// Package app は、全部の入口（ローカル・Lambda・バッチ）が共有する組み立て（Wire のプロバイダ）。
package app

import (
	"context"
	"errors"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/google/wire"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/handler"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/idgen"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/token"
)

// Config は環境変数から読む設定。
type Config struct {
	AuthMode        string // AUTH_MODE。今は dev だけ（Cognito は最終フェーズ。ENG-005）
	DynamoEndpoint  string // DYNAMODB_ENDPOINT。DynamoDB Local のとき指定する
	Table           string // DYNAMODB_TABLE。省略時は attendance_app
	ReceptionSecret string // RECEPTION_TOKEN_SECRET。受付トークンの署名鍵。AUTH_MODE=dev のときだけ省略できる
}

// LoadConfig は環境変数から設定を読む。
func LoadConfig() Config {
	return Config{
		AuthMode:        os.Getenv("AUTH_MODE"),
		DynamoEndpoint:  os.Getenv("DYNAMODB_ENDPOINT"),
		Table:           os.Getenv("DYNAMODB_TABLE"),
		ReceptionSecret: os.Getenv("RECEPTION_TOKEN_SECRET"),
	}
}

// App は組み上がったアプリ。
type App struct {
	Handler   http.Handler
	Reception service.Reception
	Store     *dynamo.Store
	DB        *dynamodb.Client
	Table     string
}

func ProvideDynamoClient(cfg Config) (*dynamodb.Client, error) {
	opts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion("ap-northeast-1")}
	if cfg.DynamoEndpoint != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("local", "local", "")))
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return nil, err
	}
	return dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		if cfg.DynamoEndpoint != "" {
			o.BaseEndpoint = aws.String(cfg.DynamoEndpoint)
		}
	}), nil
}

func ProvideStore(cfg Config, db *dynamodb.Client) *dynamo.Store {
	return dynamo.New(db, tableName(cfg))
}

func tableName(cfg Config) string {
	if cfg.Table != "" {
		return cfg.Table
	}
	return dynamo.TableName
}

// ProvideAuth は AUTH_MODE に応じた認証を返す。Cognito 版は最終フェーズで足す（ENG-005）。
func ProvideAuth(cfg Config, dev auth.Dev) (auth.Provider, error) {
	if cfg.AuthMode == "dev" {
		return dev, nil
	}
	return nil, errors.New("AUTH_MODE=dev を指定してください（Cognito 版は未実装）")
}

func ProvideApp(h *handler.Handler, st *dynamo.Store, db *dynamodb.Client, cfg Config) *App {
	return &App{Handler: h.Routes(), Reception: h.Reception, Store: st, DB: db, Table: tableName(cfg)}
}

func ProvideTokenSigner(cfg Config) (token.Signer, error) {
	secret := cfg.ReceptionSecret
	if secret == "" {
		if cfg.AuthMode != "dev" {
			return token.Signer{}, errors.New("RECEPTION_TOKEN_SECRET が必要です")
		}
		secret = "dev-only-reception-secret"
	}
	return token.Signer{Secret: []byte(secret)}, nil
}

// Set は全部の入口が使う Wire の組み合わせ。入口ごとの wire.go が wire.Build(app.Set) で使う。
var Set = wire.NewSet(
	ProvideDynamoClient,
	ProvideStore,
	wire.Bind(new(repository.UserRepository), new(*dynamo.Store)),
	wire.Bind(new(repository.MembershipRepository), new(*dynamo.Store)),
	wire.Bind(new(repository.StudentRepository), new(*dynamo.Store)),
	wire.Bind(new(repository.CardRepository), new(*dynamo.Store)),
	wire.Bind(new(repository.PeriodRepository), new(*dynamo.Store)),
	wire.Bind(new(repository.ClassRepository), new(*dynamo.Store)),
	wire.Bind(new(repository.SessionRepository), new(*dynamo.Store)),
	wire.Bind(new(repository.ReceptionRepository), new(*dynamo.Store)),
	wire.Bind(new(repository.AttendanceRepository), new(*dynamo.Store)),

	wire.Struct(new(idgen.UUID)),
	wire.Bind(new(idgen.Generator), new(idgen.UUID)),
	wire.Struct(new(clock.System)),
	wire.Bind(new(clock.Clock), new(clock.System)),

	auth.NewDevAccounts,
	wire.Bind(new(service.AccountProvisioner), new(*auth.DevAccounts)),
	wire.Struct(new(auth.Dev), "*"),
	ProvideAuth,

	wire.Struct(new(service.Authz), "*"),
	wire.Struct(new(service.Students), "*"),
	wire.Struct(new(service.Classes), "*"),
	wire.Struct(new(service.Roster), "*"),
	ProvideTokenSigner,
	wire.Struct(new(service.Reception), "*"),
	wire.Struct(new(service.Attendances), "*"),
	wire.Struct(new(handler.Handler), "*"),
	ProvideApp,
)

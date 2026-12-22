// Package lambdaadapter は、API Gateway（HTTP API・ペイロード形式2.0）のイベントを net/http のハンドラへ橋渡しする。
// ルーティングや処理は http.Handler のまま変えない（ローカルの cmd/local と同じハンドラを動かす）。
package lambdaadapter

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

type Func = func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)

// Handler は h を呼ぶ Lambda 関数を返す。
func Handler(h http.Handler) Func {
	return func(ctx context.Context, ev events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		body := []byte(ev.Body)
		if ev.IsBase64Encoded {
			b, err := base64.StdEncoding.DecodeString(ev.Body)
			if err != nil {
				return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusBadRequest}, nil
			}
			body = b
		}
		target := ev.RawPath
		if target == "" {
			target = "/"
		}
		if ev.RawQueryString != "" {
			target += "?" + ev.RawQueryString
		}
		req, err := http.NewRequestWithContext(ctx, ev.RequestContext.HTTP.Method, target, bytes.NewReader(body))
		if err != nil {
			return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusBadRequest}, nil
		}
		for k, v := range ev.Headers {
			req.Header.Set(k, v) // 同じ名前の複数の値は、API Gateway がコンマでつないで渡す
		}
		if len(ev.Cookies) > 0 {
			req.Header.Set("Cookie", strings.Join(ev.Cookies, "; "))
		}
		req.Host = ev.RequestContext.DomainName
		req.RemoteAddr = ev.RequestContext.HTTP.SourceIP

		w := &writer{header: http.Header{}, status: http.StatusOK}
		h.ServeHTTP(w, req)

		out := events.APIGatewayV2HTTPResponse{StatusCode: w.status, Headers: map[string]string{}}
		for k, v := range w.header {
			if http.CanonicalHeaderKey(k) == "Set-Cookie" {
				out.Cookies = append(out.Cookies, v...) // Set-Cookie は Cookies に分けて返す（コンマでつなぐと壊れる）
				continue
			}
			out.Headers[k] = strings.Join(v, ",")
		}
		if isText(w.header.Get("Content-Type")) {
			out.Body = w.body.String()
		} else {
			out.Body, out.IsBase64Encoded = base64.StdEncoding.EncodeToString(w.body.Bytes()), true
		}
		return out, nil
	}
}

func isText(ct string) bool {
	mt, _, _ := strings.Cut(ct, ";")
	mt = strings.TrimSpace(strings.ToLower(mt))
	return mt == "" || strings.HasPrefix(mt, "text/") || mt == "application/json" || strings.HasSuffix(mt, "+json") ||
		mt == "application/xml" || strings.HasSuffix(mt, "+xml")
}

type writer struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (w *writer) Header() http.Header         { return w.header }
func (w *writer) Write(b []byte) (int, error) { return w.body.Write(b) }
func (w *writer) WriteHeader(code int)        { w.status = code }

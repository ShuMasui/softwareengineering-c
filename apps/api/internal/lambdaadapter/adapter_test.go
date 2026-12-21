package lambdaadapter_test

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/lambdaadapter"
)

func event(method, path, query, body string) events.APIGatewayV2HTTPRequest {
	ev := events.APIGatewayV2HTTPRequest{RawPath: path, RawQueryString: query, Body: body, Headers: map[string]string{}}
	ev.RequestContext.HTTP.Method = method
	ev.RequestContext.HTTP.SourceIP = "203.0.113.9"
	ev.RequestContext.DomainName = "api.example.com"
	return ev
}

func TestRequestIsPassedToHandler(t *testing.T) {
	var got struct {
		method, path, query, body, host, ct, cookie, remote string
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got.method, got.path, got.query, got.body = r.Method, r.URL.Path, r.URL.RawQuery, string(b)
		got.host, got.ct, got.cookie, got.remote = r.Host, r.Header.Get("Content-Type"), r.Header.Get("Cookie"), r.RemoteAddr
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"ok":true}`))
	})
	ev := event("POST", "/api/v1/classes/c1/enrollments/import", "mode=preview", `{"a":1}`)
	ev.Headers["content-type"] = "application/json"
	ev.Cookies = []string{"csrf_token=abc", "session=xyz"}
	out, err := lambdaadapter.Handler(h)(context.Background(), ev)
	if err != nil {
		t.Fatal(err)
	}
	if got.method != "POST" || got.path != "/api/v1/classes/c1/enrollments/import" || got.query != "mode=preview" || got.body != `{"a":1}` {
		t.Fatalf("%+v", got)
	}
	if got.host != "api.example.com" || got.ct != "application/json" || got.cookie != "csrf_token=abc; session=xyz" || got.remote != "203.0.113.9" {
		t.Fatalf("%+v", got)
	}
	if out.StatusCode != 201 || out.Body != `{"ok":true}` || out.IsBase64Encoded || out.Headers["Content-Type"] != "application/json; charset=utf-8" {
		t.Fatalf("%+v", out)
	}
}

func TestBase64BodyIsDecoded(t *testing.T) { // 名簿ファイル（multipart）は base64 で届く
	raw := "\x00\x01binary\xff"
	var got string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { b, _ := io.ReadAll(r.Body); got = string(b) })
	ev := event("POST", "/x", "", base64.StdEncoding.EncodeToString([]byte(raw)))
	ev.IsBase64Encoded = true
	if _, err := lambdaadapter.Handler(h)(context.Background(), ev); err != nil || got != raw {
		t.Fatalf("%q %v", got, err)
	}
	ev.Body = "!!not base64!!"
	if out, _ := lambdaadapter.Handler(h)(context.Background(), ev); out.StatusCode != 400 {
		t.Fatalf("壊れた base64 は 400: %d", out.StatusCode)
	}
}

func TestSetCookieAndBinaryResponse(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Set-Cookie", "a=1; Path=/")
		w.Header().Add("Set-Cookie", "b=2; Path=/")
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		w.Write([]byte{0, 1, 2, 255})
	})
	out, _ := lambdaadapter.Handler(h)(context.Background(), event("GET", "", "", ""))
	if len(out.Cookies) != 2 || out.Headers["Set-Cookie"] != "" {
		t.Fatalf("Set-Cookie は Cookies に分ける: %+v", out)
	}
	if !out.IsBase64Encoded || out.Body != base64.StdEncoding.EncodeToString([]byte{0, 1, 2, 255}) || out.StatusCode != 200 {
		t.Fatalf("%+v", out)
	}
}

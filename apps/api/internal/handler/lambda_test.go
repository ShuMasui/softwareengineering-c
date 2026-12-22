package handler_test

import (
	"context"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/lambdaadapter"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/seed"
)

// Lambda の入口を通しても、本物のハンドラ（認証・認可・DB）が同じように動く。
func TestRoutesThroughLambdaAdapter(t *testing.T) {
	fn := lambdaadapter.Handler(newServer(t))
	call := func(user, method, path, query string) events.APIGatewayV2HTTPResponse {
		ev := events.APIGatewayV2HTTPRequest{RawPath: path, RawQueryString: query, Headers: map[string]string{}}
		ev.RequestContext.HTTP.Method = method
		if user != "" {
			ev.Headers[strings.ToLower(auth.DevHeader)] = user
		}
		out, err := fn(context.Background(), ev)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if out := call(seed.TeacherA, "GET", "/api/v1/me", ""); out.StatusCode != 200 || !strings.Contains(out.Body, `"role":"teacher"`) {
		t.Fatalf("%+v", out)
	}
	if out := call("", "GET", "/api/v1/me", ""); out.StatusCode != 401 {
		t.Fatalf("未認証は401: %+v", out)
	}
	if out := call(seed.StudentA, "GET", "/api/v1/students", ""); out.StatusCode != 403 || !strings.Contains(out.Body, "SYSCOMMON_E000101") {
		t.Fatalf("学生は403: %+v", out)
	}
	if out := call(seed.TeacherA, "GET", "/api/v1/students", "card=none"); out.StatusCode != 200 {
		t.Fatalf("クエリ付き: %+v", out)
	}
}

package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/handler"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/idgen"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo/dynamotest"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/seed"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/token"
)

// newServer は使い捨てのテーブルに固定データを入れたサーバ。
func newServer(t *testing.T) http.Handler {
	h, _ := newServerAt(t, clock.System{})
	return h
}

// newServerAt は時計を差し替えたサーバ。
func newServerAt(t *testing.T, clk clock.Clock) (http.Handler, *dynamo.Store) {
	t.Helper()
	st := dynamotest.NewStore(t)
	if err := seed.Dev(context.Background(), st); err != nil {
		t.Fatal(err)
	}
	ids := idgen.UUID{}
	authz := service.Authz{Members: st}
	students := service.Students{Students: st, Cards: st, Accounts: auth.NewDevAccounts(ids), Clock: clk}
	h := &handler.Handler{
		Auth:     auth.Dev{Users: st},
		Authz:    authz,
		Students: students,
		Roster:   service.Roster{Students: students, Classes: st, Authz: authz},
		Classes:  service.Classes{Classes: st, Sessions: st, Periods: st, Authz: authz, IDs: ids},
		Attendances: service.Attendances{Attendances: st, Reception: st, Classes: st, Sessions: st, Students: st, Users: st,
			Authz: authz, Clock: clk},
		Reception: service.Reception{Reception: st, Sessions: st, Classes: st, Students: st, Authz: authz,
			Tokens: token.Signer{Secret: []byte("test")}, Clock: clk, IDs: ids},
	}
	return h.Routes(), st
}

type resp struct {
	Code int
	Body string
}

func (r resp) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(r.Body), &m); err != nil {
		t.Fatalf("JSON ではない: %s", r.Body)
	}
	return m
}

func do(h http.Handler, user, method, path, body string) resp {
	return doWith(h, user, method, path, body, nil)
}

func doWith(h http.Handler, user, method, path, body string, headers map[string]string) resp {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if user != "" {
		req.Header.Set(auth.DevHeader, user)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return resp{rec.Code, rec.Body.String()}
}

func TestGetMe(t *testing.T) {
	h := newServer(t)
	r := do(h, seed.TeacherA, "GET", "/api/v1/me", "")
	m := r.json(t)
	if r.Code != 200 || m["userId"] != seed.TeacherA || m["role"] != "teacher" || m["name"] != "教員A" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := do(h, seed.StudentA, "GET", "/api/v1/me", ""); r.Code != 200 || !strings.Contains(r.Body, `"role":"student"`) {
		t.Fatalf("student: %d %s", r.Code, r.Body)
	}
}

func TestUnauthenticatedIs401WithoutMessageID(t *testing.T) {
	h := newServer(t)
	for _, user := range []string{"", "unknown-user"} {
		r := do(h, user, "GET", "/api/v1/me", "")
		if r.Code != http.StatusUnauthorized || strings.Contains(r.Body, "messageId") {
			t.Fatalf("user %q: %d %s", user, r.Code, r.Body)
		}
	}
}

func ctx() context.Context { return context.Background() }

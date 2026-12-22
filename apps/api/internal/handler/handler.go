// Package handler は HTTP の入口（MVC のコントローラ）。入力の検査と認可の確認だけを行う。
package handler

import (
	"net/http"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
)

type Handler struct {
	Auth        auth.Provider
	Authz       service.Authz
	Students    service.Students
	Classes     service.Classes
	Roster      service.Roster
	Reception   service.Reception
	Attendances service.Attendances
}

// Routes は全APIのルーティング。標準ライブラリの ServeMux を使う（N-18）。
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/me", h.authenticated(h.getMe))

	// 学生・学生証（教員だけ）
	mux.HandleFunc("GET /api/v1/students", h.teacherOnly(h.listStudents))
	mux.HandleFunc("POST /api/v1/students", h.teacherOnly(h.createStudent))
	mux.HandleFunc("PUT /api/v1/students/{studentId}", h.teacherOnly(h.updateStudent))
	mux.HandleFunc("POST /api/v1/students/{studentId}/invitation", h.teacherOnly(h.resendInvitation))
	mux.HandleFunc("POST /api/v1/students/{studentId}/cards", h.teacherOnly(h.registerCard))
	mux.HandleFunc("POST /api/v1/students/{studentId}/cards/invalidate", h.teacherOnly(h.invalidateCard))

	// 授業・授業回（担当授業だけ。確認は service が行う）
	mux.HandleFunc("GET /api/v1/periods", h.teacherOnly(h.listPeriods))
	mux.HandleFunc("POST /api/v1/classes", h.teacherOnly(h.createClass))
	mux.HandleFunc("GET /api/v1/classes/{classId}", h.teacherOnly(h.getClass))
	mux.HandleFunc("PUT /api/v1/classes/{classId}", h.teacherOnly(h.updateClass))
	mux.HandleFunc("GET /api/v1/classes/{classId}/sessions", h.teacherOnly(h.listClassSessions))
	mux.HandleFunc("POST /api/v1/classes/{classId}/sessions", h.teacherOnly(h.createMakeupSession))
	mux.HandleFunc("PUT /api/v1/sessions/{sessionId}", h.teacherOnly(h.updateSession))
	mux.HandleFunc("POST /api/v1/classes/{classId}/enrollments/import", h.teacherOnly(h.importEnrollments))

	// 出欠の確認（学生は本人だけ、教員は担当授業だけ。確認は service が行う）
	mux.HandleFunc("GET /api/v1/student/classes", h.authenticated(h.listStudentClasses))
	mux.HandleFunc("GET /api/v1/student/classes/{classId}/attendances", h.authenticated(h.listStudentAttendances))
	mux.HandleFunc("GET /api/v1/teacher/classes", h.teacherOnly(h.listTeacherClasses))
	mux.HandleFunc("GET /api/v1/teacher/sessions/today", h.teacherOnly(h.listTodaySessions))
	mux.HandleFunc("GET /api/v1/sessions/{sessionId}/attendances", h.teacherOnly(h.listSessionAttendances))
	mux.HandleFunc("GET /api/v1/classes/{classId}/absence-summary", h.teacherOnly(h.getAbsenceSummary))
	mux.HandleFunc("PUT /api/v1/sessions/{sessionId}/attendances/{studentId}", h.teacherOnly(h.fixAttendance))
	mux.HandleFunc("GET /api/v1/sessions/{sessionId}/attendances/{studentId}/history", h.teacherOnly(h.listAttendanceHistory))

	// 受付（受付アプリ。教員の認証）
	mux.HandleFunc("GET /api/v1/reception/sessions", h.teacherOnly(h.listReceptionSessions))
	mux.HandleFunc("POST /api/v1/reception/sessions/{sessionId}/start", h.teacherOnly(h.startReception))
	mux.HandleFunc("POST /api/v1/reception/sessions/{sessionId}/stop", h.teacherOnly(h.stopReception))
	mux.HandleFunc("POST /api/v1/reception/touches", h.teacherOnly(h.touchCard))
	return mux
}

type principalHandler func(w http.ResponseWriter, r *http.Request, p auth.Principal)

// authenticated は認証済みの本人を渡す。未認証は 401。
func (h *Handler) authenticated(next principalHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, err := h.Auth.Authenticate(r)
		if err != nil {
			writeError(w, err)
			return
		}
		next(w, r, p)
	}
}

// meResponse は api.yml の Me。
type meResponse struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	Role   string `json:"role"`
}

// getMe は getMe（A_A0001）。
func (h *Handler) getMe(w http.ResponseWriter, _ *http.Request, p auth.Principal) {
	writeJSON(w, http.StatusOK, meResponse{UserID: p.UserID, Name: p.Name, Role: roleName(p.Role)})
}

// roleName は api.yml の role（student / teacher）。
func roleName(r domain.Role) string {
	if r == domain.RoleTeacher {
		return "teacher"
	}
	return "student"
}

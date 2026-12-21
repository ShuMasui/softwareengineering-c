package handler

import (
	"net/http"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
)

// studentResponse は api.yml の Student。カードIDは含めない。
type studentResponse struct {
	StudentID      string `json:"studentId"`
	StudentCd      string `json:"studentCd"`
	StudentName    string `json:"studentName"`
	Email          string `json:"email"`
	CardRegistered bool   `json:"cardRegistered"`
}

func toStudent(s domain.Student) studentResponse {
	return studentResponse{s.ID, s.Cd, s.Name, s.Email, s.CardRegistered}
}

// teacherOnly は教員だけが呼べる処理（学生マスタ操作）。
func (h *Handler) teacherOnly(next principalHandler) http.HandlerFunc {
	return h.authenticated(func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		if err := h.Authz.RequireTeacher(p); err != nil {
			writeError(w, err)
			return
		}
		next(w, r, p)
	})
}

// listStudents は listStudents（A_S0005_SL0001）。
func (h *Handler) listStudents(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	list, err := h.Students.List(r.Context(), r.URL.Query().Get("card") == "none")
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]studentResponse, len(list))
	for i, s := range list {
		out[i] = toStudent(s)
	}
	writeJSON(w, http.StatusOK, map[string]any{"students": out})
}

// createStudent は createStudent（A_S0005_SD0001）。
func (h *Handler) createStudent(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	var in struct {
		StudentCd   string `json:"studentCd"`
		StudentName string `json:"studentName"`
		Email       string `json:"email"`
	}
	if !decode(w, r, &in) {
		return
	}
	s, err := h.Students.Create(r.Context(), in.StudentCd, in.StudentName, in.Email)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toStudent(s))
}

// updateStudent は updateStudent（BE-001）。学籍番号は変えられない。
func (h *Handler) updateStudent(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	var in struct {
		StudentName string `json:"studentName"`
		Email       string `json:"email"`
	}
	if !decode(w, r, &in) {
		return
	}
	s, err := h.Students.Update(r.Context(), r.PathValue("studentId"), in.StudentName, in.Email)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toStudent(s))
}

func (h *Handler) resendInvitation(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	if err := h.Students.ResendInvitation(r.Context(), r.PathValue("studentId")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// registerCard は registerCard（A_S0005_SD0002）。カードIDは応答に含めない。
func (h *Handler) registerCard(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	var in struct {
		CardUID string `json:"cardUid"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := h.Students.RegisterCard(r.Context(), r.PathValue("studentId"), in.CardUID); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) invalidateCard(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	if err := h.Students.InvalidateCard(r.Context(), r.PathValue("studentId")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

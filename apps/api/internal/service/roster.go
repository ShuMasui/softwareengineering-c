package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"net/mail"
	"strconv"
	"strings"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
	"github.com/xuri/excelize/v2"
)

// MaxRosterRows は1回の取込の行数の上限（BE-010）。
const MaxRosterRows = 500

// Roster は受講学生の名簿取込（A_F0001）。
type Roster struct {
	Students Students
	Classes  repository.ClassRepository
	Authz    Authz
}

type RosterRow struct {
	Row       int
	Cd        string
	Name      string
	Result    string // existing / new / error
	MessageID domain.MessageID
	Message   string
}

type RosterResult struct {
	CanCommit       bool
	Rows            []RosterRow
	RegisteredCount int
	InvitedCount    int
}

type rosterLine struct {
	row             int
	cd, name, email string
}

// Import は名簿を検査する。commit なら、誤りがないときだけ保存する。
// 誤りの行があれば保存せず、CanCommit=false と行ごとの結果を返す（呼び出し側が 422 にする）。
func (r Roster) Import(ctx context.Context, p auth.Principal, classID string, data []byte, commit bool) (RosterResult, error) {
	if err := r.Authz.RequireTeacherOfClass(ctx, p, classID); err != nil {
		return RosterResult{}, err
	}
	if _, err := r.Classes.GetClass(ctx, classID); errors.Is(err, repository.ErrNotFound) {
		return RosterResult{}, ErrNotFound
	} else if err != nil {
		return RosterResult{}, err
	}
	lines, err := parseRoster(data)
	if err != nil {
		return RosterResult{}, err
	}

	res := RosterResult{CanCommit: true}
	seenCd, seenMail := map[string]int{}, map[string]int{}
	existing := map[int]domain.Student{}
	for _, l := range lines {
		row := RosterRow{Row: l.row, Cd: l.cd, Name: l.name}
		detail := ""
		switch {
		case l.cd == "":
			detail = "学籍番号がありません"
		case seenCd[l.cd] != 0:
			detail = "学籍番号が" + strconv.Itoa(seenCd[l.cd]) + "行目と重複しています"
		}
		if detail == "" {
			seenCd[l.cd] = l.row
			st, err := r.Students.Students.FindStudentByCd(ctx, l.cd)
			switch {
			case err == nil:
				row.Result, row.Name = "existing", st.Name
				existing[l.row] = st
			case errors.Is(err, repository.ErrNotFound):
				if detail = newStudentError(l, seenMail); detail == "" {
					row.Result = "new"
				}
			default:
				return RosterResult{}, err
			}
		}
		if detail != "" {
			row.Result, row.MessageID, row.Message = "error", domain.MsgRosterRowError, domain.MsgRosterRowError.Text(l.row, detail)
			res.CanCommit = false
		}
		res.Rows = append(res.Rows, row)
	}
	if !res.CanCommit || !commit {
		return res, nil
	}

	// 保存。新規の学生を作ってから受講に登録する。途中で失敗しても、同じ名簿をもう一度取り込めば続きから進む
	// （作成済みの学生は「登録済み」として扱われ、受講の重複は無視する）。
	for _, l := range lines {
		st, ok := existing[l.row]
		if !ok {
			created, err := r.Students.Create(ctx, l.cd, l.name, l.email)
			if ae, isApp := AsAppError(err); isApp {
				detail := ae.ID.Text(ae.Args...)
				return RosterResult{}, &AppError{Status: ae.Status, ID: domain.MsgRosterRowError, Args: []any{l.row, detail}}
			} else if err != nil {
				return RosterResult{}, err
			}
			st = created
			res.InvitedCount++
		}
		switch err := r.Classes.Enroll(ctx, classID, st.ID); {
		case err == nil:
			res.RegisteredCount++
		case errors.Is(err, repository.ErrDuplicate):
		default:
			return RosterResult{}, err
		}
	}
	return res, nil
}

func newStudentError(l rosterLine, seenMail map[string]int) string {
	if l.name == "" || l.email == "" {
		return "未登録の学籍番号です。氏名とメールアドレスを入れてください"
	}
	if a, err := mail.ParseAddress(l.email); err != nil || a.Address != l.email {
		return "メールアドレスの形式が誤りです"
	}
	key := strings.ToLower(l.email)
	if prev := seenMail[key]; prev != 0 {
		return "メールアドレスが" + strconv.Itoa(prev) + "行目と重複しています"
	}
	seenMail[key] = l.row
	return ""
}

// parseRoster は xlsx（先頭のシート）または CSV UTF-8 を読む。列は 学籍番号・氏名・メールアドレス。
// 1行目が「学籍番号」なら見出し行として読み飛ばす。空の行は無視する。行番号はファイル上の行番号。
func parseRoster(data []byte) ([]rosterLine, error) {
	var rows [][]string
	if bytes.HasPrefix(data, []byte("PK")) {
		f, err := excelize.OpenReader(bytes.NewReader(data))
		if err != nil {
			return nil, invalid("xlsx を読み込めませんでした")
		}
		defer f.Close()
		names := f.GetSheetList()
		if len(names) == 0 {
			return nil, invalid("シートがありません")
		}
		if rows, err = f.GetRows(names[0]); err != nil {
			return nil, invalid("xlsx を読み込めませんでした")
		}
	} else {
		rd := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
		rd.FieldsPerRecord = -1
		for {
			rec, err := rd.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, invalid("CSV を読み込めませんでした（UTF-8 のCSVにしてください）")
			}
			rows = append(rows, rec)
		}
	}
	var out []rosterLine
	for i, rec := range rows {
		cell := func(n int) string {
			if n < len(rec) {
				return strings.TrimSpace(rec[n])
			}
			return ""
		}
		l := rosterLine{row: i + 1, cd: cell(0), name: cell(1), email: cell(2)}
		if l.cd == "" && l.name == "" && l.email == "" {
			continue
		}
		if i == 0 && l.cd == "学籍番号" {
			continue
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		return nil, invalid("名簿に学生の行がありません")
	}
	if len(out) > MaxRosterRows {
		return nil, invalid("名簿の行数が多すぎます（" + strconv.Itoa(MaxRosterRows) + "行まで）")
	}
	return out, nil
}

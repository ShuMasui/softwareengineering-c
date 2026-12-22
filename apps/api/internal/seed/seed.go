// Package seed は開発用の初期データ。固定IDなので、X-Dev-User にそのまま使える。
package seed

import (
	"context"
	"errors"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo"
)

const (
	StudentA = "00000000-0000-4000-8000-000000000001"
	StudentB = "00000000-0000-4000-8000-000000000002"
	TeacherA = "00000000-0000-4000-8000-0000000000a1" // Class1 担当
	TeacherB = "00000000-0000-4000-8000-0000000000a2" // Class1 担当
	TeacherC = "00000000-0000-4000-8000-0000000000a3" // 担当なし
	Class1   = "00000000-0000-7000-8000-0000000000c1"
)

// Dev は時限と、学生2人・担当教員2人・担当外教員1人・授業1つを作る（B1 の固定データと同じ）。
func Dev(ctx context.Context, st *dynamo.Store) error {
	if err := st.SeedPeriods(ctx, domain.DefaultPeriods); err != nil {
		return err
	}
	for _, t := range []struct{ id, name string }{{TeacherA, "教員A"}, {TeacherB, "教員B"}, {TeacherC, "教員C"}} {
		if err := st.PutTeacher(ctx, t.id, t.name, t.name+"@example.ac.jp"); err != nil {
			return err
		}
	}
	// 学生は再実行しても重複エラーになるだけなので、無視する。
	_ = st.CreateStudent(ctx, domain.Student{ID: StudentA, Cd: "2301", Name: "学生A", Email: "学生A@example.ac.jp"})
	_ = st.CreateStudent(ctx, domain.Student{ID: StudentB, Cd: "2302", Name: "学生B", Email: "学生B@example.ac.jp"})
	c := domain.Class{ID: Class1, SubjectName: "データベース", RoomName: "3-201", SessionHours: 2, AbsenceLimitHours: 10}
	if _, err := st.GetClass(ctx, Class1); err != nil {
		if err := st.CreateClass(ctx, c, TeacherA, nil); err != nil {
			return err
		}
		if err := st.AddTeacher(ctx, Class1, TeacherB); err != nil {
			return err
		}
	}
	return nil
}

// DevEnrollments は、開発用・画面の結合テスト用に、学生A・Bを Class1 の受講学生にする（何度流してもよい）。
// seed.Dev とは分けてある。Go のテストが自分で受講を登録するため。
func DevEnrollments(ctx context.Context, st *dynamo.Store) error {
	for _, id := range []string{StudentA, StudentB} {
		if err := st.Enroll(ctx, Class1, id); err != nil && !errors.Is(err, repository.ErrDuplicate) {
			return err
		}
	}
	return nil
}

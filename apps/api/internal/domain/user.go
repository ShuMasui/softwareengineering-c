package domain

// User はサインイン後の本人。学生・教員のIDは user_id（Cognito の sub）と同じ値。
type User struct {
	ID    string
	Name  string
	Email string
	Role  Role
}

package domain

import "errors"

// ErrEmailTaken はメールアドレスが別の利用者に使われている。
var ErrEmailTaken = errors.New("email taken")

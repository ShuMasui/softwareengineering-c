// Package idgen はIDの発行。授業・授業回など時刻順に並べるものは UUID v7。
package idgen

import "github.com/google/uuid"

type Generator interface {
	// NewV7 は時刻順に並ぶ UUID（v7）を返す。
	NewV7() string
}

type UUID struct{}

func (UUID) NewV7() string {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err) // 乱数が得られないときだけ。続行できない
	}
	return id.String()
}

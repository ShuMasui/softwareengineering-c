// Package clock はサーバ時刻の取得を差し替えられるようにする。
// 出欠の判定はクライアントの時刻ではなく、ここで得たサーバ時刻で行う。
package clock

import "time"

// JST は学校のタイムゾーン（日本時間）。
var JST = time.FixedZone("JST", 9*60*60)

type Clock interface {
	Now() time.Time
}

// System は実際の時刻を JST で返す。
type System struct{}

func (System) Now() time.Time { return time.Now().In(JST) }

// Fixed はテスト用の固定時刻。
type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T }

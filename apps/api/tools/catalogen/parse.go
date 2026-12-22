package main

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

// Message は messages.md の1行。
type Message struct {
	ID   string
	Text string
}

// Code は codes.md の表の1行。
type Code struct {
	Value string // 10 / ROLE0001 など
	Name  string
}

// CodeTable は codes.md の1つの表（出欠区分など）。
type CodeTable struct {
	Snake  string // attendance_status
	Title  string // 出欠区分
	Codes  []Code
	IsText bool // ロールのように値が文字列
}

var (
	messageRow = regexp.MustCompile(`^(?:A_[A-Z]\d{4}|SYSCOMMON)_[EWI]\d{6}$`)
	heading    = regexp.MustCompile(`^##\s+(.+?)（([A-Za-z_]+)）\s*$`)
	numberCode = regexp.MustCompile(`^\d+$`)
	roleCode   = regexp.MustCompile(`^ROLE\d{4}$`)
)

func cells(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") {
		return nil
	}
	parts := strings.Split(strings.Trim(line, "|"), "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// ParseMessages は messages.md からメッセージID と文言を読む。
func ParseMessages(src string) ([]Message, error) {
	var out []Message
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(src))
	for sc.Scan() {
		c := cells(sc.Text())
		if len(c) < 3 || !messageRow.MatchString(c[0]) {
			continue
		}
		if seen[c[0]] {
			return nil, fmt.Errorf("メッセージID %s が重複しています", c[0])
		}
		seen[c[0]] = true
		if c[2] == "" {
			return nil, fmt.Errorf("メッセージID %s の文言が空です", c[0])
		}
		out = append(out, Message{ID: c[0], Text: c[2]})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("メッセージが1件も読めません")
	}
	return out, sc.Err()
}

// ParseCodes は codes.md から、見出しが「名前（snake_case）」の表を読む。
func ParseCodes(src string) ([]CodeTable, error) {
	var out []CodeTable
	var cur *CodeTable
	sc := bufio.NewScanner(strings.NewReader(src))
	for sc.Scan() {
		line := sc.Text()
		if m := heading.FindStringSubmatch(line); m != nil {
			out = append(out, CodeTable{Title: m[1], Snake: m[2]})
			cur = &out[len(out)-1]
			continue
		}
		if strings.HasPrefix(line, "## ") {
			cur = nil
			continue
		}
		if cur == nil {
			continue
		}
		c := cells(line)
		if len(c) < 2 {
			continue
		}
		switch {
		case numberCode.MatchString(c[0]):
		case roleCode.MatchString(c[0]):
			cur.IsText = true
		default:
			continue
		}
		cur.Codes = append(cur.Codes, Code{Value: c[0], Name: c[1]})
	}
	var res []CodeTable
	for _, t := range out {
		if len(t.Codes) == 0 {
			continue
		}
		seen := map[string]bool{}
		for _, c := range t.Codes {
			if seen[c.Value] {
				return nil, fmt.Errorf("%s: コード %s が重複しています", t.Snake, c.Value)
			}
			seen[c.Value] = true
		}
		res = append(res, t)
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("コード表が1つも読めません")
	}
	return res, sc.Err()
}

// Pascal は attendance_status → AttendanceStatus。ROLE は Role。
func Pascal(snake string) string {
	if snake == strings.ToUpper(snake) && !strings.Contains(snake, "_") {
		return strings.ToUpper(snake[:1]) + strings.ToLower(snake[1:])
	}
	var b strings.Builder
	for _, p := range strings.Split(snake, "_") {
		if p != "" {
			b.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}
	return b.String()
}

// UpperSnake は attendance_status → ATTENDANCE_STATUS。
func UpperSnake(snake string) string { return strings.ToUpper(snake) }

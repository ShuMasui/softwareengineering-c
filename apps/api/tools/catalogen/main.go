// Command catalogen は、台帳（docs/engineering/catalog/）から Go・TypeScript・C# の定数を作る。
//
//	cd apps/api
//	go run ./tools/catalogen            # 生成する
//	go run ./tools/catalogen -check     # 台帳と生成物がずれていたら失敗する（CI 用）
//
// 出力先のディレクトリがまだない言語（まだ取り込まれていないアプリ）は飛ばす。-all を付けると、ないときは失敗にする。
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

type target struct {
	path string
	data []byte
}

func findRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "docs", "engineering", "catalog", "messages.md")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("docs/engineering/catalog/ が見つかりません（リポジトリの中で実行してください）")
		}
		dir = parent
	}
}

func norm(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }

func run(root string, check, all bool) error {
	read := func(name string) (string, error) {
		b, err := os.ReadFile(filepath.Join(root, "docs", "engineering", "catalog", name))
		return string(norm(b)), err
	}
	ms, err := read("messages.md")
	if err != nil {
		return err
	}
	cs, err := read("codes.md")
	if err != nil {
		return err
	}
	msgs, err := ParseMessages(ms)
	if err != nil {
		return fmt.Errorf("messages.md: %w", err)
	}
	tables, err := ParseCodes(cs)
	if err != nil {
		return fmt.Errorf("codes.md: %w", err)
	}
	goSrc, err := EmitGo(msgs, tables)
	if err != nil {
		return fmt.Errorf("Go の生成: %w", err)
	}
	targets := []target{
		{"apps/api/internal/domain/catalog_gen.go", goSrc},
		{"apps/web/src/catalog/catalog.gen.ts", EmitTS(msgs, tables)},
		{"apps/reception/src/Reception.Core/CatalogGen.cs", EmitCS(msgs, tables)},
	}
	stale := 0
	for _, t := range targets {
		full := filepath.Join(root, filepath.FromSlash(t.path))
		if _, err := os.Stat(filepath.Dir(full)); err != nil {
			if all {
				return fmt.Errorf("%s の置き場所がありません", t.path)
			}
			fmt.Printf("飛ばす（まだない）: %s\n", t.path)
			continue
		}
		if check {
			cur, err := os.ReadFile(full)
			if err != nil || !bytes.Equal(norm(cur), t.data) {
				fmt.Printf("ずれています: %s（go run ./tools/catalogen で再生成してください）\n", t.path)
				stale++
			} else {
				fmt.Printf("一致: %s\n", t.path)
			}
			continue
		}
		if err := os.WriteFile(full, t.data, 0o644); err != nil {
			return err
		}
		fmt.Printf("生成: %s\n", t.path)
	}
	if stale > 0 {
		return fmt.Errorf("台帳と生成物が %d 件ずれています", stale)
	}
	return nil
}

func main() {
	check := flag.Bool("check", false, "書き込まず、台帳と生成物がずれていないか確かめる")
	all := flag.Bool("all", false, "3言語の出力先がそろっていなければ失敗にする")
	rootFlag := flag.String("root", ".", "リポジトリの中のどこか（上へたどって docs/engineering/catalog/ を探す）")
	flag.Parse()
	root, err := findRoot(*rootFlag)
	if err == nil {
		err = run(root, *check, *all)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "catalogen:", err)
		os.Exit(1)
	}
}

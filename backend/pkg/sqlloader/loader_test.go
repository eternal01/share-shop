package sqlloader

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadSQLDir_Basic(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.sql", `
-- name: user.list
SELECT * FROM users WHERE status = ? ORDER BY id DESC LIMIT ? OFFSET ?;

-- name: user.get_by_id
SELECT * FROM users WHERE id = ? LIMIT 1;
`)
	got, err := LoadSQLDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"user.list":      "SELECT * FROM users WHERE status = ? ORDER BY id DESC LIMIT ? OFFSET ?;",
		"user.get_by_id": "SELECT * FROM users WHERE id = ? LIMIT 1;",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got=%v\nwant=%v", got, want)
	}
}

func TestLoadSQLDir_MultipleFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.sql", "-- name: a\nSELECT 1;\n")
	writeFile(t, dir, "b.sql", "-- name: b\nSELECT 2;\n")
	got, err := LoadSQLDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 queries, got %d", len(got))
	}
}

func TestLoadSQLDir_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	got, err := LoadSQLDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty map, got %v", got)
	}
}

func TestLoadSQLDir_MissingDir(t *testing.T) {
	// filepath.Glob 在目录不存在时返空切片不返 error；
	// 当前实现的语义：缺失目录 = 空 map，不报错。
	// 这是有意为之：dev 环境 mysql 不可达时 wire 仍能注入。
	got, err := LoadSQLDir("/path/that/does/not/exist/__nope__")
	if err != nil {
		t.Fatalf("unexpected err=%v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty map for missing dir, got %v", got)
	}
}

func TestLoadSQLDir_CommentInsideBlock_AppendedToQuery(t *testing.T) {
	// 当前 loader 设计：非 "-- name:" 任何行（包括注释行）都会被附加到当前命名块。
	// 这是有意为之：注释行作为 SQL 提示保留下来对 DBA 友好。
	dir := t.TempDir()
	writeFile(t, dir, "a.sql", `
-- name: q1
SELECT 1;
-- 这是块内注释（保留）
-- name: q2
SELECT 2;
`)
	got, err := LoadSQLDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 queries, got %d (%v)", len(got), got)
	}
	// q1 应包含原始 SELECT + 块内注释（TrimSpace 已去掉首尾空白；中间内容保留）
	wantQ1 := "SELECT 1;\n-- 这是块内注释（保留）"
	if got["q1"] != wantQ1 {
		t.Errorf("q1=%q want=%q", got["q1"], wantQ1)
	}
	if got["q2"] != "SELECT 2;" {
		t.Errorf("q2=%q", got["q2"])
	}
}

func TestLoadSQLDir_TrimsWhitespace(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.sql", "\n\n-- name: only\n  SELECT 1;  \n\n")
	got, err := LoadSQLDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	// 应该 TrimSpace 掉首尾空白。
	if got["only"] != "SELECT 1;" {
		t.Errorf("only=%q", got["only"])
	}
}

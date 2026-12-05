package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func vault(t *testing.T, pages map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "core"), 0o755)
	for name, src := range pages {
		if err := os.WriteFile(filepath.Join(dir, "core", name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestBuild(t *testing.T) {
	dir := vault(t, map[string]string{
		"A.md": "---\nnama: Satu\nbot: [educators, hr]\nsemakan: belum\n---\n# One\n\nIni 'ujian' dengan [[B]] dan [[C|see]].\n\n**Sumber:** [[Buku]], Bab 1\n",
		"B.md": "---\nnama: Dua (Two)\nbot: [hr]\nsemakan: Coach Adam 2026-12-01\n---\n# Two\n\nIsi dua.\n",
		"C.md": "---\nnama: Tiga\nbot: [educators]\nsemakan: perlu sumber\n---\n# Three\n\nJangan terbit.\n",
	})
	sql, summary, err := build(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"BEGIN;", "COMMIT;", "DELETE FROM knowledge_docs WHERE bot LIKE 'core:%'",
		"'core:educators', 'Teras NLP (1 komponen)'", "'core:hr', 'Teras NLP (2 komponen)'",
		"## One: Satu", "## Dua (Two)\n", "Ini ''ujian'' dengan B dan see.",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("sql lacks %q:\n%s", want, sql)
		}
	}
	for _, bad := range []string{"(Dua (Two))", "Buku", "[[", "Jangan terbit", "core:stres"} {
		if strings.Contains(sql, bad) {
			t.Errorf("sql has %q:\n%s", bad, sql)
		}
	}
	if !strings.Contains(summary, "C.md") || !strings.Contains(summary, "semakan belum: 1") {
		t.Errorf("summary = %q", summary)
	}
}

func TestBuildRejectsUnknownBot(t *testing.T) {
	dir := vault(t, map[string]string{"X.md": "---\nnama: X\nbot: [educatorz]\nsemakan: belum\n---\n# X\n"})
	if _, _, err := build(dir); err == nil || !strings.Contains(err.Error(), "X.md") {
		t.Errorf("err = %v, want one naming X.md", err)
	}
}

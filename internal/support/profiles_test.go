package support

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestListProfileDirectoriesFilters(t *testing.T) {
	root := t.TempDir()
	// 目录缺失返回空，不合成默认 profile。
	got, err := ListProfileDirectories(filepath.Join(root, "missing"))
	if err != nil || len(got) != 0 {
		t.Fatalf("missing = %v err=%v", got, err)
	}

	// 非目录（普通文件）读取错误向上暴露，不静默当作空。
	asFile := filepath.Join(root, "profiles-file")
	if err := os.WriteFile(asFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ListProfileDirectories(asFile); err == nil || !errors.Is(err, ErrNotDirectory) {
		t.Fatalf("profiles root as regular file must return ErrNotDirectory, got %v", err)
	}

	profiles := filepath.Join(root, "profiles")
	for _, name := range []string{"web", "desktop", "custom", ".hidden", ".web.staging-1", "node_modules"} {
		if err := os.MkdirAll(filepath.Join(profiles, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(profiles, "plain-file"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = ListProfileDirectories(profiles)
	if err != nil || !slices.Equal(got, []string{"custom", "desktop", "web"}) {
		t.Fatalf("profile dirs = %v err=%v", got, err)
	}

	empty := filepath.Join(root, "only-invalid")
	if err := os.MkdirAll(filepath.Join(empty, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err = ListProfileDirectories(empty)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty = %v err=%v", got, err)
	}
}

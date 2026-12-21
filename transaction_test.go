package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveLockBlocksProbeAndSecondSave(t *testing.T) {
	setTestHome(t)
	cfg := defaultConfig()
	cfg.Server = "https://service.example"
	if _, _, err := saveCredentials(cfg, "a.eyJleHAiOjF9.b"); err != nil {
		t.Fatal(err)
	}
	unlock, err := lockSave()
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if hdCheck() != hdUnknown {
		t.Fatal("read credential during save")
	}
	if _, _, err := saveCredentials(cfg, "another"); err == nil {
		t.Fatal("second save entered")
	}
}

func TestCommitFilesRestoresEveryPrefix(t *testing.T) {
	for _, existing := range []bool{false, true} {
		for failAt := 0; failAt < 3; failAt++ {
			t.Run(fmt.Sprintf("existing=%t/fail=%d", existing, failAt), func(t *testing.T) {
				dir := t.TempDir()
				var files []saveFile
				for _, name := range []string{"token", "env", "config"} {
					path := filepath.Join(dir, name)
					if existing {
						if err := os.WriteFile(path, []byte("old-"+name), 0600); err != nil {
							t.Fatal(err)
						}
					}
					files = append(files, saveFile{path: path, data: []byte("new-" + name)})
				}
				injected := errors.New("simulated rename failure")
				at := 0
				err := commitFiles(files, func(from, to string) error {
					if at == failAt {
						return injected
					}
					at++
					return os.Rename(from, to)
				})
				if !errors.Is(err, injected) {
					t.Fatal(err)
				}
				for _, f := range files {
					b, err := os.ReadFile(f.path)
					if existing && (err != nil || string(b) != "old-"+filepath.Base(f.path)) || !existing && !os.IsNotExist(err) {
						t.Fatal("partial save")
					}
				}
				if matches, _ := filepath.Glob(filepath.Join(dir, ".argo-token-*")); len(matches) > 0 {
					t.Fatal("left secret temp files")
				}
			})
		}
	}
}

func TestBothSavePathsRejectIncompleteTransaction(t *testing.T) {
	setTestHome(t)
	cfg := defaultConfig()
	cfg.Server = "https://old.example"
	path, env, err := saveCredentials(cfg, "old-value")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(env); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(env, 0700); err != nil {
		t.Fatal(err)
	}
	if runSet([]string{"-server", "new.example", "-token", "next-value", "-no-verify"}) != 2 {
		t.Fatal("CLI accepted directory")
	}
	if got := formModel("new.example", "next-value").saveCmd(false)().(savedMsg); got.err == nil {
		t.Fatal("TUI accepted directory")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != string(mustJSON(cfg)) {
		t.Fatal("config changed")
	}
	if tok, err := readToken(cfg.TokenFile); err != nil || tok != "old-value" {
		t.Fatal("token changed")
	}
	if err := os.Remove(env); err != nil {
		t.Fatal(err)
	}
	cfg.TokenFile = env
	if _, _, err := saveCredentials(cfg, "new-value"); err == nil {
		t.Fatal("aliased token and env")
	}
	cfg.TokenFile = defaultTokenFile()
	if _, _, err := saveCredentials(cfg, "Bearer "); err == nil {
		t.Fatal("empty normalized token")
	}
	if _, _, err := saveCredentials(cfg, "new-value"); err != nil {
		t.Fatal(err)
	}
}

func TestRollbackDoesNotOverwriteConcurrentEdit(t *testing.T) {
	dir := t.TempDir()
	token := filepath.Join(dir, "token")
	if err := os.WriteFile(token, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	files := []saveFile{{path: token, data: []byte("next")}, {path: filepath.Join(dir, "other")}}
	err := commitFiles(files, func(from, to string) error {
		if to == token {
			return os.Rename(from, to)
		}
		if err := os.WriteFile(token, []byte("changed"), 0600); err != nil {
			t.Fatal(err)
		}
		return errors.New("write failure")
	})
	if err == nil || !strings.Contains(err.Error(), "保留原件") {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(token); string(b) != "changed" {
		t.Fatal("external edit overwritten")
	}
	names, _ := filepath.Glob(filepath.Join(dir, ".argo-token-*"))
	if len(names) != 1 {
		t.Fatal("missing recovery copy")
	}
	if b, _ := os.ReadFile(names[0]); string(b) != "original" {
		t.Fatal("wrong recovery copy")
	}
}

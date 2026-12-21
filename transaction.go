package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Serialize cooperating CLI, TUI, logout and shell repair writers.
func lockSave() (func(), error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	lock := path + ".lock"
	if err := os.Mkdir(lock, 0700); err != nil {
		return nil, fmt.Errorf("无法取得保存锁，请确认没有其他写入任务: %w", err)
	}
	return func() { _ = os.Remove(lock) }, nil
}

func saveCredentials(cfg *Config, raw string) (string, string, error) {
	token := normalizeToken(raw)
	if token == "" {
		return "", "", errors.New("token 是空的")
	}
	config, err := configPath()
	if err != nil {
		return "", "", err
	}
	env, err := envPath()
	if err != nil {
		return "", "", err
	}
	unlock, err := lockSave()
	if err != nil {
		return "", "", err
	}
	defer unlock()
	files := []saveFile{
		{path: cfg.TokenFile, data: []byte(token + "\n")},
		{path: env, data: envData(cfg)},
		{path: config, data: mustJSON(cfg)},
	}
	return config, env, commitFiles(files, os.Rename)
}

type saveFile struct {
	path         string
	data         []byte
	next, backup string
	old          []byte
	info         os.FileInfo
}

// Stage beside each destination, even when token and config use different volumes.
func stageFile(path string, data []byte, mode os.FileMode) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".argo-token-*")
	if err != nil {
		return "", err
	}
	name := f.Name()
	if _, err = f.Write(data); err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}

func (f *saveFile) prepare() error {
	st, err := os.Lstat(f.path)
	switch {
	case os.IsNotExist(err):
	case err != nil:
		return err
	case !st.Mode().IsRegular():
		return errors.New("目标必须是普通文件，不能是目录或符号链接")
	default:
		f.info = st
		if f.old, err = os.ReadFile(f.path); err != nil {
			return err
		}
		if f.backup, err = stageFile(f.path, f.old, 0600); err != nil {
			return err
		}
	}
	f.next, err = stageFile(f.path, f.data, 0600)
	return err
}

func (f *saveFile) unchanged() bool {
	st, err := os.Lstat(f.path)
	if f.info == nil {
		return os.IsNotExist(err)
	}
	if err != nil || !os.SameFile(f.info, st) {
		return false
	}
	data, err := os.ReadFile(f.path)
	return err == nil && bytes.Equal(f.old, data)
}

func (f *saveFile) rollback() error {
	current, err := os.ReadFile(f.path)
	if err == nil && !bytes.Equal(current, f.data) {
		err = errors.New("目标已被其他程序修改")
	}
	if err == nil {
		if f.info == nil {
			err = os.Remove(f.path)
		} else {
			err = os.Rename(f.backup, f.path)
		}
	}
	if err != nil {
		if f.backup != "" {
			keep := f.backup
			f.backup = ""
			return fmt.Errorf("回滚 %s 失败，保留原件 %s: %w", f.path, keep, err)
		}
		return fmt.Errorf("回滚 %s 失败: %w", f.path, err)
	}
	return nil
}

func commitFiles(files []saveFile, rename func(string, string) error) error {
	defer func() {
		for _, f := range files {
			if f.next != "" {
				_ = os.Remove(f.next)
			}
			if f.backup != "" {
				_ = os.Remove(f.backup)
			}
		}
	}()
	seen := map[string]bool{}
	for i := range files {
		f := &files[i]
		dir := filepath.Dir(f.path)
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil {
			return err
		}
		target, err := filepath.Abs(filepath.Join(resolved, filepath.Base(f.path)))
		if err != nil {
			return err
		}
		key := strings.ToLower(target)
		if seen[key] {
			return errors.New("配置、token 和 env 必须是不同的文件")
		}
		seen[key] = true
		if err := f.prepare(); err != nil {
			return fmt.Errorf("准备 %s 失败: %w", f.path, err)
		}
		for _, prev := range files[:i] {
			if f.info != nil && prev.info != nil && os.SameFile(f.info, prev.info) {
				return errors.New("保存目标不能指向同一个文件")
			}
		}
	}
	for i := range files {
		f := &files[i]
		var err error
		if !f.unchanged() {
			err = errors.New("文件已变化，请重新读取配置")
		} else {
			err = rename(f.next, f.path)
		}
		if err != nil {
			result := fmt.Errorf("替换 %s 失败: %w", f.path, err)
			for j := i - 1; j >= 0; j-- {
				result = errors.Join(result, files[j].rollback())
			}
			return result
		}
		f.next = ""
	}
	return nil
}

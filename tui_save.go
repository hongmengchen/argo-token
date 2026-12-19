package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// saveCmd 先在后台验证（可选），通过了才落盘：验证失败绝不覆盖原来能用的 token。
func (m model) saveCmd(verifyIt bool) tea.Cmd {
	server := strings.TrimSpace(m.fields[0].Value())
	token := strings.TrimSpace(m.fields[1].Value())
	tokenFile := expandHome(strings.TrimSpace(m.fields[2].Value()))
	grpc := m.grpcWeb
	existing := m.cfg

	return func() tea.Msg {
		cfg := &Config{Server: server, TokenFile: tokenFile, GRPCWeb: grpc}
		normalizeConfig(cfg)
		if cfg.Server == "" {
			return savedMsg{err: fmt.Errorf("先填服务器地址")}
		}
		if token == "" {
			if existing == nil || existing.TokenFile != cfg.TokenFile {
				return savedMsg{err: fmt.Errorf("token 是空的：粘贴一个再保存")}
			}
			old, err := readToken(cfg.TokenFile)
			if os.IsNotExist(err) {
				return savedMsg{err: fmt.Errorf("token 是空的：粘贴一个再保存")}
			}
			if err != nil {
				return savedMsg{err: fmt.Errorf("没有可沿用的 token（%v），粘贴一个再保存", err)}
			}
			token = old
		}

		var id Identity
		if verifyIt {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			got, err := verify(ctx, cfg.Server, token)
			if err != nil {
				return savedMsg{err: err}
			}
			id = got
		}

		cfgPath, err := saveConfig(cfg)
		if err != nil {
			return savedMsg{err: fmt.Errorf("保存配置失败: %w", err)}
		}
		if err := saveToken(cfg.TokenFile, token); err != nil {
			return savedMsg{err: fmt.Errorf("保存 token 失败: %w", err)}
		}
		envP, err := writeEnv(cfg)
		if err != nil {
			return savedMsg{err: fmt.Errorf("写 env 失败: %w", err)}
		}
		return savedMsg{
			cfg: cfg, cfgPath: cfgPath, envPath: envP,
			id: id, verified: verifyIt, masked: maskToken(token),
		}
	}
}

func (m model) applySaved(msg savedMsg) (tea.Model, tea.Cmd) {
	m.state = stateForm
	if msg.err != nil {
		m.noteBad = true
		m.note = msg.err.Error()
		switch {
		case errors.Is(msg.err, ErrAuth):
			m.note += "。没有写入任何文件；换一个 token 再试"
			m.setFocus(1)
		case m.verifying:
			m.note += "。没有写入；修好后按 enter 重试，或 ctrl+s 跳过验证直接保存"
		}
		return m, textinput.Blink
	}

	m.cfg = msg.cfg
	m.grpcWeb = msg.cfg.GRPCWeb
	m.cfgPath = msg.cfgPath
	m.envPath = msg.envPath
	m.id = msg.id
	m.verified = msg.verified
	m.masked = msg.masked
	m.hasToken = true
	m.fields[0].SetValue(msg.cfg.Server)
	m.fields[1].SetValue("")
	m.fields[1].Placeholder = "留空 = 沿用现有 token"
	m.fields[2].SetValue(shortenHome(msg.cfg.TokenFile))
	m.state = stateDone
	return m, nil
}

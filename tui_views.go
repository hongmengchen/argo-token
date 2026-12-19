package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hongmengchen/tui/theme"
)

func (m model) View() string {
	switch m.state {
	case stateForm, stateWorking:
		return "\n" + m.viewForm() + "\n"
	default:
		return "\n" + m.viewDone() + "\n"
	}
}

func (m model) title() string {
	return styles.Title.Render("argo-token") +
		styles.Dim.Render("  v"+version+"  配置 Argo CD CLI")
}

func (m model) viewForm() string {
	var b strings.Builder
	b.WriteString("\n")
	for i, f := range m.fields {
		cursor := "  "
		label := styles.Label
		if i == m.focus {
			cursor = styles.Accent.Render("❯ ")
			label = label.Foreground(lipgloss.AdaptiveColor{Light: "#0F172A", Dark: "#E2E8F0"})
		}
		b.WriteString(" " + cursor + label.Render(fieldLabels[i]) + f.View() + "\n")
		if i == 1 && m.hasToken {
			b.WriteString("    " + styles.Dim.Render("已有 token "+m.masked+"，留空就是沿用它") + "\n")
		}
	}

	toggle := styles.Dim.Render("[关]")
	if m.grpcWeb {
		toggle = styles.Good.Render("[开]")
	}
	b.WriteString("   " + styles.Label.Render("grpc-web") + toggle +
		styles.Dim.Render("  ctrl+t 切换（服务器在反向代理后面时开）") + "\n")

	b.WriteString("\n")
	if m.cfg != nil && m.cfg.Server != "" {
		b.WriteString("   " + styles.Dim.Render("当前配置: "+m.cfg.Server+"   "+shortenHome(m.cfg.TokenFile)) + "\n")
	}
	if m.note != "" {
		line := "   " + styles.Warn.Render("! "+m.note)
		if m.noteBad {
			line = "   " + styles.Bad.Render("✗ "+m.note)
		}
		b.WriteString(line + "\n")
	}

	b.WriteString("\n")
	if m.state == stateWorking {
		b.WriteString(m.viewWorking())
	} else {
		b.WriteString(styles.Hints(
			"↑↓", "切字段", "enter", "下一个/保存验证", "ctrl+s", "跳过验证保存",
			"ctrl+t", "grpc-web", "esc", exitHint(),
		))
	}
	return brandHeader(m.width, m.height-lipgloss.Height(b.String())-5,
		m.title(), styles.Dim.Render("填好服务器并粘贴 token，验证通过后保存到本机。"),
		styles.Dim.Render("argocd 调用时会自动带上 token。")) + b.String()
}

func (m model) viewWorking() string {
	label := "正在保存…"
	if m.verifying {
		label = "正在连 " + strings.TrimSpace(m.fields[0].Value()) + " 验证 token…"
	}
	return " " + m.spin.View() + " " + styles.Text.Render(theme.Truncate(label, max(18, m.width-27))) + "    " +
		styles.Hints("esc", exitHint())
}

func (m model) viewDone() string {
	var b strings.Builder
	if m.verified {
		b.WriteString(" " + styles.Good.Render("✓ 已写入并验证") + "\n\n")
	} else {
		b.WriteString(" " + styles.Warn.Render("✓ 已保存（没有联网验证）") + "\n\n")
	}

	row := func(label, value string) string {
		return "   " + styles.Label.Render(label) + styles.Text.Render(value) + "\n"
	}
	if m.cfg != nil {
		b.WriteString(row("服务器", m.cfg.Server))
	}
	if m.id.User != "" {
		who := m.id.User
		if m.id.ServerVersion != "" {
			who += "，argocd " + m.id.ServerVersion
		}
		b.WriteString(row("身份", who))
	}
	b.WriteString(row("token", m.masked+"  "+shortenHome(m.tokenFile())))
	b.WriteString(row("配置", shortenHome(m.cfgPath)))
	b.WriteString(row("env", shortenHome(m.envPath)))

	b.WriteString("\n")
	b.WriteString(styles.Dim.Render("   之后直接在 shell 里跑（不用重开）:") + "\n")
	b.WriteString(styles.Accent.Render("     argocd app list") + "\n")
	if m.cfg != nil && m.cfg.GRPCWeb {
		b.WriteString(styles.Dim.Render("   （env 里已经带了 --grpc-web，不用手加）") + "\n")
	}

	b.WriteString("\n")
	b.WriteString(styles.Hints("enter", "继续修改", "q", exitHint()))
	return b.String()
}

func (m model) tokenFile() string {
	if m.cfg != nil {
		return m.cfg.TokenFile
	}
	return ""
}

func runTUI() int {
	if !isTerminal(os.Stdout) || !isTerminal(os.Stdin) {
		fmt.Fprintln(os.Stderr, "TUI 需要真终端。非交互环境请用: argo-token set -server URL（token 走 stdin）")
		return 2
	}
	p := tea.NewProgram(newModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "TUI 启动失败: %v\n", err)
		return 2
	}
	return 0
}

package main

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/hongmengchen/tui/theme"
)

var styles = theme.Default

type tuiState int

const (
	stateForm tuiState = iota
	stateWorking
	stateDone
)

// fieldLabels 与控制 model.fields 的下标一一对应。
var fieldLabels = []string{"服务器", "token", "保存到"}

type savedMsg struct {
	cfg              *Config
	cfgPath, envPath string
	id               Identity
	verified         bool
	masked           string
	err              error
}

type model struct {
	cfg     *Config
	fields  []textinput.Model
	focus   int
	grpcWeb bool

	state     tuiState
	spin      spinner.Model
	verifying bool

	hasToken bool
	masked   string

	note    string
	noteBad bool

	cfgPath, envPath string
	id               Identity
	verified         bool

	width, height int
}

func newModel() model {
	cfg, cfgPath, _, err := readConfig()
	if cfg == nil {
		cfg = defaultConfig()
	}
	if cfgPath == "" {
		cfgPath, _ = configPath()
	}
	envP, _ := envPath()

	note := ""
	if err != nil {
		note = "读取旧配置失败，已按默认值打开: " + err.Error()
	}
	hasToken := false
	masked := ""
	if token, tokErr := readToken(cfg.TokenFile); tokErr == nil {
		hasToken = true
		masked = maskToken(token)
	}

	server := textinput.New()
	server.Prompt = styles.Accent.Render("› ")
	server.Placeholder = "https://argocd.example.com"
	server.CharLimit = 512
	server.SetValue(cfg.Server)

	tokenIn := textinput.New()
	tokenIn.Prompt = styles.Accent.Render("› ")
	tokenIn.EchoMode = textinput.EchoPassword
	tokenIn.EchoCharacter = '•'
	tokenIn.CharLimit = 4096
	if hasToken {
		tokenIn.Placeholder = "留空 = 沿用现有 token"
	} else {
		tokenIn.Placeholder = "粘贴 token（不回显）"
	}

	pathIn := textinput.New()
	pathIn.Prompt = styles.Accent.Render("› ")
	pathIn.Placeholder = "~/.argocd/token"
	pathIn.CharLimit = 1024
	pathIn.SetValue(shortenHome(cfg.TokenFile))

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = styles.Accent

	m := model{
		cfg:      cfg,
		fields:   []textinput.Model{server, tokenIn, pathIn},
		grpcWeb:  cfg.GRPCWeb,
		spin:     sp,
		hasToken: hasToken,
		masked:   masked,
		note:     note,
		noteBad:  err != nil,
		cfgPath:  cfgPath,
		envPath:  envP,
		width:    80,
	}
	m.fields[0].Focus()
	return m
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		w := m.width - 20
		if w < 24 {
			w = 24
		}
		if w > 72 {
			w = 72
		}
		for i := range m.fields {
			m.fields[i].Width = w
		}
		return m, nil

	case tea.KeyMsg:
		switch m.state {
		case stateForm:
			return m.updateForm(msg)
		case stateWorking:
			if msg.Type == tea.KeyCtrlC || msg.Type == tea.KeyEsc {
				return m, tea.Quit
			}
			return m, nil
		case stateDone:
			switch msg.String() {
			case "q", "esc", "ctrl+c":
				return m, tea.Quit
			case "enter":
				m.state = stateForm
				m.note = ""
				m.noteBad = false
				m.fields[1].SetValue("")
				m.setFocus(0)
				return m, textinput.Blink
			}
			return m, nil
		}

	case spinner.TickMsg:
		if m.state == stateWorking {
			var cmd tea.Cmd
			m.spin, cmd = m.spin.Update(msg)
			return m, cmd
		}
		return m, nil

	case savedMsg:
		return m.applySaved(msg)
	}

	// 普通输入交给当前字段
	if m.state == stateForm {
		var cmd tea.Cmd
		m.fields[m.focus], cmd = m.fields[m.focus].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) updateForm(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		return m, tea.Quit
	case tea.KeyTab, tea.KeyDown:
		m.moveFocus(1)
		return m, textinput.Blink
	case tea.KeyShiftTab, tea.KeyUp:
		m.moveFocus(-1)
		return m, textinput.Blink
	case tea.KeyCtrlT:
		m.grpcWeb = !m.grpcWeb
		return m, nil
	case tea.KeyCtrlS:
		return m.startSave(false)
	case tea.KeyEnter:
		if m.focus == len(m.fields)-1 {
			return m.startSave(true)
		}
		m.moveFocus(1)
		return m, textinput.Blink
	}
	var cmd tea.Cmd
	m.fields[m.focus], cmd = m.fields[m.focus].Update(k)
	return m, cmd
}

func (m *model) moveFocus(delta int) {
	m.setFocus((m.focus + delta + len(m.fields)) % len(m.fields))
}

func (m *model) setFocus(i int) {
	for j := range m.fields {
		m.fields[j].Blur()
	}
	m.focus = i
	m.fields[i].Focus()
}

func (m model) startSave(verifyIt bool) (tea.Model, tea.Cmd) {
	m.state = stateWorking
	m.verifying = verifyIt
	m.note = ""
	m.noteBad = false
	return m, tea.Batch(m.spin.Tick, m.saveCmd(verifyIt))
}

package model

import (
	"fmt"
	"strings"

	"github.com/servusdei2018/polycat/internal/models"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type focus int

const (
	focusList focus = iota
	focusTerm
)

// MainModel is the root Bubble Tea model for Polycat.
type MainModel struct {
	port     int
	registry *models.Registry
	focus    focus

	sessionList list.Model
	terminal    viewport.Model
	input       textinput.Model

	width  int
	height int
}

// sessionItem implements list.Item
type sessionItem struct {
	session *models.Session
}

func (i sessionItem) Title() string       { return fmt.Sprintf("%s (%s)", i.session.IP, i.session.ID) }
func (i sessionItem) Description() string { return fmt.Sprintf("Status: %s", i.session.Status) }
func (i sessionItem) FilterValue() string { return i.session.IP }

// New creates a new MainModel.
func New(port int, registry *models.Registry) MainModel {
	// Setup list
	items := make([]list.Item, 0)
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Active Sessions"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)

	// Viewport
	vp := viewport.New(0, 0)
	vp.SetContent("Waiting for connections...")

	ti := textinput.New()
	ti.Placeholder = "Enter command..."
	ti.Focus() // Start focused

	return MainModel{
		port:        port,
		registry:    registry,
		focus:       focusList,
		sessionList: l,
		terminal:    vp,
		input:       ti,
	}
}

func (m MainModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			switch m.focus {
			case focusList:
				// Switch focus to terminal
				m.focus = focusTerm
				m.sessionList.SetDelegate(list.NewDefaultDelegate())
				return m, nil
			case focusTerm:
				// Send command to active session
				selected := m.sessionList.SelectedItem()
				if selected != nil {
					sess := selected.(sessionItem).session
					if sess.Status == "Active" {
						cmdVal := m.input.Value()
						cmdStr := cmdVal + "\n"
						sess.Conn.Write([]byte(cmdStr))

						if sess.LogFile != nil {
							sess.LogFile.Write([]byte("> " + cmdStr))
						}

						// Append command to history
						styledCmd := lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Render("> "+cmdVal) + "\n"
						sess.History = append(sess.History, styledCmd)
						m.terminal.SetContent(strings.Join(sess.History, ""))
						m.terminal.GotoBottom()

						m.input.SetValue("")
					}
				}
				return m, nil
			}
		case "esc", "ctrl+z":
			if m.focus == focusTerm {
				m.focus = focusList
				return m, nil
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		paneWidth := m.width / 2

		m.sessionList.SetSize(paneWidth-4, m.height-2)
		m.terminal.Width = paneWidth - 4
		m.terminal.Height = m.height - 5
		m.input.Width = paneWidth - 4

	case models.NewConnectionMsg:
		// Insert into list
		cmd = m.sessionList.InsertItem(len(m.sessionList.Items()), sessionItem{session: msg.Session})
		cmds = append(cmds, cmd)

	case models.TerminalOutputMsg:
		// Lookup the session in the registry and append to its history
		if sess, ok := m.registry.Get(msg.SessionID); ok {
			sess.History = append(sess.History, string(msg.Data))

			// If this session happens to be the currently selected one, update the viewport
			selected := m.sessionList.SelectedItem()
			if selected != nil && selected.(sessionItem).session.ID == msg.SessionID {
				m.terminal.SetContent(strings.Join(sess.History, ""))
				m.terminal.GotoBottom()
			}
		}

	case models.SessionDisconnectedMsg:
		// Refresh list or mark as dead
		if sess, ok := m.registry.Get(msg.SessionID); ok {
			sess.Status = "Dead"
		}
		// Force list refresh by re-setting items
		var newItems []list.Item
		for _, s := range m.registry.GetAll() {
			newItems = append(newItems, sessionItem{session: s})
		}
		m.sessionList.SetItems(newItems)
	}

	// Update active components
	switch m.focus {
	case focusList:
		m.sessionList, cmd = m.sessionList.Update(msg)
		cmds = append(cmds, cmd)
	case focusTerm:
		m.terminal, cmd = m.terminal.Update(msg)
		cmds = append(cmds, cmd)
		m.input, cmd = m.input.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

var (
	baseStyle     = lipgloss.NewStyle().BorderStyle(lipgloss.NormalBorder()).Padding(0, 1)
	activeStyle   = baseStyle.BorderForeground(lipgloss.Color("62"))  // Purple for active
	inactiveStyle = baseStyle.BorderForeground(lipgloss.Color("240")) // Grey for inactive
)

func (m MainModel) View() string {
	if m.width == 0 {
		return "Initializing Bubble Tea..."
	}

	paneWidth := m.width / 2

	// Left Pane
	leftStyle := inactiveStyle
	if m.focus == focusList {
		leftStyle = activeStyle
	}
	leftPane := leftStyle.Width(paneWidth - 2).Height(m.height - 2).Render(m.sessionList.View())

	// Right Pane
	rightStyle := inactiveStyle
	if m.focus == focusTerm {
		rightStyle = activeStyle
	}

	var rightContent string
	selected := m.sessionList.SelectedItem()
	if selected == nil {
		rightContent = "No session selected"
	} else {
		sess := selected.(sessionItem).session
		m.terminal.SetContent(strings.Join(sess.History, ""))

		view := m.terminal.View()
		in := m.input.View()
		rightContent = lipgloss.JoinVertical(lipgloss.Left, view, "\n", in)
	}

	rightPane := rightStyle.Width(paneWidth - 2).Height(m.height - 2).Render(rightContent)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

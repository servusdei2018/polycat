package models

import tea "github.com/charmbracelet/bubbletea"

// NewConnectionMsg is generated when a new TCP connection is accepted.
type NewConnectionMsg struct {
	Session *Session
}

// TerminalOutputMsg is generated when data is read from a session's socket.
type TerminalOutputMsg struct {
	SessionID string
	Data      []byte
}

// SessionDisconnectedMsg is generated when a session disconnects.
type SessionDisconnectedMsg struct {
	SessionID string
}

// Ensure these types implement tea.Msg (they do by default since tea.Msg is an empty interface).
var _ tea.Msg = NewConnectionMsg{}
var _ tea.Msg = TerminalOutputMsg{}
var _ tea.Msg = SessionDisconnectedMsg{}

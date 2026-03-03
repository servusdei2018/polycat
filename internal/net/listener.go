package net

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/servusdei2018/polycat/internal/models"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/google/uuid"
)

// StartListener starts the TCP listener and spawns goroutines to accept connections.
func StartListener(addr string, registry *models.Registry, p *tea.Program, autorun, logDir string) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	go func() {
		defer l.Close()
		for {
			conn, err := l.Accept()
			if err != nil {
				log.Printf("Accept error: %v", err)
				continue
			}
			go handleNewConnection(conn, registry, p, autorun, logDir)
		}
	}()

	return nil
}

func handleNewConnection(conn net.Conn, registry *models.Registry, p *tea.Program, autorun, logDir string) {
	sessionID := uuid.New().String()[:8]
	remoteAddr := conn.RemoteAddr().String()

	session := &models.Session{
		ID:          sessionID,
		Conn:        conn,
		IP:          remoteAddr,
		Hostname:    "Unknown",
		Status:      "Active",
		History:     []string{},
		ConnectedAt: time.Now(),
	}

	// Setup logging if requested
	if logDir != "" {
		if err := os.MkdirAll(logDir, 0755); err == nil {
			logPath := filepath.Join(logDir, fmt.Sprintf("session_%s.log", sessionID))
			f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err == nil {
				session.LogFile = f
				fmt.Fprintf(f, "--- Session started at %s ---\n", session.ConnectedAt.Format(time.RFC3339))
			}
		}
	}

	// Handle autorun
	if autorun != "" {
		content, err := os.ReadFile(autorun)
		if err == nil {
			conn.Write(content)
			if session.LogFile != nil {
				session.LogFile.Write([]byte("\n--- AUTORUN ---\n"))
				session.LogFile.Write(content)
				session.LogFile.Write([]byte("\n--- END AUTORUN ---\n"))
			}
		}
	}

	registry.Add(session)

	if p != nil {
		p.Send(models.NewConnectionMsg{Session: session})
	}
	go readLoop(session, registry, p)
}

func readLoop(session *models.Session, registry *models.Registry, p *tea.Program) {
	buf := make([]byte, 1024)

	defer func() {
		session.Conn.Close()
		session.Status = "Dead"
		if session.LogFile != nil {
			fmt.Fprintf(session.LogFile, "\n--- Session ended at %s ---\n", time.Now().Format(time.RFC3339))
			session.LogFile.Close()
		}
		if p != nil {
			p.Send(models.SessionDisconnectedMsg{SessionID: session.ID})
		}
	}()

	for {
		n, err := session.Conn.Read(buf)
		if n > 0 {
			data := make([]byte, n)
			copy(data, buf[:n])

			// Append to session history
			if p != nil {
				p.Send(models.TerminalOutputMsg{
					SessionID: session.ID,
					Data:      data,
				})
			}

			if session.LogFile != nil {
				session.LogFile.Write(data)
			}
		}

		if err != nil {
			if err != io.EOF {
				log.Printf("Read error on session %s: %v", session.ID, err)
			}
			break
		}
	}
}

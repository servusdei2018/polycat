package cli

import (
	"flag"
	"fmt"

	"github.com/servusdei2018/polycat/internal/models"
	"github.com/servusdei2018/polycat/internal/net"
	"github.com/servusdei2018/polycat/internal/ui/model"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hashicorp/cli"
)

// ListenCommand is the 'listen' CLI command for polycat.
type ListenCommand struct {
	UI cli.Ui
}

// Help returns the usage string for the listen command.
func (c *ListenCommand) Help() string {
	helpText := `
Usage: polycat listen [options]

  Starts the Polycat listener and TUI.

Options:

  -p, --port=4444          Port to listen on.
  -i, --interface=0.0.0.0  Interface to bind to.
  -a, --autorun=""         Optional path to a script to run on connect.
  -l, --log-dir=""         Optional directory to save session transcripts.
`
	return helpText
}

// Synopsis returns a brief description.
func (c *ListenCommand) Synopsis() string {
	return "Starts the Polycat listener and TUI."
}

// Run executes the listen command.
func (c *ListenCommand) Run(args []string) int {
	var port int
	var iface, autorun, logDir string

	f := flag.NewFlagSet("listen", flag.ContinueOnError)
	f.IntVar(&port, "p", 4444, "Port to listen on")
	f.IntVar(&port, "port", 4444, "Port to listen on (long)")
	f.StringVar(&iface, "i", "0.0.0.0", "Interface to bind to")
	f.StringVar(&iface, "interface", "0.0.0.0", "Interface to bind to (long)")
	f.StringVar(&autorun, "a", "", "Autorun script/file path")
	f.StringVar(&autorun, "autorun", "", "Autorun script/file path (long)")
	f.StringVar(&logDir, "l", "", "Log directory for session transcripts")
	f.StringVar(&logDir, "log-dir", "", "Log directory for session transcripts (long)")

	if err := f.Parse(args); err != nil {
		c.UI.Error(fmt.Sprintf("Error parsing arguments: %s", err))
		return 1
	}

	registry := models.NewRegistry()
	m := model.New(port, registry)
	p := tea.NewProgram(m, tea.WithAltScreen())

	addr := fmt.Sprintf("%s:%d", iface, port)
	if err := net.StartListener(addr, registry, p, autorun, logDir); err != nil {
		c.UI.Error(fmt.Sprintf("Failed to start listener: %v", err))
		return 1
	}

	if _, err := p.Run(); err != nil {
		c.UI.Error(fmt.Sprintf("Error running TUI: %v", err))
		return 1
	}

	return 0
}

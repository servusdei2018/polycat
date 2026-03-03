package models

import (
	"net"
	"os"
	"time"
)

// Session represents an active or dead connection from a client.
type Session struct {
	ID          string   // Unique ID for the session
	Conn        net.Conn // The underlying TCP connection
	IP          string   // Remote IP address
	Hostname    string   // Extracted from initial connection if possible, otherwise placeholder
	Status      string   // "Active", "Dead"
	History     []string // Scrollable output history from this socket
	ConnectedAt time.Time
	LogFile     *os.File // Optional file for transcript logging
}

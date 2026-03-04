package msglog

import (
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

// Logger writes individual messages to separate files inside a directory.
// Files are named so that lexicographic order matches chronological order:
//
//	{timestamp}_{seq}_{direction}_{role}.txt
//
// For example:
//
//	20260304_153012_001_sent_user.txt
//	20260304_153012_002_sent_system.txt
//	20260304_153013_003_received_assistant.txt
type Logger struct {
	dir string
	seq atomic.Uint64
}

// New creates a Logger that stores message files in dir.
// The directory is created (with parents) if it does not exist.
func New(dir string) (*Logger, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("msglog: create directory %q: %w", dir, err)
	}
	return &Logger{dir: dir}, nil
}

// LogSent writes a single outbound (sent-to-AI) message to its own file.
func (l *Logger) LogSent(role, content string) error {
	return l.write("sent", role, content)
}

// LogReceived writes a single inbound (received-from-AI) message to its own file.
func (l *Logger) LogReceived(role, content string) error {
	return l.write("received", role, content)
}

func (l *Logger) write(direction, role, content string) error {
	seq := l.seq.Add(1)
	ts := time.Now().Format("20060102_150405")
	name := fmt.Sprintf("%s_%03d_%s_%s.txt", ts, seq, direction, role)
	path := filepath.Join(l.dir, name)

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("msglog: write %q: %w", path, err)
	}
	return nil
}

package msglog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

// Logger writes raw JSON request/response bodies to separate files.
// Files are named so that lexicographic order matches chronological order:
//
//	{timestamp}_{seq}_{direction}.json
//
// For example:
//
//	20260304_153012_001_sent.json
//	20260304_153013_002_received.json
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

// LogSent writes the full outbound JSON request body to its own file.
func (l *Logger) LogSent(raw []byte) error {
	return l.write("sent", raw)
}

// LogReceived writes the full inbound JSON response body to its own file.
func (l *Logger) LogReceived(raw []byte) error {
	return l.write("received", raw)
}

func (l *Logger) write(direction string, data []byte) error {
	seq := l.seq.Add(1)
	ts := time.Now().Format("20060102_150405")
	name := fmt.Sprintf("%s_%03d_%s.json", ts, seq, direction)
	path := filepath.Join(l.dir, name)

	// Pretty-print JSON for readability; fall back to raw data on failure.
	if pretty, err := prettyJSON(data); err == nil {
		data = pretty
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("msglog: write %q: %w", path, err)
	}
	return nil
}

// prettyJSON re-formats compact JSON into indented, human-readable form.
func prettyJSON(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		return nil, err
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

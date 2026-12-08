package observability

import (
	"encoding/json"
	"io"
	"strings"
	"sync"
	"time"
)

type Metrics struct {
	mu       sync.RWMutex
	counters map[string]int64
}

func NewMetrics() *Metrics {
	return &Metrics{
		counters: make(map[string]int64),
	}
}

func (m *Metrics) Inc(name string, delta int64) {
	key := strings.TrimSpace(name)
	if key == "" || delta == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counters[key] += delta
}

func (m *Metrics) Value(name string) int64 {
	key := strings.TrimSpace(name)
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.counters[key]
}

type LogEntry struct {
	Timestamp string            `json:"timestamp"`
	Level     string            `json:"level"`
	Service   string            `json:"service"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
}

type Logger struct {
	mu      sync.Mutex
	service string
	out     io.Writer
}

func NewLogger(service string, out io.Writer) *Logger {
	return &Logger{
		service: strings.TrimSpace(service),
		out:     out,
	}
}

func (l *Logger) Log(at time.Time, level, message string, fields map[string]string) error {
	if l.out == nil {
		return nil
	}
	entry := LogEntry{
		Timestamp: at.UTC().Format(time.RFC3339),
		Level:     strings.ToUpper(strings.TrimSpace(level)),
		Service:   l.service,
		Message:   strings.TrimSpace(message),
		Fields:    fields,
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	data = append(data, '\n')

	l.mu.Lock()
	defer l.mu.Unlock()
	_, err = l.out.Write(data)
	return err
}

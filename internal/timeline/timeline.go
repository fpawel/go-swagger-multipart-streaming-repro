package timeline

import (
	"fmt"
	"io"
	"sync"
	"time"
)

type Event struct {
	Name string
	At   time.Duration
}

type Timeline struct {
	mu     sync.Mutex
	start  time.Time
	events []Event
	out    io.Writer
}

func New(out io.Writer) *Timeline {
	return &Timeline{start: time.Now(), out: out}
}

func (t *Timeline) Mark(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	event := Event{Name: name, At: time.Since(t.start)}
	t.events = append(t.events, event)
	if t.out != nil {
		_, _ = fmt.Fprintf(t.out, "%9s  %s\n", event.At.Round(time.Millisecond), event.Name)
	}
}

func (t *Timeline) Events() []Event {
	t.mu.Lock()
	defer t.mu.Unlock()

	result := make([]Event, len(t.events))
	copy(result, t.events)
	return result
}

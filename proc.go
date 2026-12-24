package goterm

import (
	"os"
	"time"

	"github.com/creack/pty"
)

// Control of the running application beyond its screen: how it ended, signals,
// window size changes and the raw bytes it wrote. The stress driver
// (cmd/govistress) needs these to tell a crash from a normal exit.

// rawKeep is how much of the application's output RawTail can return.
const rawKeep = 256 << 10

func (t *Term) keepRaw(b []byte) {
	t.rawMu.Lock()
	defer t.rawMu.Unlock()
	t.raw = append(t.raw, b...)
	if len(t.raw) > 2*rawKeep {
		t.raw = append([]byte(nil), t.raw[len(t.raw)-rawKeep:]...)
	}
}

// RawTail returns the last bytes the application wrote, unrendered. A Go
// panic's stack trace is longer than a screen; it can be read here.
func (t *Term) RawTail() []byte {
	t.rawMu.Lock()
	defer t.rawMu.Unlock()
	return append([]byte(nil), t.raw...)
}

// Pid returns the application's process ID, or 0 when none runs.
func (t *Term) Pid() int {
	if t.pty == nil {
		return 0
	}
	return t.pty.cmd.Process.Pid
}

// Exited waits up to timeout for the application to end and returns its state,
// or nil if it still runs.
func (t *Term) Exited(timeout time.Duration) *os.ProcessState {
	if t.pty == nil {
		return nil
	}
	select {
	case <-t.pty.done:
		return t.pty.cmd.ProcessState
	case <-time.After(timeout):
		return nil
	}
}

// Signal sends sig to the application.
func (t *Term) Signal(sig os.Signal) error { return t.pty.cmd.Process.Signal(sig) }

// Hangup closes the terminal side of the PTY, as a dropped connection does.
// The application keeps running until it notices.
func (t *Term) Hangup() { t.pty.ptmx.Close() }

// Resize changes the window size. The kernel sends the application SIGWINCH.
// The screens keep the text that still fits, from the top left corner.
func (t *Term) Resize(rows, cols int) error {
	t.mu.Lock()
	for _, p := range []**Screen{&t.Primary, &t.Alternate} {
		old := *p
		s := NewScreen(rows, cols)
		s.term = t
		for r := 0; r < rows && r < old.Rows; r++ {
			copy(s.Lines[r], old.Lines[r])
		}
		s.Row, s.Col = min(old.Row, rows-1), min(old.Col, cols-1)
		if t.Current == old {
			t.Current = s
		}
		*p = s
	}
	t.mu.Unlock()
	t.touch()
	return pty.Setsize(t.pty.ptmx, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
}

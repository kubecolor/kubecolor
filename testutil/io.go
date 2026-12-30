package testutil

import (
	"io"
	"testing"
)

// Write writes b to w, and reports any error using [testing.TB.Errorf],
// so it is safe to call from other goroutines.
func Write(t testing.TB, w io.Writer, b []byte) int {
	t.Helper()
	n, err := w.Write(b)
	if err != nil {
		t.Errorf("failed to Write([%d]byte(...)): %s", len(b), err)
	}
	return n
}

// Close closes c, and reports any error using [testing.TB.Errorf],
// so it is safe to call from other goroutines.
func Close(t testing.TB, c io.Closer) {
	t.Helper()
	if err := c.Close(); err != nil {
		t.Errorf("failed to Close() %T: %s", c, err)
	}
}

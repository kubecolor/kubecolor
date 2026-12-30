// Package linescanner contains a line scanner similar to [bufio.Scanner],
// but which does not wait forever on unterminated lines (such as interactive
// prompts) and where each scan can be cancelled using a [context.Context].
package linescanner

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/kubecolor/kubecolor/internal/bytesutil"
)

// DefaultPartialTimeout is the default value of [Scanner.PartialTimeout].
var DefaultPartialTimeout = 40 * time.Millisecond

// readBufferSize matches the default pipe buffer size on Linux,
// so a single read can usually drain everything that is pending.
const readBufferSize = 64 * 1024

// maxConsecutiveEmptyReads mirrors the same safety limit in [bufio.Scanner].
const maxConsecutiveEmptyReads = 100

// Scanner reads lines from an [io.Reader].
//
// Unlike [bufio.Scanner], if the reader goes quiet in the middle of a line
// for longer than [Scanner.PartialTimeout], then the data so far is returned
// as a partial line (see [Scanner.IsPartial]). The rest of that line is then
// returned by later scans (see [Scanner.IsContinued]).
//
// Reading is done in a separate goroutine that is started on the first scan.
// That goroutine only exits when the underlying reader returns an error
// (including [io.EOF]), so the reader should be drained or closed.
type Scanner struct {
	// PartialTimeout is how long to wait for the rest of an unterminated line
	// before returning it as a partial line.
	// Zero disables this, making the scanner wait for a newline,
	// end of input, or for the line to reach [Scanner.MaxLineLength].
	PartialTimeout time.Duration

	// MaxLineLength is the max number of bytes in a single line.
	// Longer lines are split up into multiple partial lines.
	// Defaults to [bytesutil.MaxLineLength] when non-positive.
	MaxLineLength int

	r       io.Reader
	ch      chan readResult
	started bool
	done    bool
	err     error
	timer   *time.Timer

	pending  []byte
	consumed int

	token     []byte
	partial   bool
	continued bool
}

type readResult struct {
	data []byte
	err  error
}

// New returns a new [Scanner] reading from r.
func New(r io.Reader) *Scanner {
	return &Scanner{
		PartialTimeout: DefaultPartialTimeout,
		MaxLineLength:  bytesutil.MaxLineLength,
		r:              r,
	}
}

// Scan advances the scanner to the next line, which will then be available
// through [Scanner.Bytes] or [Scanner.Text].
// It returns false when the input is exhausted or a read error occurred,
// after which [Scanner.Err] returns the error.
func (s *Scanner) Scan() bool {
	ok, _ := s.ScanContext(context.Background())
	return ok
}

// Bytes returns the most recent line, without the trailing newline.
// The underlying array may point to data that will be overwritten
// by a subsequent call to [Scanner.Scan] or [Scanner.ScanContext].
func (s *Scanner) Bytes() []byte {
	return s.token
}

// Text returns the most recent line as a newly allocated string,
// without the trailing newline.
func (s *Scanner) Text() string {
	return string(s.token)
}

// IsPartial reports whether the most recent line is not terminated by a newline,
// because the input went idle (see [Scanner.PartialTimeout]) or the line
// exceeded [Scanner.MaxLineLength]. The rest of the line will be returned
// by subsequent scans.
//
// IsPartial lines are returned as-is, including any trailing '\r'.
//
// Example:
//
//	"Progress...<pause> Done!\n"
//	 ^^^^^^^^^^^
func (s *Scanner) IsPartial() bool {
	return s.partial
}

// IsContinued reports whether the most recent line is the continuation of
// a partial line returned by the previous scan.
//
// Example:
//
//	"Progress...<pause> Done!\n"
//	                    ^^^^^^^
func (s *Scanner) IsContinued() bool {
	return s.continued
}

// Err returns the first non-[io.EOF] error that was encountered while reading.
func (s *Scanner) Err() error {
	return s.err
}

// ScanContext is like [Scanner.Scan], but also returns false with the
// context's error if the context is done before a line is available.
// Scanning can be resumed after such a context error without losing data.
//
// The error is nil when the input is exhausted.
// On read errors, the error is the same as returned by [Scanner.Err].
func (s *Scanner) ScanContext(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if !s.started {
		s.started = true
		s.ch = make(chan readResult, 16)
		go s.readLoop()
	}

	// Reuse the buffer. This invalidates the previous [Scanner.Bytes] result,
	// same as with [bufio.Scanner].
	if s.consumed > 0 {
		n := copy(s.pending, s.pending[s.consumed:])
		s.pending = s.pending[:n]
		s.consumed = 0
	}

	for {
		if s.nextToken() {
			return true, nil
		}
		if s.done {
			return false, s.err
		}

		var timeout <-chan time.Time
		if len(s.pending) > 0 && s.PartialTimeout > 0 {
			timeout = s.resetTimer(s.PartialTimeout)
		}

		select {
		case res, ok := <-s.ch:
			if !ok {
				s.done = true
				continue
			}
			s.pending = append(s.pending, res.data...)
			if res.err != nil {
				s.done = true
				if res.err != io.EOF {
					s.err = res.err
				}
			}
		case <-timeout:
			s.setToken(s.pending, len(s.pending), true)
			return true, nil
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}

func (s *Scanner) nextToken() bool {
	maxLen := s.MaxLineLength
	if maxLen <= 0 {
		maxLen = bytesutil.MaxLineLength
	}
	if i := bytes.IndexByte(s.pending, '\n'); i >= 0 && i <= maxLen {
		s.setToken(dropCR(s.pending[:i]), i+1, false)
		return true
	}
	if len(s.pending) >= maxLen {
		s.setToken(s.pending[:maxLen], maxLen, true)
		return true
	}
	if s.done && len(s.pending) > 0 {
		// Final line without trailing newline is treated as a complete line,
		// same as with [bufio.ScanLines].
		s.setToken(dropCR(s.pending), len(s.pending), false)
		return true
	}
	return false
}

func (s *Scanner) setToken(token []byte, advance int, partial bool) {
	s.continued = s.partial
	s.token = token
	s.partial = partial
	s.consumed = advance
}

func (s *Scanner) resetTimer(d time.Duration) <-chan time.Time {
	if s.timer == nil {
		s.timer = time.NewTimer(d)
	} else {
		s.timer.Reset(d)
	}
	return s.timer.C
}

func (s *Scanner) readLoop() {
	defer close(s.ch)
	defer func() {
		if r := recover(); r != nil {
			s.ch <- readResult{err: fmt.Errorf("panic while reading: %v", r)}
		}
	}()
	buf := make([]byte, readBufferSize)
	emptyReads := 0
	for {
		n, err := s.r.Read(buf)
		if n == 0 && err == nil {
			emptyReads++
			if emptyReads >= maxConsecutiveEmptyReads {
				s.ch <- readResult{err: io.ErrNoProgress}
				return
			}
			continue
		}
		emptyReads = 0
		s.ch <- readResult{data: bytes.Clone(buf[:n]), err: err}
		if err != nil {
			return
		}
	}
}

func dropCR(b []byte) []byte {
	if len(b) > 0 && b[len(b)-1] == '\r' {
		return b[:len(b)-1]
	}
	return b
}

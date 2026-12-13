package linescanner

import (
	"bufio"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/kubecolor/kubecolor/testutil"
)

type line struct {
	text      string
	partial   bool
	continued bool
}

func mustScan(t *testing.T, s *Scanner, want line) {
	t.Helper()
	if !s.Scan() {
		t.Fatalf("expected scan of %+v, but got none, err=%v", want, s.Err())
	}
	got := line{text: s.Text(), partial: s.IsPartial(), continued: s.IsContinued()}
	if got != want {
		t.Fatalf("\nwant: %+v\ngot:  %+v", want, got)
	}
}

func mustNotScan(t *testing.T, s *Scanner) {
	t.Helper()
	if s.Scan() {
		t.Fatalf("expected no more scans, but got: %q", s.Text())
	}
}

func TestScanner_matchesBufioScanner(t *testing.T) {
	inputs := []string{
		"",
		"\n",
		"foo",
		"foo\n",
		"foo\nbar",
		"foo\r\nbar\r\n",
		"foo\r",
		"\n\nfoo\n\n",
	}
	for _, input := range inputs {
		var want []string
		bs := bufio.NewScanner(strings.NewReader(input))
		for bs.Scan() {
			want = append(want, bs.Text())
		}

		var got []string
		s := New(strings.NewReader(input))
		for s.Scan() {
			if s.IsPartial() {
				t.Fatalf("input %q: unexpected partial line %q", input, s.Text())
			}
			got = append(got, s.Text())
		}
		if s.Err() != nil {
			t.Fatalf("input %q: unexpected error: %s", input, s.Err())
		}
		if strings.Join(got, "|") != strings.Join(want, "|") || len(got) != len(want) {
			t.Errorf("input %q:\nwant: %q\ngot:  %q", input, want, got)
		}
	}
}

func TestScanner_partialPrompt(t *testing.T) {
	r, w := io.Pipe()
	defer testutil.Close(t, r)
	s := New(r)
	s.PartialTimeout = time.Millisecond

	go testutil.Write(t, w, []byte("Log in:\nUsername: "))
	mustScan(t, s, line{text: "Log in:"})
	mustScan(t, s, line{text: "Username: ", partial: true})

	go func() {
		testutil.Write(t, w, []byte("\nnext\n"))
		testutil.Close(t, w)
	}()
	mustScan(t, s, line{text: "", continued: true})
	mustScan(t, s, line{text: "next"})
	mustNotScan(t, s)
}

func TestScanner_partialTimeoutDisabled(t *testing.T) {
	r, w := io.Pipe()
	defer testutil.Close(t, r)
	s := New(r)
	s.PartialTimeout = 0

	go testutil.Write(t, w, []byte("Username: "))

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	ok, err := s.ScanContext(ctx)
	if ok || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got ok=%t err=%v", ok, err)
	}

	go func() {
		testutil.Write(t, w, []byte("bob\n"))
		testutil.Close(t, w)
	}()
	mustScan(t, s, line{text: "Username: bob"})
	mustNotScan(t, s)
}

func TestScanner_maxLineLength(t *testing.T) {
	s := New(strings.NewReader("abcdefghij\nxy\n"))
	s.MaxLineLength = 4

	mustScan(t, s, line{text: "abcd", partial: true})
	mustScan(t, s, line{text: "efgh", partial: true, continued: true})
	mustScan(t, s, line{text: "ij", continued: true})
	mustScan(t, s, line{text: "xy"})
	mustNotScan(t, s)
}

func TestScanner_readError(t *testing.T) {
	wantErr := errors.New("test")
	s := New(testutil.DummyReader{ReadFunc: func(b []byte) (int, error) {
		return copy(b, "foo\nbar"), wantErr
	}})

	mustScan(t, s, line{text: "foo"})
	mustScan(t, s, line{text: "bar"})
	mustNotScan(t, s)
	if !errors.Is(s.Err(), wantErr) {
		t.Fatalf("want error %v, got %v", wantErr, s.Err())
	}
}

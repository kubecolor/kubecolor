package command

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kubecolor/kubecolor/testutil"
)

// Not a real test. It is run as the pager by [TestRunPager_exitsEarly],
// and exits without reading its input.
func TestHelperPager(t *testing.T) {
	if flag.Arg(0) != "helper-process" {
		t.Skip("only used as a helper process")
	}
	code, _ := strconv.Atoi(flag.Arg(1))
	os.Exit(code)
}

func TestRunPager_exitsEarly(t *testing.T) {
	tests := []struct {
		name     string
		exitCode string
		wantLog  string
	}{
		{name: "quit by the user", exitCode: "0"},
		{name: "failed", exitCode: "1", wantLog: "exit status 1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := new(bytes.Buffer)
			testutil.SetTestLogger(t, log)

			pipe, err := runPager(os.Args[0] + " -test.run=^TestHelperPager$ helper-process " + tt.exitCode)
			if err != nil {
				t.Fatal(err)
			}

			done := make(chan struct{})
			go func() {
				defer close(done)
				// More than the pipe can buffer
				io.WriteString(pipe.Writer(), strings.Repeat("x", 1<<20))
				pipe.Close()
			}()

			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("writing to a pager that has exited blocks")
			}

			if tt.wantLog == "" && log.Len() > 0 {
				t.Errorf("unexpected log: %s", log)
			}
			if !strings.Contains(log.String(), tt.wantLog) {
				t.Errorf("want log containing %q, got %q", tt.wantLog, log)
			}
		})
	}
}

func TestRunPager_cannotStart(t *testing.T) {
	// Found by [exec.LookPath], but not a program. ".exe" is for Windows.
	pager := filepath.Join(t.TempDir(), "pager.exe")
	if err := os.WriteFile(pager, []byte("not a program"), 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := runPager(pager); err == nil {
		t.Fatal("want error")
	}
}

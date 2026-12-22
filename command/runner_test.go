package command

import (
	"errors"
	"flag"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kubecolor/kubecolor/config"
)

func TestExecWithReaders_notFound(t *testing.T) {
	r, w, err := execWithReaders(&Config{Config: &config.Config{
		Kubectl: "foo-bar-some-executable-that-does-not-exist",
	}}, []string{})
	if err == nil {
		defer r.Close()
		defer w.Close()
		t.Error("Expected error, but got nil")
		return
	}

	suffix := "; kubectl must be installed to use kubecolor"
	if !strings.HasSuffix(err.Error(), suffix) {
		t.Errorf("Wrong error\nwant suffix: %q\ngot: %q", suffix, err)
	}
}

// Not a real test. It is run as the kubectl command by
// [TestExecWithReaders_readsAllStderr].
func TestHelperKubectlStderr(t *testing.T) {
	if flag.Arg(0) != "helper-process" {
		t.Skip("only used as a helper process")
	}
	os.Stderr.WriteString(strings.Repeat("some error\n", 500))
	os.Exit(3)
}

func TestExecWithReaders_readsAllStderr(t *testing.T) {
	stdout, stderr, err := execWithReaders(&Config{Config: &config.Config{
		Kubectl: os.Args[0],
	}}, []string{"-test.run=^TestHelperKubectlStderr$", "helper-process"})
	if err != nil {
		t.Fatal(err)
	}

	closeErr := make(chan error, 1)
	go func() {
		_, _ = io.Copy(io.Discard, stdout)
		closeErr <- stdout.Close()
	}()

	// Give the command time to exit before stderr is read
	time.Sleep(500 * time.Millisecond)

	got, err := io.ReadAll(stderr)
	if err != nil {
		t.Errorf("read stderr: %v", err)
	}
	if lines := strings.Count(string(got), "\n"); lines != 500 {
		t.Errorf("want 500 lines on stderr, got %d", lines)
	}
	stderr.Close()

	var kubectlErr *KubectlError
	if err := <-closeErr; !errors.As(err, &kubectlErr) || kubectlErr.ExitCode != 3 {
		t.Errorf("want exit code 3, got error: %v", err)
	}
}

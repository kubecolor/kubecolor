package printer

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/kubecolor/kubecolor/config/testconfig"
	"github.com/kubecolor/kubecolor/testutil"
)

func TestDiffPrinter_fail(t *testing.T) {
	var logBuf bytes.Buffer
	testutil.SetTestLogger(t, &logBuf)

	var outBuf bytes.Buffer
	printer := DiffPrinter{}
	printer.Print(testutil.DummyReader{ReadFunc: func(b []byte) (int, error) { return 0, errors.New("test") }}, &outBuf)

	testutil.Equal(t, "", outBuf.String(), "output")
	testutil.Equal(t, "level=ERROR msg=\"Failed to print diff output.\" error=test\n", logBuf.String(), "logs")
}

func TestDiffPrinter_longLine(t *testing.T) {
	var logBuf bytes.Buffer
	testutil.SetTestLogger(t, &logBuf)

	input := "+  long: " + strings.Repeat("x", 100_000) + "\n+  next: 1\n"

	var outBuf bytes.Buffer
	printer := DiffPrinter{Theme: testconfig.NullTheme}
	printer.Print(strings.NewReader(input), &outBuf)

	testutil.Equal(t, input, outBuf.String(), "output")
	testutil.Equal(t, "", logBuf.String(), "logs")
}
